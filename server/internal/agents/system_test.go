//go:build darwin || linux

package agents_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/adb"
	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/jobs"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/agent"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes"
	"github.com/xicko/tsynapse/server/internal/testphones"
)

const owner = "me@example.com"

func TestMain(m *testing.M) {
	agents.LetWorkFinishLater()
	os.Exit(agenttest.Run(m))
}

type system struct {
	t        *testing.T
	pool     *pgxpool.Pool
	log      *lockedBuffer
	logger   *slog.Logger
	current  atomic.Pointer[runningHub]
	phone    *httptest.Server
	window   time.Duration
	trusted  []string
	folder   string
	adapt    func(executor node.Executor) node.Executor
	suggests bool
}

type runningHub struct {
	modules []core.Module
	fixture *coretest.Fixture
	open    context.Context
	close   func()
}

func newSystem(t *testing.T) *system {
	t.Helper()
	log := &lockedBuffer{}
	s := &system{
		t:       t,
		pool:    databasetest.New(t),
		log:     log,
		logger:  slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug})),
		window:  time.Minute,
		trusted: []string{"workshop", "attic"},
		folder:  t.TempDir(),
		adapt:   func(executor node.Executor) node.Executor { return executor },
	}
	s.phone = s.serve(identity.Caller{Login: owner, DeviceID: "phone", DeviceName: "phone.example.ts.net"})
	s.startHub()
	t.Cleanup(s.stopHub)
	return s
}

func (s *system) serve(device identity.Caller) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		hub := s.current.Load()
		if hub == nil {
			http.Error(response, "the hub is down", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithCancel(request.Context())
		defer cancel()
		defer context.AfterFunc(hub.open, cancel)()
		handler, _ := httpx.NewRouter(httpx.Options{
			Version:      "1",
			Logger:       s.logger,
			Resolver:     identity.Fixed{Caller: device},
			Policy:       identity.Policy{Logins: []string{owner}},
			AllowedHosts: []string{"127.0.0.1"},
			Modules:      hub.modules,
		})
		handler.ServeHTTP(response, request.WithContext(ctx))
	}))
	s.t.Cleanup(server.Close)
	return server
}

func (s *system) startHub() {
	registry := nodelink.NewRegistry()
	fixture := coretest.New(s.pool)
	fixture.Devices.Items = []core.Device{
		{ID: "workshop", Name: "workshop.example.ts.net"}, {ID: "attic", Name: "attic.example.ts.net"},
		{ID: "phone", Name: "phone.example.ts.net", OS: "android", Online: true, Address: netip.MustParseAddr("100.64.0.7"), ADBPort: 5555},
	}
	fixture.Dependencies.Config.TrustedNodes = config.TrustedNodes{nodelink.CapabilityAgent: {IDs: s.trusted}, nodelink.CapabilityADB: {IDs: s.trusted}}
	fixture.Dependencies.Nodes = registry
	fixture.Dependencies.Logger = s.logger
	fixture.Contents.Directory = s.folder
	fixture.Settings.Values.AgentsSuggestMessages = s.suggests
	fixture.Dependencies.Config.AllowedLogins = []string{owner}
	service := agents.New(fixture.Dependencies)
	agents.AnswerWithin(service, s.window)
	fixture.Dependencies.Prompts = service
	computers := nodes.New(fixture.Dependencies, registry, []core.LinkModule{service})
	phones := testphones.New(fixture.Dependencies, adb.New(fixture.Dependencies), service)
	phones.UseGivers(computers)
	computers.UseTestPhones(phones)
	service.UsePhones(phones)
	service.UseApprovers(computers)
	service.UseGivers(computers)
	service.UseTrust(computers)
	modules := []core.Module{computers, service, jobs.New(fixture.Dependencies, nil), phones}
	ctx, cancel := context.WithCancel(context.Background())
	var group sync.WaitGroup
	for _, module := range modules {
		group.Go(func() { _ = module.Run(ctx) })
	}
	s.current.Store(&runningHub{modules: modules, fixture: fixture, open: ctx, close: func() {
		cancel()
		group.Wait()
	}})
}

func (s *system) stopHub() {
	if hub := s.current.Swap(nil); hub != nil {
		hub.close()
	}
}

func (s *system) startNode(name string, computer *agenttest.Computer) func() {
	s.t.Helper()
	return s.startNodeWith(name, computer, func(*config.Node) {})
}

func (s *system) startNodeWith(name string, computer *agenttest.Computer, change func(settings *config.Node)) func() {
	s.t.Helper()
	server := s.serve(identity.Caller{Login: owner, DeviceID: name, DeviceName: name + ".example.ts.net"})
	computer.Use()
	settings := config.Node{
		HubURL: server.URL, Capabilities: []string{"agent"}, AgentRoots: []string{computer.Root},
		ClaudePath: computer.Program("claude"), CodexPath: computer.Program("codex"),
	}
	change(&settings)
	linked, err := node.New(s.t.Context(), settings, []node.Executor{s.adapt(agent.New(settings, s.logger))}, s.logger)
	if err != nil {
		s.t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = linked.Run(ctx)
	}()
	stop := sync.OnceFunc(func() {
		cancel()
		until.Received(s.t, finished)
	})
	s.t.Cleanup(stop)
	s.waitForAgents(name)
	return stop
}

func (s *system) waitForAgents(nodeID string) {
	s.t.Helper()
	until.True(s.t, nodeID+" lists its agents", func() bool {
		var list agents.AgentProviderList
		return s.get("/agent-providers", &list) == http.StatusOK &&
			slices.ContainsFunc(list.Items, func(provider agents.AgentProvider) bool { return provider.NodeID == nodeID })
	})
}

func (s *system) request(method, path string, body, result any) int {
	s.t.Helper()
	var encoded []byte
	if body != nil {
		var err error
		if encoded, err = json.Marshal(body); err != nil {
			s.t.Fatal(err)
		}
	}
	request, err := http.NewRequestWithContext(s.t.Context(), method, s.phone.URL+httpx.BasePath+path, bytes.NewReader(encoded))
	if err != nil {
		s.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := s.phone.Client().Do(request)
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	if result != nil && response.StatusCode < http.StatusMultipleChoices {
		if err := json.Unmarshal(content, result); err != nil {
			s.t.Fatal(err)
		}
	}
	return response.StatusCode
}

func (s *system) get(path string, result any) int {
	s.t.Helper()
	return s.request(http.MethodGet, path, nil, result)
}

func (s *system) start(prompt string, targets ...agents.AgentTarget) []agents.AgentSession {
	s.t.Helper()
	var list agents.AgentSessionList
	coretest.WantStatus(s.t, s.request(http.MethodPost, "/agent-sessions", map[string]any{"prompt": prompt, "targets": targets}, &list), http.StatusCreated)
	return list.Items
}

func (s *system) say(id, text string) int {
	s.t.Helper()
	return s.request(http.MethodPost, "/agent-sessions/"+id+"/messages", map[string]any{"text": text}, nil)
}

func (s *system) decide(approvalID, decision string) int {
	s.t.Helper()
	return s.request(http.MethodPost, "/agent-approvals/"+approvalID+"/decision", map[string]any{"decision": decision}, nil)
}

func (s *system) waitForState(id, state string) agents.AgentSession {
	s.t.Helper()
	var session agents.AgentSession
	until.True(s.t, id+" is "+state, func() bool {
		coretest.WantStatus(s.t, s.get("/agent-sessions/"+id, &session), http.StatusOK)
		return session.State == state
	})
	return session
}

func (s *system) pending(count int) []agents.AgentApproval {
	s.t.Helper()
	var page core.Page[agents.AgentApproval]
	until.True(s.t, "requests wait for an answer", func() bool {
		page = core.Page[agents.AgentApproval]{}
		coretest.WantStatus(s.t, s.get("/agent-approvals?status=pending", &page), http.StatusOK)
		return len(page.Items) == count
	})
	return page.Items
}

func (s *system) timeline(id string) []agents.AgentEvent {
	s.t.Helper()
	var all []agents.AgentEvent
	for {
		var list agents.AgentEventList
		path := "/agent-sessions/" + id + "/events?limit=100&after=" + lastSequence(all)
		coretest.WantStatus(s.t, s.get(path, &list), http.StatusOK)
		if len(list.Items) == 0 {
			break
		}
		all = append(all, list.Items...)
	}
	for index, event := range all {
		if event.Sequence != int64(index)+1 {
			s.t.Fatalf("event %d has the sequence %d", index, event.Sequence)
		}
	}
	return all
}

func messages(events []agents.AgentEvent) []string {
	var texts []string
	for _, event := range events {
		if event.Kind == "message" {
			texts = append(texts, event.Text)
		}
	}
	return texts
}

type lockedBuffer struct {
	mutex   sync.Mutex
	written strings.Builder
}

func (b *lockedBuffer) Write(received []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.written.Write(received)
}

func (b *lockedBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.written.String()
}
