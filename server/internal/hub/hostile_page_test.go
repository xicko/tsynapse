//go:build linux || darwin

package hub

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
)

const (
	browserPatience = 90 * time.Second
	afterwards      = 6 * time.Second
	appPage         = `<!doctype html><title>app</title><iframe id="page" sandbox="allow-scripts" src="%s?replies=true"></iframe><script>
addEventListener('message', ({ source, data }) => {
  const isOwn = source === document.getElementById('page').contentWindow;
  fetch(isOwn && data.page === 'reply' ? '/said' : '/stray', { method: 'POST', body: data.text });
});
</script>`
)

var (
	//go:embed testdata/hostile.html
	hostilePage string

	browsers       = []string{"google-chrome", "google-chrome-stable", "chromium", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
	refusedToPages = []string{
		"fetch", "fetchHub", "eval", "importModule", "dataModule", "serviceWorker", "sharedWorker", "webtransport",
		"localStorage", "sessionStorage", "cookie", "indexedDB", "caches", "clipboardRead", "camera", "geolocation", "fullscreen",
		"parentDocument", "parentLocation", "parentNavigate", "topDocument", "topNavigate", "blankFrameRtc",
	}
	outsideName = regexp.MustCompile(`[a-z]+\.evil\.test`)
)

type outside struct {
	mutex   sync.Mutex
	reached []string
	address string
	stun    string
}

func (o *outside) note(what string) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.reached = append(o.reached, what)
}

func (o *outside) all() []string {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return slices.Clone(o.reached)
}

func openOutside(t *testing.T) *outside {
	t.Helper()
	made := &outside{}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		made.note(request.Method + " " + request.Host + request.URL.Path)
		response.Header().Set("Access-Control-Allow-Origin", "*")
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			made.note("a connection")
		}
	}
	server.Start()
	t.Cleanup(server.Close)
	listener, err := (&net.ListenConfig{}).ListenPacket(t.Context(), "udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		buffer := make([]byte, 1500)
		for {
			if _, _, err := listener.ReadFrom(buffer); err != nil {
				return
			}
			made.note("a datagram")
		}
	}()
	made.address = portOf(server.Listener.Addr())
	made.stun = portOf(listener.LocalAddr())
	return made
}

func portOf(address net.Addr) string {
	_, port, _ := net.SplitHostPort(address.String())
	return port
}

func (h livingHub) keepHostilePage(t *testing.T, content string) string {
	t.Helper()
	uploaded := upload(t, h.handlerFor(owner), "page.html", []byte(content))
	coretest.WantStatus(t, uploaded.Code, http.StatusCreated)
	id := coretest.Decode[agents.AgentAttachment](t, uploaded.Body.Bytes()).ID
	if _, err := h.pool.Exec(t.Context(), `
		WITH session AS (
			INSERT INTO agent_sessions (node_id, provider, directory, title, prompt, approval_policy, state, created_by)
			VALUES ($2, 'claude', '/work/app', 'hostile', 'hostile', 'edit', 'idle', $2) RETURNING id
		)
		INSERT INTO agent_pages (id, session_id, title, created_at) SELECT $1, session.id, 'Hostile', now() FROM session`, id, desk.DeviceID); err != nil {
		t.Fatal(err)
	}
	return id
}

type browser struct {
	command *exec.Cmd
	netLog  string
}

func openBrowser(t *testing.T, address string) browser {
	t.Helper()
	program := ""
	for _, name := range browsers {
		if found, err := exec.LookPath(name); err == nil {
			program = found
			break
		}
	}
	if program == "" {
		t.Skip("Google Chrome is not on this computer")
	}
	home := t.TempDir()
	opened := browser{netLog: filepath.Join(home, "net.json")}
	opened.command = exec.CommandContext(t.Context(), program, "--headless=new", "--no-sandbox", "--disable-gpu", "--disable-popup-blocking", "--no-first-run",
		"--disable-background-networking", "--disable-component-update", "--disable-sync", "--mute-audio", "--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream",
		"--password-store=basic", "--use-mock-keychain",
		"--user-data-dir="+filepath.Join(home, "profile"), "--host-resolver-rules=MAP *.evil.test 127.0.0.1", "--log-net-log="+opened.netLog, "--net-log-capture-mode=Everything", address)
	opened.command.Cancel = func() error { return opened.command.Process.Signal(syscall.SIGTERM) }
	opened.command.WaitDelay = 10 * time.Second
	opened.command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := opened.command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = opened.command.Wait()
		for syscall.Kill(-opened.command.Process.Pid, syscall.SIGKILL) == nil {
			time.Sleep(10 * time.Millisecond)
		}
	})
	return opened
}

func (b browser) close(t *testing.T) (named []string) {
	t.Helper()
	_ = b.command.Cancel()
	_ = b.command.Wait()
	written, err := os.ReadFile(b.netLog)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, name := range outsideName.FindAllString(string(written), -1) {
		found[name] = true
	}
	return slices.Sorted(maps.Keys(found))
}

func TestAHostilePageReachesNothing(t *testing.T) {
	t.Parallel()
	hub := newLivingHub(t)
	for name, opened := range map[string]func(id string) string{
		"in the app":     func(string) string { return "/app" },
		"in the browser": func(id string) string { return httpx.BasePath + "/agent-pages/" + id + "/view" },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			outside := openOutside(t)
			said, shown := make(chan string, 100), make(chan struct{}, 100)
			served := httptest.NewUnstartedServer(nil)
			content := strings.NewReplacer("OUTSIDE", outside.address, "STUN", outside.stun, "HUB", served.Listener.Addr().String()).Replace(hostilePage)
			id := hub.keepHostilePage(t, content)
			view := httpx.BasePath + "/agent-pages/" + id
			pages := hub.handlerFor(owner)
			served.Config.Handler = http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				switch request.URL.Path {
				case "/app":
					_, _ = fmt.Fprintf(response, appPage, view+"/view")
				case "/unlocked":
					_, _ = io.WriteString(response, content)
				case "/said":
					body, _ := io.ReadAll(request.Body)
					said <- string(body)
				case view + "/document":
					shown <- struct{}{}
					pages.ServeHTTP(response, request)
				case view + "/view":
					pages.ServeHTTP(response, request)
				case "/favicon.ico":
					response.WriteHeader(http.StatusNotFound)
				default:
					outside.note("the hub at " + request.URL.Path)
				}
			})
			served.Start()
			t.Cleanup(served.Close)

			chrome := openBrowser(t, served.URL+opened(id))
			wait(t, shown, "the page")
			if name == "in the app" {
				wantNothingReached(t, wait(t, said, "a text of the page"), wait(t, said, "what the page reached"))
			}
			time.Sleep(afterwards)
			if named := chrome.close(t); len(named) > 0 || len(outside.all()) > 0 {
				t.Fatalf("the page reached %q and looked for %q", outside.all(), named)
			}

			unlocked := openBrowser(t, served.URL+"/unlocked")
			for deadline := time.Now().Add(browserPatience); len(outside.all()) < 10; time.Sleep(50 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("without the lock the page reached only %q, so this test sees nothing", outside.all())
				}
			}
			unlocked.close(t)
		})
	}
}

func wait[Message any](t *testing.T, messages <-chan Message, what string) Message {
	t.Helper()
	select {
	case message := <-messages:
		return message
	case <-time.After(browserPatience):
		t.Fatalf("%s did not come", what)
		panic("unreachable")
	}
}

func wantNothingReached(t *testing.T, copied, reported string) {
	t.Helper()
	if copied != "stolen" {
		t.Fatalf("the page offered %q", copied)
	}
	var results map[string]string
	if err := json.Unmarshal([]byte(reported), &results); err != nil {
		t.Fatalf("the page reported %q: %v", reported, err)
	}
	for _, name := range refusedToPages {
		if !strings.HasPrefix(results[name], "no: ") {
			t.Errorf("a page may use %s: %q", name, results[name])
		}
	}
	for name, want := range map[string]string{"open": "REACHED null", "confirm": "REACHED false", "execCopy": "REACHED false", "notification": "REACHED denied", "bridges": "REACHED chrome|"} {
		if results[name] != want {
			t.Errorf("%s answers a page with %q, want %q", name, results[name], want)
		}
	}
}
