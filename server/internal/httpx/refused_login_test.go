package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const browserAccepts = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"

func askAsStranger(t *testing.T, caller identity.Caller, path string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: caller},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
		Web:          http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) { _, _ = response.Write([]byte("the app")) }),
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	request.Host = "hub"
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestARefusedLoginReadsAPageInItsBrowser(t *testing.T) {
	t.Parallel()
	person := identity.Caller{Login: "<b>you</b>@example.com"}
	for name, test := range map[string]struct {
		caller   identity.Caller
		language string
		want     []string
	}{
		"in English":   {person, "en", []string{`lang="en"`, "<h1>This login may not use the hub</h1>", "&lt;b&gt;you&lt;/b&gt;@example.com", "TSYN_ALLOWED_LOGINS", "Try again"}},
		"in Mongolian": {person, "mn", []string{`lang="mn"`, "<h1>Энэ бүртгэлд хабыг ашиглах эрх алга</h1>", "Дахин оролдох"}},
		"with a tag":   {identity.Caller{Tags: []string{"tag:build"}}, "en", []string{"<h1>This device may not use the hub</h1>", "TSYN_ALLOWED_TAGS"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			answer := askAsStranger(t, test.caller, "/devices", map[string]string{"Accept": browserAccepts, "Accept-Language": test.language})
			if kind := answer.Header().Get("Content-Type"); answer.Code != http.StatusForbidden || kind != "text/html; charset=utf-8" {
				t.Fatalf("%d %s", answer.Code, kind)
			}
			if policy := answer.Header().Get("Content-Security-Policy"); !strings.HasPrefix(policy, "default-src 'none'") {
				t.Errorf("the page may load %q", policy)
			}
			page := answer.Body.String()
			for _, want := range test.want {
				if !strings.Contains(page, want) {
					t.Errorf("the page lacks %q:\n%s", want, page)
				}
			}
			if strings.Contains(page, "me@example.com") || strings.Contains(page, "the app") {
				t.Errorf("the page tells too much:\n%s", page)
			}
		})
	}
}

func TestAnAppRecognisesARefusedLogin(t *testing.T) {
	t.Parallel()
	for path, headers := range map[string]map[string]string{"/api/v1/me": {"Accept": "*/*"}, "/": nil} {
		answer := askAsStranger(t, identity.Caller{Login: "you@example.com"}, path, headers)
		var problem huma.ErrorModel
		if err := json.Unmarshal(answer.Body.Bytes(), &problem); err != nil {
			t.Fatal(err)
		}
		if answer.Code != http.StatusForbidden || problem.Type != core.ProblemType(core.LoginRefused) || !strings.Contains(problem.Detail, "you@example.com") {
			t.Errorf("%s gives %d %+v", path, answer.Code, problem)
		}
	}
}

func TestTheInstallScriptOfARefusedLoginSaysWhy(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	answer := askAsStranger(t, identity.Caller{Login: "o'you$(id)@example.com"}, "/api/v1/install.sh", nil)
	if answer.Code != http.StatusOK {
		t.Fatalf("curl -f hides an answer with %d", answer.Code)
	}
	for language, want := range map[string]string{
		"en_US.UTF-8": "tsynapse: This device is logged in to Tailscale as o'you$(id)@example.com, and the hub does not allow this login. If",
		"mn_MN.UTF-8": "tsynapse: Энэ төхөөрөмж Tailscale-д o'you$(id)@example.com бүртгэлээр нэвтэрсэн",
	} {
		command := exec.CommandContext(t.Context(), "sh")
		command.Stdin, command.Env = strings.NewReader(answer.Body.String()), []string{"LANG=" + language}
		output, err := command.CombinedOutput()
		if err == nil || !strings.HasPrefix(string(output), want) || strings.Count(string(output), "\n") != 1 {
			t.Errorf("%s says %q, %v", language, output, err)
		}
	}
}

func TestTheWindowsScriptOfARefusedLoginQuotesIt(t *testing.T) {
	t.Parallel()
	answer := askAsStranger(t, identity.Caller{Login: "o'you\u2019$(id)@example.com"}, "/api/v1/install.ps1", nil)
	script := answer.Body.String()
	if answer.Code != http.StatusOK || !strings.Contains(script, "as o''you\u2019\u2019$(id)@example.com, and") || !strings.HasSuffix(script, "throw \"tsynapse: $said\"\n") {
		t.Errorf("%d %s", answer.Code, script)
	}
}
