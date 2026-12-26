package testphones

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (r *rig) simulating(title string) uuid.UUID {
	r.t.Helper()
	session := r.session(title)
	r.users.change(session, func(user *core.PhoneUser) { user.Simulates = true })
	return session
}

func (r *rig) waitForEndings(count int) {
	r.t.Helper()
	for deadline := time.Now().Add(5 * time.Second); r.users.endings() < count; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			r.t.Fatalf("%d simulated phones were ended, want %d", r.users.endings(), count)
		}
	}
}

func TestEverySessionGetsASimulatedPhoneOfItsOwn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	first, second, other := r.simulating("Shop"), r.simulating("Cart"), r.session("Elsewhere")
	r.refuses(other, nodelink.PhoneTake, `{"phone":"simulated"}`, "no phone to agents")
	if text := r.does(first, nodelink.PhoneList, "").Text; !strings.Contains(text, "- simulated: yours at once.") || !strings.Contains(text, "no push") {
		t.Fatalf("the list says %q", text)
	}
	if text := r.does(first, nodelink.PhoneTake, "").Text; !strings.Contains(text, "install_app") || !strings.Contains(text, "no root") {
		t.Fatalf("the agent hears %q", text)
	}
	r.does(second, nodelink.PhoneTake, `{"phone":"Simulated"}`)
	if text := r.does(first, nodelink.PhoneInstall, `{"file":"app.apk"}`).Text; !strings.HasPrefix(text, "The build is on the simulated phone now.") {
		t.Fatalf("the agent hears %q", text)
	}
	r.does(second, nodelink.PhoneLook, "")
	r.does(second, nodelink.PhoneTap, `{"x":10,"y":20}`)
	if steps := r.hands.steps(); len(steps) != 0 {
		t.Fatalf("a real phone did %q", steps)
	}
	if steps := r.users.simulated.steps(); !slices.Contains(steps, "install the build of "+first.String()+" on "+laptop) {
		t.Fatalf("the simulated phone did %q", steps)
	}

	r.mark(bench)
	r.refuses(first, nodelink.PhoneTake, `{"phone":"bench"}`, "You hold the simulated phone already")
	r.does(first, nodelink.PhoneGiveBack, "")
	r.waitForEndings(1)
	r.does(first, nodelink.PhoneTake, `{"phone":"bench"}`)
	third := r.simulating("Late")
	r.refuses(third, nodelink.PhoneTake, "", `Or take the phone "simulated", which is free at once.`)

	list := coretest.Decode[TestPhoneList](t, r.desk.Get("/test-phones").Body.Bytes())
	if len(list.Simulated) != 1 || list.Simulated[0].SessionID != second.String() || list.Simulated[0].Title != "Cart" || len(list.Items) != 1 || list.Items[0].Use == nil {
		t.Fatalf("the app sees %+v", list)
	}
	for _, entry := range r.fixture.Audit.Entries() {
		if entry.Action == "test_phone.install" && entry.Target != "simulated@"+laptop {
			t.Fatalf("the audit log has %+v", entry)
		}
	}
}

func TestAnAgentHearsThatTheAppWaitsForAFile(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	session := r.simulating("Shop")
	r.does(session, nodelink.PhoneTake, "")
	r.does(session, nodelink.PhoneLook, "")
	r.users.simulated.set(func(hands *fakeHands) { hands.look.WantsFile = true })
	if text := r.does(session, nodelink.PhoneTap, `{"x":10,"y":20}`).Text; !strings.Contains(text, "Answer it with pick_file.") {
		t.Fatalf("the agent hears %q", text)
	}
	r.users.simulated.set(func(hands *fakeHands) { hands.look.WantsFile = false })
	if text := r.does(session, nodelink.PhonePick, `{"file":"photos/one.png"}`).Text; strings.Contains(text, "waits") {
		t.Fatalf("the agent hears %q", text)
	}
	r.does(session, nodelink.PhonePick, "")
	if steps := r.users.simulated.steps(); !slices.Contains(steps, "pick photos/one.png") || !slices.Contains(steps, "pick ") {
		t.Fatalf("the simulated phone did %q", steps)
	}
	r.refuses(session, nodelink.PhonePick, `{"file":"`+strings.Repeat("a", longestPath+1)+`"}`, "too long")
	for _, entry := range r.fixture.Audit.Entries() {
		if strings.Contains(entry.Action+entry.Target, "one.png") {
			t.Fatalf("the audit log names the file: %+v", entry)
		}
	}
}

func TestAnAgentHearsForWhatTheAppAsks(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	session := r.simulating("Shop")
	r.does(session, nodelink.PhoneTake, "")
	r.does(session, nodelink.PhoneLook, "")
	r.users.simulated.set(func(hands *fakeHands) { hands.look.Permission = "CAMERA" })
	answer := r.does(session, nodelink.PhoneTap, `{"x":10,"y":20}`)
	if !strings.Contains(answer.Text, "Answer it with answer_permission.") || strings.Contains(answer.Text, "CAMERA") || !strings.Contains(answer.Shown, "asks for permission CAMERA") {
		t.Fatalf("the agent hears %q and sees %q", answer.Text, answer.Shown)
	}
	r.does(session, nodelink.PhonePermit, `{"allow":true}`)
	r.does(session, nodelink.PhonePermit, "")
	if steps := r.users.simulated.steps(); !slices.Contains(steps, "permit true") || !slices.Contains(steps, "permit false") {
		t.Fatalf("the simulated phone did %q", steps)
	}
}

func TestASimulatedPhoneEndsLikeARealOne(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	stopped, unused, gone := r.simulating("Stopped"), r.simulating("Unused"), r.simulating("Gone")
	for _, session := range []uuid.UUID{stopped, unused, gone} {
		r.does(session, nodelink.PhoneTake, "")
	}
	coretest.WantStatus(t, r.desk.Delete("/simulated-phones/"+stopped.String()).Code, http.StatusNoContent)
	coretest.WantStatus(t, r.desk.Delete("/simulated-phones/"+stopped.String()).Code, http.StatusNoContent)
	r.waitForEndings(1)
	r.refuses(stopped, nodelink.PhoneTap, `{"x":1,"y":1}`, "The owner took the phone back")
	r.refuses(stopped, nodelink.PhoneTake, "", "The owner took the phone back")

	r.users.change(gone, func(user *core.PhoneUser) { user.IsActive = false })
	r.tidy()
	r.waitForEndings(2)
	r.clock.advance(longestUnused)
	r.tidy()
	r.waitForEndings(3)
	r.refuses(unused, nodelink.PhoneTap, `{"x":1,"y":1}`, "did not use the phone for 10 minutes")
	r.users.change(stopped, func(user *core.PhoneUser) { user.SpokenAt = r.clock.read().Add(time.Second) })
	r.does(stopped, nodelink.PhoneTake, "")
}

func TestARealPhoneIsNotStoppedAsASimulatedOne(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.mark(bench)
	session := r.simulating("Shop")
	r.does(session, nodelink.PhoneTake, `{"phone":"bench"}`)
	coretest.WantStatus(t, r.desk.Delete("/simulated-phones/"+session.String()).Code, http.StatusNoContent)
	r.does(session, nodelink.PhoneTap, `{"x":1,"y":1}`)
	if r.users.endings() != 0 {
		t.Fatal("a simulated phone was ended that never was")
	}
}
