package push

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
)

func (h *harness) restartAfter(t *testing.T, away time.Duration) {
	t.Helper()
	dependencies := h.dependencies
	dependencies.Now = func() time.Time { return time.Now().Add(away) }
	next := New(dependencies)
	next.fcmAddress, next.pace, next.follow = h.fcmAddress, h.pace, h.follow
	h.Service = next
	h.start(t)
}

func (h *harness) countKept(t *testing.T) int {
	t.Helper()
	var count int
	if err := h.dependencies.Database.QueryRow(t.Context(), "SELECT count(*) FROM push_kept").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestWhatCouldNotBeDeliveredWaitsOverARestart(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.pace.drain = 100 * time.Millisecond
	running.register(t, map[string]string{"n1": "phone", "n2": "tablet"})
	var up atomic.Bool
	running.fcm.answer = func(fcmMessage, int) reply {
		if up.Load() {
			return reply{status: http.StatusOK, body: `{"name":"sent"}`}
		}
		return reply{status: http.StatusServiceUnavailable}
	}
	ends := time.Now().Add(3 * time.Hour)
	running.push(t, core.Message{Title: wording.AsIs("Bins"), Body: wording.AsIs("Take them out"), Category: "jobs", Key: "job:1", Urgent: true, EndsAt: ends, Data: map[string]string{"jobId": "1"}, ExcludeDeviceID: "n2"})
	running.push(t, core.Message{Title: wording.AsIs("Over"), Key: "job:2", ExpiresAt: time.Now().Add(90 * time.Minute), ExcludeDeviceID: "n2"})
	running.push(t, core.Message{Title: wording.AsIs("chat"), Key: "notification:1", GivesWay: true})
	running.start(t)
	until.True(t, "the first attempt", func() bool { return len(running.fcm.sent()) > 0 })
	running.finish(t)
	if kept := running.countKept(t); kept != 2 {
		t.Fatalf("%d messages are stored for the next start, want the 2 that are not mirrored", kept)
	}
	afterTheRestart := func() []fcmMessage {
		return slices.DeleteFunc(running.fcm.sent(), func(sent fcmMessage) bool {
			left, err := time.ParseDuration(sent.Android.TimeToLive)
			return err != nil || left > time.Hour
		})
	}
	if early := afterTheRestart(); len(early) != 0 {
		t.Fatalf("before the restart the hub sent %+v", early)
	}

	up.Store(true)
	running.restartAfter(t, 2*time.Hour)
	until.True(t, "delivery after the restart", func() bool { return len(afterTheRestart()) > 0 })
	running.finish(t)
	sent := afterTheRestart()
	if len(sent) != 1 || sent[0].Token != "phone" || sent[0].Notification.Body != "Take them out" || sent[0].Data["jobId"] != "1" || sent[0].Android.Notification.Tag != "job:1" {
		t.Fatalf("after the restart the hub sent %+v", sent)
	}
	if kept := running.countKept(t); kept != 0 {
		t.Errorf("%d messages stay in the database", kept)
	}
	if logs := running.logs.String(); strings.Contains(logs, "Bins") || strings.Contains(logs, "Take them out") {
		t.Errorf("the log holds the text of a message")
	}
}

func TestAMessageKeptByTheVersionBeforeIsStillDelivered(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.register(t, map[string]string{"n1": "phone", "n2": "tablet"})
	content := `{"Title":"Bins","Body":"Take them out","Category":"jobs","Key":"job:1","Urgent":true,"ExpiresAt":"9999-01-01T00:00:00Z","Data":{"jobId":"1"},"ExcludeDeviceID":"n2"}`
	if _, err := running.dependencies.Database.Exec(t.Context(), "INSERT INTO push_kept (id, provider, device_id, content, expires_at) VALUES (gen_random_uuid(), '', '', $1, '9999-01-01')", content); err != nil {
		t.Fatal(err)
	}
	running.start(t)
	until.True(t, "the delivery of the kept message", func() bool { return len(running.fcm.sent()) > 0 })
	running.finish(t)
	sent := running.fcm.sent()
	if len(sent) != 1 || sent[0].Token != "phone" || sent[0].Notification.Title != "Bins" || sent[0].Notification.Body != "Take them out" || sent[0].Data["jobId"] != "1" || sent[0].Android.Notification.Tag != "job:1" {
		t.Fatalf("the hub sent %+v", sent)
	}
}

func TestAMessageThatHasToWaitLongerThanTheHubRunsIsKept(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.register(t, map[string]string{"n1": "phone"})
	running.fcm.answer = func(sent fcmMessage, _ int) reply {
		if sent.Data[categoryKey] == "late" {
			return reply{status: http.StatusServiceUnavailable, retryAfter: "86400"}
		}
		return reply{status: http.StatusOK}
	}
	running.push(t, core.Message{Title: wording.AsIs("Late"), Category: "late"})
	running.push(t, core.Message{Title: wording.AsIs("Good"), Category: "good"})
	running.start(t)
	running.finish(t)

	sent := running.fcm.sent()
	if len(sent) != 2 || sent[1].Data[categoryKey] != "good" {
		t.Fatalf("%d requests, want one for the late message and then the good one", len(sent))
	}
	logged := running.logs.String()
	if running.countKept(t) != 1 || strings.Contains(logged, "dropped a push message") || !strings.Contains(logged, `"category":"late"`) {
		t.Fatalf("%d messages are kept, logged %s", running.countKept(t), logged)
	}
	if got := registered(t, running.Service); got["n1"] != "phone" {
		t.Fatal("the token was removed")
	}
}

func TestMirroredNotificationsLeaveRoomAtNtfy(t *testing.T) {
	t.Parallel()
	for setting, want := range map[string]int{"": mirroredAtOnce, config.NtfySomeMirrored: mirroredAtOnce, config.NtfyAllMirrored: 30, config.NtfyNoMirrored: 0} {
		t.Run("setting "+setting, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.useNtfy()
			running.dependencies.Config.NtfyMirrored = setting
			for number := range 30 {
				running.push(t, core.Message{Title: wording.AsIs("chat"), Key: "notification:" + strconv.Itoa(number), GivesWay: true})
			}
			running.push(t, core.Message{Title: wording.AsIs("desk"), Key: "approval:1", Urgent: true})
			running.start(t)
			running.finish(t)
			if sent := len(running.ntfy.sent()); sent != want+1 {
				t.Fatalf("ntfy got %d messages, want %d", sent, want+1)
			}
		})
	}
}
