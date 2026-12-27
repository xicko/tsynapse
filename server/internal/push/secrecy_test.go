package push

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestSecretsAndMessagesNeverReachTheLog(t *testing.T) {
	t.Parallel()
	const token, title, body = "token-secret", "title-secret", "body-secret"
	echo := token + " " + title + " " + body + " " + fakeAccess
	for name, prepare := range map[string]func(*harness){
		"expired": func(running *harness) {
			running.fcm.answer = func(fcmMessage, int) reply { return refusal(http.StatusNotFound, fcmUnregistered) }
		},
		"an answer that repeats the request": func(running *harness) {
			answer := reply{status: http.StatusBadRequest, body: `{"error":{"message":"` + echo + `"}}`}
			running.fcm.answer = func(fcmMessage, int) reply { return answer }
			running.ntfy.answer = func(int) reply { return answer }
		},
		"always failing": func(running *harness) {
			answer := reply{status: http.StatusInternalServerError, body: echo}
			running.fcm.answer = func(fcmMessage, int) reply { return answer }
			running.ntfy.answer = func(int) reply { return answer }
		},
		"refused sign-in": func(running *harness) {
			running.fcm.signIn = func(int) reply { return reply{status: http.StatusBadRequest, body: echo} }
		},
		"unreachable": func(running *harness) {
			nowhere := url.URL{Scheme: "http", Host: "127.0.0.1:1"}
			running.fcmAddress = nowhere.String()
			signIn := map[string]string{"token_uri": nowhere.JoinPath("token").String()}
			running.dependencies.Config.FCMCredentialsFile = running.fcm.credentials(t, signIn)
			nowhere.User = url.UserPassword("me", "password-secret")
			nowhere.RawQuery = "auth=query-secret"
			running.dependencies.Config.NtfyURL = nowhere.String()
		},
		"redirected": func(running *harness) {
			running.ntfy.answer = func(int) reply { return reply{status: http.StatusMovedPermanently} }
			running.fcm.answer = func(fcmMessage, int) reply { return refusal(http.StatusNotFound, fcmUnregistered) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.useNtfy()
			prepare(running)
			api := coretest.Serve(t, running.Service, coretest.Caller)
			coretest.WantStatus(t, api.Put("/devices/n1/push-tokens/fcm", map[string]any{"token": token}).Code, http.StatusNoContent)
			running.push(t, core.Message{
				Title: wording.AsIs(title), Body: wording.AsIs(body), Category: "notification", Data: map[string]string{"text": "data-secret"},
			})
			running.start(t)
			running.finish(t)

			logged := running.logs.String()
			if !strings.Contains(logged, `"device":"n1"`) {
				t.Fatalf("the failure is not logged: %s", logged)
			}
			if strings.Contains(logged, "secret") {
				t.Fatalf("logged a secret: %s", logged)
			}
		})
	}
}

func TestARefusedTokenIsNotRepeatedToTheCaller(t *testing.T) {
	t.Parallel()
	api := coretest.Serve(t, newTokenService(t), coretest.Caller)
	const token = "token-secret"
	for name, body := range map[string]string{
		"too long":       `{"token":"` + strings.Repeat(token, 400) + `"}`,
		"unknown field":  `{"token":"` + token + `","deviceId":"n2"}`,
		"wrong name":     `{"tokn":"` + token + `"}`,
		"wrong type":     `{"token":["` + token + `"]}`,
		"not an object":  `"` + token + `"`,
		"broken JSON":    `{"token":"` + token + `"`,
		"a space inside": `{"token":"` + token + ` "}`,
	} {
		response := api.Put("/devices/n1/push-tokens/fcm", strings.NewReader(body))
		if response.Code != http.StatusUnprocessableEntity && response.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d", name, response.Code)
		}
		problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes())
		if problem.Detail == "" || (name != "a space inside" && (len(problem.Errors) == 0 || problem.Errors[0].Message == "" || problem.Errors[0].Location == "")) {
			t.Errorf("%s: the answer does not say what is wrong: %s", name, response.Body)
		}
		if strings.Contains(response.Body.String(), "secret") {
			t.Errorf("%s: the answer repeats the token: %s", name, response.Body)
		}
	}
}

func TestNtfyRedirectsAreNotFollowed(t *testing.T) {
	t.Parallel()
	elsewhere := newFakeNtfy(t)
	running := newHarness(t)
	running.dependencies.Config.FCMCredentialsFile = ""
	running.useNtfy()
	redirect := http.RedirectHandler(elsewhere.server.URL, http.StatusMovedPermanently)
	running.ntfy.server.Config.Handler = redirect
	running.push(t, core.Message{Title: wording.AsIs("Hello")})
	running.start(t)
	running.finish(t)
	if len(elsewhere.sent()) != 0 {
		t.Fatal("the redirect was followed")
	}
	if logged := running.logs.String(); !strings.Contains(logged, "ntfy answered 301") {
		t.Fatalf("a lost message is not logged: %s", logged)
	}
}
