package jobs

import (
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

const (
	up   = "answered 200 OK"
	down = "answered 503 Service Unavailable"
)

func TestHealthIsPushedOnlyWhenItChanges(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:30Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		steps := []struct {
			healthy bool
			message string
			want    []string
		}{
			{true, up, []string{}},
			{true, up, []string{}},
			{false, down, []string{"Shop: Not healthy: " + down}},
			{false, "no answer within 10s", []string{}},
			{false, down, []string{}},
			{true, up, []string{"Shop: Healthy again: " + up}},
			{true, up, []string{}},
			{false, down, []string{"Shop: Not healthy: " + down}},
		}
		for index, step := range steps {
			hub.site.set(step.healthy, step.message)
			hub.sleep(time.Minute)
			hub.wantPushes(step.want...)
			want := statusFailed
			if step.healthy {
				want = statusSucceeded
			}
			runs := hub.runs(job.ID)
			if len(runs) != index+1 || runs[0].Status != want || runs[0].Message != step.message {
				t.Fatalf("step %d: unexpected runs %+v", index, runs)
			}
		}
	})
}

func TestTheFirstCheckOnlySetsTheBaseline(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:30Z", func(hub *harness) {
		hub.site.set(false, down)
		hub.create(healthCheck("* * * * *"))
		hub.sleep(2 * time.Minute)
		hub.wantPushes()
		hub.site.set(true, up)
		hub.sleep(time.Minute)
		hub.wantPushes("Shop: Healthy again: " + up)
	})
}

func TestHealthIsRememberedAcrossARestart(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:30Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		hub.sleep(time.Minute)
		hub.stop()
		hub.start()
		hub.sleep(time.Minute)
		hub.wantPushes()
		hub.stop()
		hub.site.set(false, down)
		hub.start()
		hub.runNow(job.ID)
		hub.sleep(time.Second)
		hub.wantPushes("Shop: Not healthy: " + down)
	})
}

func TestAnInterruptedCheckIsNotAChange(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:30Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		hub.sleep(time.Minute)
		hub.site.slowDown(9 * time.Second)
		hub.runNow(job.ID)
		hub.sleep(time.Second)
		hub.stop()
		hub.start()
		if last := hub.read(job.ID).LastRun; last.Status != statusFailed {
			t.Fatalf("lastRun = %+v", last)
		}
		hub.sleep(2 * time.Minute)
		hub.wantPushes()
	})
}

func TestAnotherAddressStartsOver(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:30Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		hub.sleep(time.Minute)
		hub.site.set(false, down)
		hub.change(job.ID, map[string]any{"parameters": map[string]any{"url": "https://blog.example"}})
		hub.sleep(time.Minute)
		hub.wantPushes()

		hub.change(job.ID, map[string]any{"name": "Blog", "schedule": "*/1 * * * *"})
		hub.site.set(true, up)
		hub.sleep(time.Minute)
		hub.wantPushes("Blog: Healthy again: " + up)
	})
}

func TestACheckOfTheOldAddressSaysNothingAboutTheNewOne(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:30Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		hub.site.slowDown(9 * time.Second)
		hub.runNow(job.ID)
		hub.sleep(time.Second)
		hub.change(job.ID, map[string]any{"parameters": map[string]any{"url": "https://blog.example"}})
		hub.sleep(9 * time.Second)
		hub.site.set(false, down)
		hub.sleep(time.Minute)
		hub.wantPushes()
	})
}

func TestAChangeThatCouldNotBePushedIsPushedByTheNextRun(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:30Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		hub.sleep(time.Minute)
		hub.site.set(false, down)
		hub.push.failWith(errors.New("the queue is full"))
		hub.sleep(time.Minute)
		if last := hub.read(job.ID).LastRun; last.Status != statusFailed || last.Message != down+", but "+unsentMessage {
			t.Fatalf("lastRun = %+v", last)
		}
		hub.push.failWith(nil)
		hub.sleep(2 * time.Minute)
		hub.wantPushes("Shop: Not healthy: " + down)
	})
}

func TestTheServiceRefusesTheAddressItWouldDial(t *testing.T) {
	t.Parallel()
	address, visits := countVisits(t, "tcp4", "127.0.0.1:0")
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	service := New(coretest.New(nil).Dependencies, nil)
	for _, host := range []string{"127.0.0.1", "localhost", "0.0.0.0", "[::ffff:127.0.0.1]"} {
		got := service.probe(t.Context(), "http://"+host+":"+port+"/")
		if got.healthy || !strings.HasPrefix(got.message.String(), "the address ") || !strings.HasSuffix(got.message.String(), " is not allowed") {
			t.Errorf("%s: probe() = %+v", host, got)
		}
	}
	if visits.Load() != 0 {
		t.Fatal("a refused address was reached")
	}
}

func TestAStateReplacesTheOneBefore(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:30Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		hub.create(reminder("Break", "3 12 * * *"))
		hub.sleep(time.Minute)
		hub.site.set(false, down)
		hub.sleep(time.Minute)
		hub.site.set(true, up)
		hub.sleep(time.Minute)
		sent := hub.push.kept()
		if len(sent) != 3 {
			t.Fatalf("%d messages were pushed, want 3", len(sent))
		}
		left := map[string]time.Duration{}
		for _, message := range sent {
			left[message.Key] = max(left[message.Key], message.ExpiresAt.Sub(hub.service.dependencies.Now()))
		}
		healthKept := left["job:"+job.ID]
		delete(left, "job:"+job.ID)
		if healthKept > 24*time.Hour || healthKept < 23*time.Hour || len(left) != 1 {
			t.Errorf("a health change is useful for %v, and the others are %v", healthKept, left)
		}
		for _, reminderKept := range left {
			if reminderKept > 12*time.Hour || reminderKept < 11*time.Hour {
				t.Errorf("a reminder is useful for %v", reminderKept)
			}
		}
	})
}
