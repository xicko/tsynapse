package nodes

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (h *harness) wantAsked(want ...string) {
	h.t.Helper()
	var got []string
	for _, message := range h.fixture.Push.Sent() {
		if message.Key == questionKey(laptop.DeviceID) {
			if message.Data["deviceId"] != laptop.DeviceID || message.ExcludeDeviceID != laptop.DeviceID || message.Category != "computers" {
				h.t.Errorf("sent %+v", message)
			}
			got = append(got, message.Body.String())
		}
	}
	if !slices.Equal(got, want) {
		h.t.Fatalf("asked %q, want %q", got, want)
	}
}

func TestAComputerAsksOnceForWhatItMayNotDoYet(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.trust("terminal:" + laptop.DeviceID)
	node := h.dial(laptop)
	if err := node.greet(nodelink.CapabilityTerminal, nodelink.CapabilityFiles); err != nil {
		t.Fatal(err)
	}
	h.wantAsked()
	for range 2 {
		if err := node.offer(nodelink.Offer{Capabilities: []nodelink.Capability{nodelink.CapabilityTerminal, nodelink.CapabilityAgent}}); err != nil {
			t.Fatal(err)
		}
	}
	const agents = "It wants to run coding agents."
	h.wantAsked(agents)

	h.trust("")
	if err := h.dial(laptop).greet(everything...); err != nil {
		t.Fatal(err)
	}
	const all = "It wants to control phones over ADB, run coding agents and offer a shell."
	h.wantAsked(agents, all)
	h.restart()
	if err := h.dial(laptop).greet(everything...); err != nil {
		t.Fatal(err)
	}
	h.wantAsked(agents, all)
}

func TestAnAnswerTakesTheQuestionBackAndEndsIt(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.trust("")
	if err := h.dial(laptop).greet(nodelink.CapabilityTerminal); err != nil {
		t.Fatal(err)
	}
	h.wantAsked("It wants to offer a shell.")
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
	if withdrawn := h.fixture.Push.Withdrawn(); !slices.Equal(withdrawn, []string{questionKey(laptop.DeviceID)}) {
		t.Fatalf("withdrawn %q", withdrawn)
	}
	h.execute("UPDATE nodes SET asked_about = '{}'")
	h.wantChange(phone, http.MethodDelete, laptop.DeviceID, "terminal", http.StatusNoContent)
	if err := h.dial(laptop).greet(nodelink.CapabilityTerminal); err != nil {
		t.Fatal(err)
	}
	h.wantAsked("It wants to offer a shell.")
}

func TestNobodyIsAskedWhoCannotAnswer(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*config.Hub){
		"nobody may allow":         func(settings *config.Hub) { settings.TrustFrom.Group = config.TrustFromNone },
		"several people and no id": func(settings *config.Hub) { settings.AllowedLogins = []string{"me@example.com", "you@example.com"} },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			change(&h.fixture.Dependencies.Config)
			h.trust("")
			if err := h.dial(laptop).greet(everything...); err != nil {
				t.Fatal(err)
			}
			h.wantAsked()
		})
	}
}
