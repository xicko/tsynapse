package push

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func (h *harness) takeAccess(t *testing.T, deviceID string) {
	t.Helper()
	const lost = `INSERT INTO devices (id, name, hostname, os, owner_login, addresses, tags, online, first_synced_at, synced_at, access_taken_at)
		VALUES ($1, $1, $1, 'android', 'me@example.com', '{}', '{}', false, now(), now(), now())`
	if _, err := h.dependencies.Database.Exec(t.Context(), lost, deviceID); err != nil {
		t.Fatal(err)
	}
	h.Clear(deviceID)
}

func TestALostPhoneGetsNoTextsAndStillRings(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.dependencies.Audit = &coretest.Audit{}
	for deviceID, token := range map[string]string{"n1": "lost", "n2": "tablet"} {
		saved := store.SavePushTokenParams{DeviceID: deviceID, Provider: providerFCM, Token: token, Accepts: acceptsData}
		if err := running.saveToken(t.Context(), saved); err != nil {
			t.Fatal(err)
		}
	}
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("The code is 4711"), Key: "notification:1"})
	until.True(t, "the message on both", func() bool { return len(running.shown()) == 2 })

	running.takeAccess(t, "n1")
	until.True(t, "taking the shown message back", func() bool { return running.takenBack()["lost"] == "notification:1" })
	running.push(t, core.Message{Title: wording.AsIs("May it?"), Key: "approval:1", Urgent: true})
	running.push(t, core.Message{Title: wording.AsIs("Only for it"), Key: "note:1", OnlyDeviceID: "n1"})
	running.Nudge("n1", core.NudgeFiles)
	running.Nudge("n1", core.NudgeLock)
	desk := coretest.Serve(t, running.Service, coretest.Caller)
	running.UseDevices(&coretest.Devices{})
	coretest.WantStatus(t, desk.Post("/devices/n1/ring", map[string]any{}).Code, http.StatusAccepted)
	until.True(t, "the ringing", func() bool { return len(running.shown()) == 5 })
	until.True(t, "the wish to lock the app", func() bool { return len(running.nudgedTokens()) == 1 })
	running.finish(t)

	if woken := running.fcm.sent(); !slices.ContainsFunc(woken, func(one fcmMessage) bool { return one.Data[nudgeKey] == string(core.NudgeLock) }) {
		t.Fatalf("the phone was not asked to lock its app: %+v", woken)
	}
	var got []string
	for _, one := range running.shown() {
		if one.Data[nudgeKey] != "" {
			continue
		}
		got = append(got, one.Token+": "+one.Data[titleKey])
	}
	slices.Sort(got)
	want := []string{"lost: The code is 4711", "lost: laptop looks for this phone", "tablet: May it?", "tablet: The code is 4711"}
	if !slices.Equal(got, want) {
		t.Fatalf("sent %q, want %q", got, want)
	}
	if _, isAlsoTaken := running.takenBack()["tablet"]; isAlsoTaken {
		t.Fatal("another device lost its message")
	}
}

func TestALostIPhoneLosesWhatItShows(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.connectBark(t)
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("May it?"), Key: "approval:1", Urgent: true})
	running.wantOnTheIPhone(t, "the message", "May it?")
	running.takeAccess(t, iPhone)
	running.wantOnTheIPhone(t, "the empty shade")
	running.push(t, core.Message{Title: wording.AsIs("And now?"), Key: "approval:2", Urgent: true})
	running.finish(t)
	if sent := running.bark.sent(); len(sent) != 2 || sent[1].Delete != barkDelete {
		t.Fatalf("sent %+v", sent)
	}
}
