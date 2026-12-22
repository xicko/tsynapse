package notifications

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type refusingPush struct{}

func (refusingPush) Send(_ context.Context, message core.Message) error {
	return errors.New("refused " + message.Title + " " + message.Body)
}

func TestNotificationTextIsNeverLogged(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.Dependencies.Push = refusingPush{}
	h.service = h.newService()
	h.store.answer(appDetails{}, errors.New("no network"))
	h.run(t)
	handler, _ := httpx.NewRouter(httpx.Options{
		Version:      "test",
		Logger:       h.Dependencies.Logger,
		Resolver:     identity.Fixed{Caller: phone},
		Policy:       identity.Policy{Logins: []string{phone.Login}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{h.service},
	})
	send := func(method, path, body string, want int) {
		t.Helper()
		request := httptest.NewRequestWithContext(t.Context(), method, "http://hub"+httpx.BasePath+path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("%s %s answered %d %s", method, path, recorder.Code, recorder.Body)
		}
	}
	content := func(appID, body string) string {
		return `{"platform":"android","appId":"` + appID + `","appName":"secretname","title":"secrettitle","body":"` + body +
			`","conversation":"secretconversation","postedAt":"2030-05-01T11:59:58Z"}`
	}

	const mirrorPath = "/devices/phone1/notifications"
	send(http.MethodPost, mirrorPath, content("com.example.chat", "secretbody"), http.StatusOK)
	send(http.MethodPost, mirrorPath, content("com.example.chat", "secretbody"), http.StatusOK)
	send(http.MethodPost, "/notification-rules", `{"kind":"text","pattern":"secretpattern"}`, http.StatusCreated)
	send(http.MethodPost, "/notification-rules", `{"kind":"text","pattern":"secretpattern"}`, http.StatusConflict)
	send(http.MethodPost, mirrorPath, content("com.example.blocked", "a secretpattern here"), http.StatusOK)
	send(http.MethodPost, mirrorPath, content("com.example.chat", strings.Repeat("secretlong", 1001)), http.StatusUnprocessableEntity)
	send(http.MethodPost, mirrorPath, `{"title":"secretbroken"`, http.StatusBadRequest)
	send(http.MethodGet, "/notifications?"+url.Values{"search": {"secretsearch"}}.Encode(), "", http.StatusOK)
	eventually(t, "the failed lookup is logged", func() bool { return strings.Contains(h.logs.String(), "look up an app") })
	if _, err := h.database.Exec(t.Context(), "ALTER TABLE notifications ADD CHECK (body <> 'secretfailure')"); err != nil {
		t.Fatal(err)
	}
	send(http.MethodPost, mirrorPath, content("com.example.chat", "secretfailure"), http.StatusInternalServerError)

	logs := h.logs.String()
	if !strings.Contains(logs, "a mirrored notification was not pushed") || strings.Count(logs, `"msg":"request"`) != 9 {
		t.Fatalf("the log misses what happened: %s", logs)
	}
	for _, private := range []string{"secret", "example.blocked"} {
		if strings.Contains(logs, private) {
			t.Fatalf("the log contains %q: %s", private, logs)
		}
	}
}

func TestABlockedNotificationLeavesNoTrace(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.run(t)
	api := h.serve(t, phone)
	block(t, api, "app", "com.example.chat", "")
	wantOutcome(t, mirror(t, api, phone, nil), outcomeBlocked)
	if logs := h.logs.String(); logs != "" {
		t.Fatalf("logged %s", logs)
	}
	if asked := len(h.service.apps.queue) + len(h.store.requests()); asked != 0 {
		t.Fatal("a blocked app was looked up")
	}
}
