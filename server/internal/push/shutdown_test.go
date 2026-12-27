package push

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
)

func TestStoppingDeliversWhatIsQueued(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	running.register(t, map[string]string{"n1": "phone"})
	running.fcm.answer = func(_ fcmMessage, attempt int) reply {
		<-time.After(10 * time.Millisecond)
		if attempt == 1 {
			return reply{status: http.StatusServiceUnavailable}
		}
		return reply{status: http.StatusOK}
	}
	running.start(t)
	for range 10 {
		running.push(t, core.Message{Title: wording.AsIs("Hello")})
	}
	running.finish(t)

	if len(running.fcm.sent()) != 11 || len(running.ntfy.sent()) != 10 {
		t.Fatalf("FCM got %d requests and ntfy %d", len(running.fcm.sent()), len(running.ntfy.sent()))
	}
	if err := running.Send(t.Context(), core.Message{}); !errors.Is(err, errStopped) {
		t.Fatalf("Send() after the stop = %v", err)
	}
}

func TestStoppingDoesNotWaitForeverForAStuckServer(t *testing.T) {
	t.Parallel()
	for _, stuck := range []string{"delivery", "sign-in"} {
		t.Run(stuck, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.pace.timeout = time.Minute
			running.pace.drain = 200 * time.Millisecond
			running.register(t, map[string]string{"n1": "phone", "n2": "tablet"})
			release := make(chan struct{})
			t.Cleanup(func() { close(release) })
			if stuck == "sign-in" {
				running.fcm.signIn = func(int) reply { <-release; return reply{status: http.StatusOK} }
			} else {
				running.fcm.answer = func(fcmMessage, int) reply { <-release; return reply{status: http.StatusOK} }
			}
			running.start(t)
			running.push(t, core.Message{Title: wording.AsIs("One")})
			running.push(t, core.Message{Title: wording.AsIs("Two")})
			started := time.Now()
			running.finish(t)
			if took := time.Since(started); took > 5*time.Second {
				t.Fatalf("stopping took %v", took)
			}
			logged := running.logs.String()
			dropped := strings.Count(logged, "dropped a push message")
			forEveryDevice := strings.Count(logged, `"device":""`)
			kept := strings.Count(logged, "kept a push message")
			if dropped+forEveryDevice+kept != 4 || kept != running.countKept(t) {
				t.Fatalf("%d drops are logged, %d of them for both devices, and %d are kept: %s", dropped, forEveryDevice, kept, logged)
			}
		})
	}
}

func TestSignInFailures(t *testing.T) {
	t.Parallel()
	for name, testCase := range map[string]struct {
		failed    reply
		delivered bool
	}{
		"temporary": {reply{status: http.StatusServiceUnavailable}, true},
		"refused":   {reply{status: http.StatusBadRequest, body: `{"error":"invalid_grant","error_description":"private"}`}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.register(t, map[string]string{"n1": "phone"})
			succeed := running.fcm.signIn
			running.fcm.signIn = func(attempt int) reply {
				if attempt == 1 {
					return testCase.failed
				}
				return succeed(attempt)
			}
			running.start(t)
			running.push(t, core.Message{Title: wording.AsIs("Hello")})
			until.True(t, "the sign-in", func() bool {
				return len(running.fcm.sent()) == 1 || strings.Contains(running.logs.String(), "dropped a push message")
			})
			running.finish(t)
			if delivered := len(running.fcm.sent()) == 1; delivered != testCase.delivered {
				t.Fatalf("delivered = %v, logged %s", delivered, running.logs)
			}
			if logged := running.logs.String(); !testCase.delivered &&
				(!strings.Contains(logged, "google sign-in answered 400 invalid_grant") || strings.Contains(logged, "private")) {
				t.Fatalf("logged %s", logged)
			}
		})
	}
}
