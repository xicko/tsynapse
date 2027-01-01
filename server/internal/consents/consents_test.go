package consents

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const refusal = "only your phone can approve this"

var (
	phone    = identity.Caller{Login: coretest.Caller.Login, DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	desk     = identity.Caller{Login: coretest.Caller.Login, DeviceID: "desk", DeviceName: "desk.example.ts.net"}
	stranger = identity.Caller{Login: "you@example.com", DeviceID: "phone-of-you"}
)

type onlyPhones struct{ computersMay, hasNoPhone bool }

func (o *onlyPhones) WhyNotPhone(_ context.Context, caller identity.Caller) (refused string, canAsk bool, err error) {
	if caller.IsPerson() && strings.HasPrefix(caller.DeviceID, "phone") {
		return "", true, nil
	}
	return refusal, !o.hasNoPhone, nil
}

func (o *onlyPhones) WhyNotApprover(_ context.Context, caller identity.Caller) (string, error) {
	if caller.IsPerson() && (o.computersMay || strings.HasPrefix(caller.DeviceID, "phone")) {
		return "", nil
	}
	return refusal, nil
}

type bench struct {
	*coretest.Fixture
	t       *testing.T
	service *Service
	devices *onlyPhones
	now     time.Time
}

func newBench(t *testing.T) *bench {
	t.Helper()
	made := &bench{Fixture: coretest.New(databasetest.New(t)), t: t, devices: &onlyPhones{}, now: time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC)}
	made.Dependencies.Now = func() time.Time { return made.now }
	made.service = New(made.Dependencies)
	made.service.UseApprovers(made.devices)
	return made
}

func (b *bench) serve(caller identity.Caller) humatest.TestAPI {
	b.t.Helper()
	return coretest.Serve(b.t, b.service, caller)
}

func (b *bench) need(caller identity.Caller, subject string) (kind, instance string) {
	b.t.Helper()
	err := b.service.Need(identity.WithCaller(b.t.Context(), caller), core.Consent{
		Kind: "terminal.open", Subject: subject, Says: wording.Say("Open a terminal on %s", "workshop"), Detail: subject,
	})
	if err == nil {
		return "", ""
	}
	var known *huma.ErrorModel
	if !errors.As(err, &known) {
		b.t.Fatal(err)
	}
	return known.Type, known.Instance
}

func (b *bench) asks(caller identity.Caller, subject string) (path string) {
	b.t.Helper()
	kind, instance := b.need(caller, subject)
	path, found := strings.CutPrefix(instance, "/api/v1")
	if kind != core.ProblemType(core.NeedsPhone) || !found {
		b.t.Fatalf("%s got %q at %q", caller.DeviceID, kind, instance)
	}
	return path
}

func (b *bench) decide(caller identity.Caller, path, decision string, status int) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.serve(caller).Post(path+"/decision", map[string]any{"decision": decision}).Code, status)
}

func (b *bench) wantState(path, state string) {
	b.t.Helper()
	response := b.serve(desk).Get(path)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	if shown := coretest.Decode[Consent](b.t, response.Body.Bytes()); shown.State != state {
		b.t.Fatalf("the request is %s, want %s", shown.State, state)
	}
}

func TestAPhoneAllowsExactlyWhatWasAskedForOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if kind, _ := b.need(phone, "make"); kind != "" {
		t.Fatalf("a phone had to ask: %s", kind)
	}
	path := b.asks(desk, "make")
	sent := b.Push.Sent()
	if len(sent) != 1 || !sent[0].Urgent || "/consents/"+sent[0].Data["approvalId"] != path || sent[0].ExcludeDeviceID != desk.DeviceID {
		t.Fatalf("the phone got %+v", sent)
	}
	if list := coretest.Decode[ConsentList](t, b.serve(phone).Get("/consents").Body.Bytes()); len(list.Items) != 1 || list.Items[0].Detail != "make" {
		t.Fatalf("the phone shows %+v", list)
	}
	b.decide(desk, path, "allow", http.StatusForbidden)
	b.decide(stranger, path, "allow", http.StatusNotFound)
	b.decide(coretest.Machine, path, "allow", http.StatusForbidden)
	b.wantState(path, "waiting")
	b.decide(phone, path, "allow", http.StatusOK)
	b.wantState(path, "allowed")
	b.decide(phone, path, "deny", http.StatusConflict)

	b.asks(desk, "make install")
	b.asks(identity.Caller{Login: desk.Login, DeviceID: "laptop"}, "make")
	if kind, _ := b.need(desk, "make"); kind != "" {
		t.Fatalf("the approval did not count: %s", kind)
	}
	b.wantState(path, "used")
	if again := b.asks(desk, "make"); again == path {
		t.Fatal("the approval counted twice")
	}
}

func TestWhatOnlyAPhoneAllowsNeedsItAlsoWhereComputersMay(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.devices.computersMay = true
	look := func(caller identity.Caller, attempt string) (path string, isAllowed bool) {
		t.Helper()
		err := b.service.Need(identity.WithCaller(t.Context(), caller), core.Consent{
			Kind: "camera.look", Subject: "studio", Attempt: attempt, Says: wording.Say("Look at the camera of %s, live", "studio"), OnlyPhone: true,
		})
		if err == nil {
			return "", true
		}
		var known *huma.ErrorModel
		if !errors.As(err, &known) {
			t.Fatal(err)
		}
		return strings.TrimPrefix(known.Instance, "/api/v1"), false
	}
	if kind, _ := b.need(desk, "make"); kind != "" {
		t.Fatalf("a computer that may approve had to ask: %s", kind)
	}
	if _, isAllowed := look(phone, "first"); !isAllowed {
		t.Fatal("a phone had to ask")
	}
	path, isAllowed := look(desk, "first")
	if isAllowed || path == "" {
		t.Fatalf("the computer got %v at %q", isAllowed, path)
	}
	if shown := coretest.Decode[Consent](t, b.serve(desk).Get(path).Body.Bytes()); !shown.OnlyPhone {
		t.Fatalf("the computer reads %+v", shown)
	}
	b.decide(desk, path, "allow", http.StatusForbidden)
	b.decide(phone, path, "allow", http.StatusOK)
	if other, isAllowed := look(desk, "second"); isAllowed || other == path {
		t.Fatal("the approval counts for another attempt")
	}
	if _, isAllowed := look(desk, "first"); !isAllowed {
		t.Fatal("the approval does not count")
	}
	if _, isAllowed := look(desk, "first"); isAllowed {
		t.Fatal("the approval counts twice")
	}
	b.devices.hasNoPhone = true
	sent := len(b.Push.Sent())
	if path, isAllowed := look(desk, "third"); isAllowed || path != "" || len(b.Push.Sent()) != sent {
		t.Fatalf("without a phone the computer got %v at %q", isAllowed, path)
	}
}

func TestANoHoldsForEveryAttempt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	look := func(camera, attempt string) (kind, path string) {
		t.Helper()
		err := b.service.Need(identity.WithCaller(t.Context(), desk), core.Consent{
			Kind: "camera.look", Subject: camera, Attempt: attempt, Says: wording.Say("Look at the camera of %s, live", camera), OnlyPhone: true,
		})
		var known *huma.ErrorModel
		if !errors.As(err, &known) {
			t.Fatalf("the computer got %v", err)
		}
		return known.Type, strings.TrimPrefix(known.Instance, "/api/v1")
	}
	_, denied := look("studio", "first")
	_, waiting := look("studio", "second")
	if denied == waiting {
		t.Fatal("two attempts share a request")
	}
	b.decide(phone, denied, "deny", http.StatusOK)
	sent := len(b.Push.Sent())
	for _, attempt := range []string{"first", "second", "third"} {
		if kind, _ := look("studio", attempt); kind != core.ProblemType("consents:denied") {
			t.Errorf("after a no the %s attempt got %q", attempt, kind)
		}
	}
	if len(b.Push.Sent()) != sent {
		t.Error("the phone is asked again after a no")
	}
	if kind, _ := look("workshop", "third"); kind != core.ProblemType(core.NeedsPhone) {
		t.Errorf("another camera got %q", kind)
	}
	b.now = b.now.Add(waitsFor)
	if kind, _ := look("studio", "third"); kind != core.ProblemType(core.NeedsPhone) {
		t.Errorf("after 10 minutes the computer got %q", kind)
	}
}

func TestANoEndsTheRequest(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	path := b.asks(desk, "make")
	b.decide(phone, path, "deny", http.StatusOK)
	if kind, _ := b.need(desk, "make"); kind != core.ProblemType("consents:denied") {
		t.Fatalf("after a no the computer got %q", kind)
	}
	b.now = b.now.Add(waitsFor)
	taken := b.asks(desk, "make")
	b.decide(desk, taken, "deny", http.StatusOK)
	if withdrawn := b.Push.Withdrawn(); len(withdrawn) != 2 {
		t.Fatalf("the phone still shows %v", withdrawn)
	}
	b.asks(desk, "make")
}

func TestARequestAndItsApprovalEnd(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	path := b.asks(desk, "make")
	b.now = b.now.Add(waitsFor)
	b.decide(phone, path, "allow", http.StatusConflict)
	b.wantState(path, "expired")
	path = b.asks(desk, "make")
	b.decide(phone, path, "allow", http.StatusOK)
	b.now = b.now.Add(countsFor)
	if late := b.asks(desk, "make"); late == path {
		t.Fatal("an old approval still counts")
	}
}

func TestARequestIsForgottenAfterAWeek(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	path := b.asks(desk, "make")
	for _, moment := range []struct {
		after  time.Duration
		status int
	}{{keptFor - time.Minute, http.StatusOK}, {2 * time.Minute, http.StatusNotFound}} {
		b.now = b.now.Add(moment.after)
		if err := b.service.forget(t.Context()); err != nil {
			t.Fatal(err)
		}
		coretest.WantStatus(t, b.serve(desk).Get(path).Code, moment.status)
	}
}

func TestAComputerCannotFillThePhone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first := b.asks(desk, "0")
	if again := b.asks(desk, "0"); again != first || len(b.Push.Sent()) != 1 {
		t.Fatalf("the same request came as %s with %d messages", again, len(b.Push.Sent()))
	}
	b.now = b.now.Add(pushedAgain)
	if b.asks(desk, "0"); len(b.Push.Sent()) != 2 {
		t.Fatalf("a repeated request sent %d messages", len(b.Push.Sent()))
	}
	for index := 1; index < mostUnanswered; index++ {
		b.asks(desk, strings.Repeat("a", index))
	}
	if kind, _ := b.need(desk, "one more"); kind != core.ProblemType("consents:many") {
		t.Fatalf("one more request got %q", kind)
	}
	b.asks(identity.Caller{Login: desk.Login, DeviceID: "laptop"}, "one more")
	b.now = b.now.Add(waitsFor)
	b.asks(desk, "one more")
}

func TestAMachineIsNeverAskedFor(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	kind, instance := b.need(coretest.Machine, "make")
	if kind != core.ProblemType(core.NeedsPhone) || instance != "" || len(b.Push.Sent()) != 0 {
		t.Fatalf("a machine got %q at %q", kind, instance)
	}
}

func TestAnApprovalThatLastsCountsUntilItEnds(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	need := func(caller identity.Caller, subject string, quiet bool) string {
		t.Helper()
		err := b.service.Need(identity.WithCaller(t.Context(), caller), core.Consent{
			Kind: "explorer.change", Subject: subject, Says: wording.Say("Change files on %s", subject), LastsFor: time.Hour, Quiet: quiet,
		})
		if err == nil {
			return "allowed"
		}
		var known *huma.ErrorModel
		if !errors.As(err, &known) {
			t.Fatal(err)
		}
		return strings.TrimPrefix(known.Instance, "/api/v1")
	}
	if need(desk, "attic", true) != "" || len(b.Push.Sent()) != 0 {
		t.Fatal("a quiet question reached the phone")
	}
	allow := func() string {
		t.Helper()
		path := need(desk, "attic", false)
		b.decide(phone, path, "allow", http.StatusOK)
		return path
	}
	path := allow()
	for range 3 {
		if need(desk, "attic", false) != "allowed" || need(desk, "attic", true) != "allowed" {
			t.Fatal("the approval does not last")
		}
	}
	if need(desk, "cellar", true) == "allowed" || need(identity.Caller{Login: desk.Login, DeviceID: "laptop"}, "attic", true) == "allowed" {
		t.Fatal("the approval counts for another computer")
	}
	if list := coretest.Decode[ConsentList](t, b.serve(phone).Get("/consents").Body.Bytes()); len(list.Items) != 1 || list.Items[0].LastsSeconds != 3600 || list.Items[0].State != "allowed" {
		t.Fatalf("the phone shows %+v", list)
	}
	coretest.WantStatus(t, b.serve(stranger).Delete(path).Code, http.StatusNotFound)
	coretest.WantStatus(t, b.serve(desk).Delete(path).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.serve(desk).Delete(path).Code, http.StatusNoContent)
	b.wantState(path, "over")
	if need(desk, "attic", true) == "allowed" {
		t.Fatal("the approval counts after its end")
	}

	path = allow()
	b.now = b.now.Add(time.Hour)
	b.wantState(path, "over")
	if need(desk, "attic", true) == "allowed" {
		t.Fatal("the approval counts after an hour")
	}
}

func TestNoApprovalOfALostPhoneCounts(t *testing.T) {
	t.Parallel()
	const known = "INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ('phone', 'phone', 'phone', 'android', '{}', true), ('phone-2', 'phone-2', 'phone-2', 'android', '{}', true)"
	for name, loses := range map[string]string{
		"without access":         "UPDATE devices SET access_taken_at = now() WHERE id = 'phone'",
		"removed from Tailscale": "UPDATE devices SET removed_at = now() WHERE id = 'phone'",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			change := func(statement string) {
				t.Helper()
				if _, err := b.Dependencies.Database.Exec(t.Context(), statement); err != nil {
					t.Fatal(err)
				}
			}
			need := func(subject string, quiet bool) error {
				return b.service.Need(identity.WithCaller(t.Context(), desk), core.Consent{
					Kind: "explorer.change", Subject: subject, Says: wording.Say("Change files on %s", subject), LastsFor: time.Hour, Quiet: quiet,
				})
			}
			mayChange := func(subject string) bool { return need(subject, true) == nil }
			allow := func(from identity.Caller, subject string) {
				t.Helper()
				err := need(subject, false)
				var asked *huma.ErrorModel
				if !errors.As(err, &asked) {
					t.Fatal(err)
				}
				b.decide(from, strings.TrimPrefix(asked.Instance, "/api/v1"), "allow", http.StatusOK)
			}
			change(known)
			allow(phone, "attic")
			allow(identity.Caller{Login: phone.Login, DeviceID: "phone-2", DeviceName: "phone-2.example.ts.net"}, "cellar")
			b.decide(phone, b.asks(desk, "ssh workshop"), "allow", http.StatusOK)
			if !mayChange("attic") || !mayChange("cellar") {
				t.Fatal("an approval does not count")
			}
			change(loses)
			if mayChange("attic") {
				t.Error("an approval that lasts counts after its phone was lost")
			}
			if !mayChange("cellar") {
				t.Error("the approval of the other phone ended, too")
			}
			if kind, _ := b.need(desk, "ssh workshop"); kind == "" {
				t.Error("an approval for once counts after its phone was lost")
			}
			list := coretest.Decode[ConsentList](t, b.serve(desk).Get("/consents").Body.Bytes())
			for _, shown := range list.Items {
				if shown.State == "allowed" && shown.DecidedBy != "phone-2" {
					t.Errorf("the list shows %+v", shown)
				}
			}
		})
	}
}
