package push

import (
	"context"
	"maps"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
)

type followed struct {
	mutex  sync.Mutex
	states map[string]map[string]string
}

func (h *harness) followed() *followed {
	kept := &followed{states: map[string]map[string]string{}}
	h.TellDeliveries(kept.note)
	return kept
}

func (f *followed) note(_ context.Context, reference string, deliveries []core.Delivery) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.states[reference] == nil {
		f.states[reference] = map[string]string{}
	}
	for _, one := range deliveries {
		f.states[reference][one.Provider+" "+one.DeviceID] = one.State
	}
}

func (f *followed) of(reference string) map[string]string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return maps.Clone(f.states[reference])
}

func TestWhoSentAMessageHearsWhereItWent(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	kept := running.followed()
	running.register(t, map[string]string{"n1": "phone", "n2": "gone"})
	running.fcm.answer = func(sent fcmMessage, _ int) reply {
		if sent.Token == "gone" {
			return refusal(http.StatusNotFound, fcmUnregistered)
		}
		return reply{status: http.StatusOK, body: `{"name":"sent"}`}
	}
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Bins"), Key: "job:1", Reference: "first"})
	running.push(t, core.Message{Title: wording.AsIs("Nobody follows it"), Key: "note:1"})
	running.push(t, core.Message{Title: wording.AsIs("Nobody gets it"), Key: "job:2", Reference: "nowhere", OnlyDeviceID: "n9"})
	want := map[string]string{"fcm n1": core.DeliverySent, "fcm n2": core.DeliveryDropped, "ntfy ": core.DeliverySent}
	until.True(t, "every answer", func() bool { return maps.Equal(kept.of("first"), want) })
	running.finish(t)
	if got := kept.of("nowhere"); got == nil || len(got) != 0 {
		t.Fatalf("a message for nobody went to %v", got)
	}
	if got := kept.of(""); got != nil {
		t.Fatalf("a message without a sender who asks went to %v", got)
	}
}

func TestAMessageThatWaitsSaysSoAlsoOverARestart(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.pace.drain = 100 * time.Millisecond
	kept := running.followed()
	running.register(t, map[string]string{"n1": "phone"})
	var up atomic.Bool
	running.fcm.answer = func(fcmMessage, int) reply {
		if up.Load() {
			return reply{status: http.StatusOK, body: `{"name":"sent"}`}
		}
		return reply{status: http.StatusServiceUnavailable}
	}
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Down"), Key: "job:1", Reference: "first"})
	until.True(t, "the first attempt", func() bool { return kept.of("first")["fcm n1"] == core.DeliveryWaiting && len(running.fcm.sent()) > 0 })
	running.push(t, core.Message{Title: wording.AsIs("Healthy again"), Key: "job:1", Reference: "second"})
	until.True(t, "the newer one", func() bool { return kept.of("first")["fcm n1"] == core.DeliveryDropped })
	running.finish(t)
	if got := kept.of("second")["fcm n1"]; got != core.DeliveryWaiting {
		t.Fatalf("while the hub is off the newer one is %q", got)
	}
	up.Store(true)
	running.restartAfter(t, time.Minute)
	until.True(t, "delivery after the restart", func() bool { return kept.of("second")["fcm n1"] == core.DeliverySent })
	running.finish(t)
}
