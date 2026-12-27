package hub

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/lookout"
	nodelookout "github.com/xicko/tsynapse/server/internal/node/lookout"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/push"
	"github.com/xicko/tsynapse/server/internal/until"
)

const phoneAddress = "address-of-the-phone"

type phoneMessage struct {
	Token string            `json:"token"`
	Data  map[string]string `json:"data"`
}

type fakeGoogle struct {
	server *httptest.Server
	mutex  sync.Mutex
	taken  []phoneMessage
}

func (g *fakeGoogle) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "application/json")
	if request.URL.Path == "/token" {
		_, _ = io.WriteString(response, `{"access_token":"access-secret","token_type":"Bearer","expires_in":3600}`)
		return
	}
	var body struct {
		Message phoneMessage `json:"message"`
	}
	if request.URL.Path != "/v1/projects/example-project/messages:send" || request.Header.Get("Authorization") != "Bearer access-secret" || json.NewDecoder(request.Body).Decode(&body) != nil {
		response.WriteHeader(http.StatusForbidden)
		return
	}
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.taken = append(g.taken, body.Message)
	_, _ = io.WriteString(response, `{"name":"sent"}`)
}

func (g *fakeGoogle) find(field, value string) *phoneMessage {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	for _, message := range g.taken {
		if message.Data[field] == value {
			return &message
		}
	}
	return nil
}

func (g *fakeGoogle) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host == "fcm.googleapis.com" {
		at, err := url.Parse(g.server.URL)
		if err != nil {
			return nil, err
		}
		request = request.Clone(request.Context())
		request.URL.Scheme, request.URL.Host = at.Scheme, at.Host
	}
	return g.server.Client().Transport.RoundTrip(request)
}

func replaceGoogle(t *testing.T) (google *fakeGoogle, credentials string) {
	t.Helper()
	google = &fakeGoogle{}
	google.server = httptest.NewServer(google)
	t.Cleanup(google.server.Close)
	usual := http.DefaultTransport
	http.DefaultTransport = google
	t.Cleanup(func() { http.DefaultTransport = usual })
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	account, err := json.Marshal(map[string]string{
		"type": "service_account", "project_id": "example-project", "client_email": "hub@example.com", "token_uri": google.server.URL + "/token",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded})),
	})
	if err != nil {
		t.Fatal(err)
	}
	credentials = filepath.Join(t.TempDir(), "credentials.json")
	if err := os.WriteFile(credentials, account, 0o600); err != nil {
		t.Fatal(err)
	}
	return google, credentials
}

type watchedHub struct {
	tailnet tailnet
	server  *httptest.Server
	end     func()
}

func startWatchedHub(t *testing.T, settings config.Hub, pool *pgxpool.Pool) watchedHub {
	t.Helper()
	made := watchedHub{tailnet: tailnet{hub: New(settings, pool, slog.New(slog.DiscardHandler))}}
	ctx, cancel := context.WithCancel(t.Context())
	made.server = httptest.NewUnstartedServer(made.tailnet.handlerFor(desk))
	made.server.Config.BaseContext = func(net.Listener) context.Context { return ctx }
	made.server.Start()
	group := &errgroup.Group{}
	for _, module := range made.tailnet.hub.modules {
		switch module.(type) {
		case *push.Service, *lookout.Service:
			group.Go(func() error { return module.Run(ctx) })
		}
	}
	made.end = sync.OnceFunc(func() {
		cancel()
		made.server.CloseClientConnections()
		made.server.Close()
		if err := group.Wait(); err != nil {
			t.Error(err)
		}
	})
	t.Cleanup(made.end)
	return made
}

func (h watchedHub) asPhone(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := requestTo(t, method, path, body)
	h.tailnet.handlerFor(owner).ServeHTTP(recorder, request)
	return recorder
}

func watchOver(ctx context.Context, keeper *nodelookout.Keeper, address string) error {
	connection, _, err := websocket.Dial(ctx, address+"/api/v1/nodes/link", nil)
	if err != nil {
		return err
	}
	peer := nodelink.NewPeer(connection, "n", map[string]nodelink.Handler{
		nodelink.MethodLookout: keeper.Take, nodelink.MethodHubLeaves: keeper.HubLeaves,
	}, slog.New(slog.DiscardHandler))
	keeper.Linked()
	defer keeper.Unlinked()
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return peer.Run(ctx) })
	group.Go(func() error {
		if err := peer.Call(ctx, nodelink.MethodHello, nodelink.Hello{Version: "1", OS: "linux", Arch: "amd64", Capabilities: []nodelink.Capability{}}, nil); err != nil {
			return err
		}
		return keeper.Report(ctx, peer)
	})
	return group.Wait()
}

func TestAComputerTellsThePhoneThatTheHubIsAwayAndTheHubThatItIsBack(t *testing.T) {
	google, credentials := replaceGoogle(t)
	settings := config.Hub{Environment: config.Production, FilesDir: t.TempDir(), FCMCredentialsFile: credentials}
	pool := newTailnet(t, settings).hub.database
	if _, err := pool.Exec(t.Context(), "INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ($1, $2, $2, 'linux', '{100.64.0.8}', true)", desk.DeviceID, desk.DeviceName); err != nil {
		t.Fatal(err)
	}
	first := startWatchedHub(t, settings, pool)
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	coretest.WantStatus(t, first.asPhone(t, http.MethodPut, "/devices/"+owner.DeviceID+"/push-tokens/fcm", `{"token":"`+phoneAddress+`","accepts":"data","sealKey":"`+key+`"}`).Code, http.StatusNoContent)

	var address atomic.Value
	address.Store(first.server.URL)
	keeper := nodelookout.New(nodelookout.Surroundings{
		AskHub: func(ctx context.Context) error {
			request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.Load().(string)+"/readyz", nil)
			if err != nil {
				return err
			}
			response, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Do(request)
			if err != nil {
				return err
			}
			return response.Body.Close()
		},
		Connected: func(context.Context) error { return nil },
	}, nodelookout.Pace{Look: 20 * time.Millisecond, Patience: 200 * time.Millisecond, AfterStop: 400 * time.Millisecond}, slog.New(slog.DiscardHandler))
	watching, stop := context.WithCancel(t.Context())
	var work sync.WaitGroup
	defer work.Wait()
	defer stop()
	work.Go(func() { keeper.Run(watching) })
	work.Go(func() {
		for watching.Err() == nil {
			_ = watchOver(watching, keeper, address.Load().(string))
			select {
			case <-watching.Done():
			case <-time.After(20 * time.Millisecond):
			}
		}
	})
	coretest.WantStatus(t, first.asPhone(t, http.MethodPut, "/lookout", `{"enabled":true,"chosenId":"`+desk.DeviceID+`"}`).Code, http.StatusNoContent)
	until.True(t, "the computer watches", func() bool {
		return coretest.Decode[lookout.Lookout](t, first.asPhone(t, http.MethodGet, "/lookout", "").Body.Bytes()).IsWatched
	})
	<-time.After(time.Second)
	if google.find("hubAway", "true") != nil {
		t.Fatal("the phone hears that the hub is away while it is there")
	}

	first.end()
	until.True(t, "the phone hears that the hub is away", func() bool { return google.find("hubAway", "true") != nil })
	if told := google.find("hubAway", "true"); told.Token != phoneAddress || len(told.Data) != 1 {
		t.Errorf("the phone hears %+v", told)
	}

	second := startWatchedHub(t, settings, pool)
	address.Store(second.server.URL)
	until.True(t, "the phone hears that the hub is back", func() bool { return google.find("category", "hub-back") != nil })
	if told := google.find("category", "hub-back"); told.Token != phoneAddress || told.Data["title"] != "The hub is back" || told.Data["seal"] == "" {
		t.Errorf("the phone hears %+v", told)
	}
}
