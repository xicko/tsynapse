package hub

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/jobs"
	"github.com/xicko/tsynapse/server/internal/node/news"
	"github.com/xicko/tsynapse/server/internal/push"
)

type lockedLog struct {
	mutex sync.Mutex
	text  strings.Builder
}

func (l *lockedLog) Write(line []byte) (int, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.text.Write(line)
}

func (l *lockedLog) String() string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.text.String()
}

func (n tailnet) serve(t *testing.T, caller identity.Caller, logins ...string) *httptest.Server {
	t.Helper()
	handler, _ := httpx.NewRouter(httpx.Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: caller},
		Policy:       identity.Policy{Logins: logins},
		AllowedHosts: []string{"127.0.0.1"},
		Events:       n.hub.events,
		Modules:      n.hub.modules,
	})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func watchNews(t *testing.T, hubURL string, logs io.Writer, input io.Reader) (shown <-chan news.Message, taken <-chan string) {
	t.Helper()
	shown, taken, knownBefore := startNews(t, hubURL, logs, input)
	until.True(t, "the computer reads what was there before", func() bool {
		_, err := os.Stat(knownBefore)
		return err == nil
	})
	return shown, taken
}

func startNews(t *testing.T, hubURL string, logs io.Writer, input io.Reader) (shown <-chan news.Message, taken <-chan string, knownBefore string) {
	t.Helper()
	reading, writing := io.Pipe()
	knownBefore = filepath.Join(t.TempDir(), "shown.json")
	watcher, err := news.New(config.Node{HubURL: hubURL}, knownBefore, func() bool { return false }, writing, slog.New(slog.NewTextHandler(logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	go watcher.Listen(ctx, input)
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		_ = watcher.Run(ctx)
		_ = writing.Close()
	}()
	t.Cleanup(func() {
		_ = reading.Close()
		until.Received(t, ended)
	})
	messages, withdrawn := make(chan news.Message, 16), make(chan string, 16)
	go func() {
		for lines := bufio.NewScanner(reading); lines.Scan(); {
			var line struct {
				news.Message
				news.Withdrawal
				Waiting *int `json:"waiting"`
			}
			if json.Unmarshal(lines.Bytes(), &line) != nil || line.Waiting != nil {
				continue
			}
			if len(line.Names) == 0 {
				messages <- line.Message
			}
			for _, name := range line.Names {
				withdrawn <- name
			}
		}
	}()
	return messages, withdrawn, knownBefore
}

func TestTheDesktopAppHearsWhatIsNewOnTheHub(t *testing.T) {
	t.Parallel()
	desk := identity.Caller{Login: "me@example.com", DeviceID: "nDESK1CNTRL", DeviceName: "desk.example.ts.net"}
	phone := identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	tailnet := newTailnet(t, config.Hub{Environment: config.Production, FilesDir: t.TempDir()})
	for _, module := range tailnet.hub.modules {
		if scheduler, found := module.(*jobs.Service); found {
			go func() { _ = scheduler.Run(t.Context()) }()
		}
	}
	send := func(caller identity.Caller, path, body string) {
		t.Helper()
		if status := tailnet.post(t, caller, path, body); status >= http.StatusBadRequest {
			t.Fatalf("POST %s answered %d", path, status)
		}
	}
	send(phone, "/notes", `{"body":"From before"}`)
	var logs lockedLog
	messages, _ := watchNews(t, tailnet.serve(t, desk, desk.Login).URL, &logs, http.NoBody)

	next := func(want ...news.Message) {
		t.Helper()
		for len(want) > 0 {
			select {
			case message := <-messages:
				if message.About.Category == "" {
					t.Errorf("%v does not say what it is about", message)
				}
				message.About, message.Name = news.About{}, ""
				at := slices.Index(want, message)
				if at < 0 {
					t.Fatalf("shown %v, want one of %v", message, want)
				}
				want = slices.Delete(want, at, at+1)
			case <-time.After(until.Patience()):
				t.Fatalf("still missing: %v", want)
			}
		}
	}
	send(desk, "/notes", `{"body":"Written here"}`)
	send(phone, "/notes", `{"body":"Buy milk"}`)
	send(phone, "/devices/phone/notifications", `{"platform":"android","appId":"com.example.chat","appName":"Chat","title":"Kim","body":"Hello","postedAt":"2026-01-02T03:04:05Z"}`)
	next(news.Message{Title: "phone", Body: "Buy milk"}, news.Message{Title: "phone: Chat", Body: "Kim · Hello"})

	send(phone, "/uploads", `{"name":"empty.txt","sizeBytes":0}`)
	recorder := httptest.NewRecorder()
	create := `{"name":"Plants","kind":"reminder","schedule":"0 9 1 1 *","parameters":{"message":"Water them"}}`
	tailnet.handlerFor(phone).ServeHTTP(recorder, requestTo(t, http.MethodPost, "/jobs", create))
	coretest.WantStatus(t, recorder.Code, http.StatusCreated)
	job := coretest.Decode[struct{ ID string }](t, recorder.Body.Bytes())
	send(phone, "/jobs/"+job.ID+"/runs", "")
	const ask = `WITH session AS (
		INSERT INTO agent_sessions (node_id, provider, directory, title, prompt, approval_policy, state, created_by)
		VALUES ('nDESK1CNTRL', 'claude', '/work', 'Tests', 'Fix them', 'ask', 'waiting', 'me@example.com') RETURNING id
	) INSERT INTO agent_approvals (session_id, tool, summary, expires_at) SELECT id, 'Bash', 'curl https://example.com', now() + interval '8 hours' FROM session`
	if _, err := tailnet.hub.database.Exec(t.Context(), ask); err != nil {
		t.Fatal(err)
	}
	tailnet.hub.events.Publish(events.AgentApprovalUpdated, nil)
	next(
		news.Message{Title: "New file", Body: "empty.txt"},
		news.Message{Title: "Plants", Body: "Water them"},
		news.Message{Title: "Tests", Body: "It wants to use Bash"},
	)
	for _, private := range []string{"milk", "Kim", "empty.txt", "Water", "Bash"} {
		if strings.Contains(logs.String(), private) {
			t.Errorf("the log contains %q", private)
		}
	}
}

func TestWhatIsReadOnAPhoneLeavesTheDesktopApp(t *testing.T) {
	t.Parallel()
	desk := identity.Caller{Login: "me@example.com", DeviceID: "nDESK1CNTRL", DeviceName: "desk.example.ts.net"}
	phone := identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	tailnet := newTailnet(t, config.Hub{Environment: config.Production})
	var logs lockedLog
	messages, withdrawn := watchNews(t, tailnet.serve(t, desk, desk.Login).URL, &logs, http.NoBody)
	coretest.WantStatus(t, tailnet.post(t, phone, "/notes", `{"body":"Buy milk"}`), http.StatusCreated)
	var shown news.Message
	select {
	case shown = <-messages:
	case <-time.After(until.Patience()):
		t.Fatal("the note was not shown")
	}
	read := `{"items":[{"key":"` + shown.Name + `","id":""}]}`
	coretest.WantStatus(t, tailnet.post(t, phone, "/devices/phone/read-messages", read), http.StatusNoContent)
	select {
	case name := <-withdrawn:
		if name != "note:"+shown.About.NoteID {
			t.Fatalf("%s was withdrawn", name)
		}
	case <-time.After(until.Patience()):
		t.Fatalf("%s stays on the computer", shown.Name)
	}
}

func TestAMessageForOneComputerIsShownThereAlone(t *testing.T) {
	t.Parallel()
	desk := identity.Caller{Login: "me@example.com", DeviceID: "nDESK1CNTRL", DeviceName: "desk.example.ts.net"}
	laptop := identity.Caller{Login: "me@example.com", DeviceID: "nLAPTOP1CNTRL", DeviceName: "laptop.example.ts.net"}
	tailnet := newTailnet(t, config.Hub{Environment: config.Production})
	var logs lockedLog
	onDesk, takenFromDesk := watchNews(t, tailnet.serve(t, desk, desk.Login).URL, &logs, http.NoBody)
	onLaptop, _ := watchNews(t, tailnet.serve(t, laptop, laptop.Login).URL, &logs, http.NoBody)
	if _, err := tailnet.hub.database.Exec(t.Context(), `INSERT INTO devices (id, name, hostname, os, owner_login, addresses, online)
		SELECT id, id, id, 'linux', 'me@example.com', '{}', true FROM unnest($1::text[]) AS id`, []string{desk.DeviceID, laptop.DeviceID}); err != nil {
		t.Fatal(err)
	}
	next := func(messages <-chan news.Message) news.Message {
		t.Helper()
		select {
		case message := <-messages:
			return message
		case <-time.After(until.Patience()):
			t.Fatal("no message came")
			return news.Message{}
		}
	}

	coretest.WantStatus(t, tailnet.post(t, laptop, "/notes", `{"body":"For the desk","recipientId":"nDESK1CNTRL"}`), http.StatusCreated)
	shown := next(onDesk)
	if shown.Body != "For the desk" || shown.About.Category != "note" || shown.About.ChatWith != laptop.DeviceID {
		t.Fatalf("the desk shows %+v", shown)
	}
	until.True(t, "the laptop sees that it arrived", func() bool {
		var hasArrived bool
		err := tailnet.hub.database.QueryRow(t.Context(), `SELECT delivered_at IS NOT NULL FROM notes_direct`).Scan(&hasArrived)
		return err == nil && hasArrived
	})
	coretest.WantStatus(t, tailnet.post(t, desk, "/notes", `{"body":"For all"}`), http.StatusCreated)
	if first := next(onLaptop); first.Body != "For all" {
		t.Fatalf("the laptop shows %+v", first)
	}
	read := `{"items":[{"key":"` + shown.Name + `","id":""}]}`
	coretest.WantStatus(t, tailnet.post(t, desk, "/devices/nDESK1CNTRL/read-messages", read), http.StatusNoContent)
	select {
	case name := <-takenFromDesk:
		if name != shown.Name {
			t.Fatalf("%s was withdrawn, want %s", name, shown.Name)
		}
	case <-time.After(until.Patience()):
		t.Fatal("the message stays on the desk")
	}
}

func TestWhatIsOpenedOnOneComputerLeavesTheOther(t *testing.T) {
	t.Parallel()
	desk := identity.Caller{Login: "me@example.com", DeviceID: "nDESK1CNTRL", DeviceName: "desk.example.ts.net"}
	laptop := identity.Caller{Login: "me@example.com", DeviceID: "nLAPTOP2CNTRL", DeviceName: "laptop.example.ts.net"}
	tailnet := newTailnet(t, config.Hub{Environment: config.Production})
	var logs lockedLog
	onDesk, takenFromDesk := watchNews(t, tailnet.serve(t, desk, desk.Login).URL, &logs, http.NoBody)
	input, says := io.Pipe()
	t.Cleanup(func() { _ = says.Close() })
	onLaptop, _ := watchNews(t, tailnet.serve(t, laptop, laptop.Login).URL, &logs, input)

	alert := core.Message{Title: wording.AsIs("printer"), Body: wording.AsIs("went offline"), Category: "devices", Key: "device:n9", OnlyPushed: true}
	for _, module := range tailnet.hub.modules {
		if sender, found := module.(*push.Service); found {
			if err := sender.Send(t.Context(), alert); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, messages := range []<-chan news.Message{onDesk, onLaptop} {
		select {
		case shown := <-messages:
			if shown.Name != "device:n9" || shown.Body != "went offline" || shown.About.Category != "devices" {
				t.Fatalf("shown %+v", shown)
			}
		case <-time.After(until.Patience()):
			t.Fatal("a computer does not show the alert")
		}
	}
	if _, err := io.WriteString(says, `{"opened":"device:n9"}`+"\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case name := <-takenFromDesk:
		if name != "device:n9" {
			t.Fatalf("%s was withdrawn", name)
		}
	case <-time.After(until.Patience()):
		t.Fatalf("the alert stays on the other computer: %s", logs.String())
	}
}

func TestNewsStayWithThoseWhoMayUseTheHub(t *testing.T) {
	t.Parallel()
	guest := identity.Caller{Login: "guest@example.com", DeviceID: "nGUEST3CNTRL", DeviceName: "guest.example.ts.net"}
	phone := identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	tailnet := newTailnet(t, config.Hub{Environment: config.Production})
	var logs lockedLog
	messages, _, _ := startNews(t, tailnet.serve(t, guest, phone.Login).URL, &logs, http.NoBody)
	for deadline := time.Now().Add(10 * time.Second); !strings.Contains(logs.String(), "403"); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the guest was not refused: %s", logs.String())
		}
	}
	coretest.WantStatus(t, tailnet.post(t, phone, "/notes", `{"body":"Not for guests"}`), http.StatusCreated)
	select {
	case message := <-messages:
		t.Fatalf("the guest got %v", message)
	case <-time.After(2 * time.Second):
	}
}
