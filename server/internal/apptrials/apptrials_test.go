package apptrials

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	bench  = "bench"
	tablet = "tablet"
	pocket = "pocket"

	oldApp = 100
	newApp = 200
)

type house struct {
	t       *testing.T
	fixture *coretest.Fixture
	service *Service
	now     time.Time
	marked  string
	carried string
	code    int64
}

func (h *house) AndroidApp() (version string, versionCode int64) { return "2027-01-02-abc", h.code }

func (h *house) IsTestPhone(_ context.Context, deviceID string) (bool, error) {
	return deviceID == h.marked, nil
}

func (h *house) CarriedPhone(context.Context) (string, error) { return h.carried, nil }

func newHouse(t *testing.T) *house {
	t.Helper()
	pool := databasetest.New(t)
	if _, err := pool.Exec(t.Context(), "INSERT INTO devices (id, name, hostname, os, addresses, online) SELECT name, name || '.example.ts.net', name, 'android', '{}', true FROM unnest(ARRAY['bench', 'tablet', 'pocket']) AS name"); err != nil {
		t.Fatal(err)
	}
	h := &house{t: t, fixture: coretest.New(pool), now: time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC), carried: pocket, code: newApp}
	for _, name := range []string{bench, tablet, pocket} {
		h.fixture.Devices.Items = append(h.fixture.Devices.Items, core.Device{ID: name, Name: name + ".example.ts.net", OS: "android"})
	}
	h.fixture.Dependencies.Now = func() time.Time { return h.now }
	h.service = New(h.fixture.Dependencies, h, h, h)
	return h
}

func (h *house) says(deviceID string, run AppRun) AppTurn {
	h.t.Helper()
	caller := identity.Caller{Login: "me@example.com", DeviceID: deviceID}
	response := coretest.Serve(h.t, h.service, caller).Put("/devices/"+deviceID+"/app-run", run)
	coretest.WantStatus(h.t, response.Code, http.StatusOK)
	return coretest.Decode[AppTurn](h.t, response.Body.Bytes())
}

func old() AppRun { return AppRun{VersionCode: oldApp, Follows: true, KnowsEnds: true} }

func (h *house) knows(deviceIDs ...string) {
	h.t.Helper()
	for _, deviceID := range deviceIDs {
		h.says(deviceID, old())
	}
}

func (h *house) wants(deviceID string, isReady bool) AppTurn {
	h.t.Helper()
	run := old()
	run.Next = &NextApp{VersionCode: newApp, Ready: isReady}
	return h.says(deviceID, run)
}

func (h *house) runs(deviceID string, onScreen, quiet time.Duration, badEnds int32) AppTurn {
	h.t.Helper()
	return h.says(deviceID, AppRun{VersionCode: newApp, Follows: true, KnowsEnds: true, OnScreenSeconds: int64(onScreen / time.Second), QuietSeconds: int64(quiet / time.Second), BadEnds: badEnds})
}

func (h *house) shown() AppTrial {
	h.t.Helper()
	return coretest.Decode[AppTrial](h.t, coretest.Serve(h.t, h.service, coretest.Caller).Get("/app-trial").Body.Bytes())
}

func (h *house) wantGoes(deviceID string, isReady, want bool) {
	h.t.Helper()
	if turn := h.wants(deviceID, isReady); turn.Goes != want {
		h.t.Fatalf("%s was told %+v, want %t", deviceID, turn, want)
	}
}

func TestTheOnlyPhoneNeverWaits(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	if shown := h.shown(); shown.State != noTrial || shown.VersionCode != newApp {
		t.Fatalf("before any phone the page shows %+v", shown)
	}
	h.wantGoes(pocket, false, true)
	h.wantGoes(pocket, true, true)
}

func TestTheCarriedPhoneIsTheLast(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.marked = bench
	h.knows(bench, tablet, pocket)
	h.wantGoes(pocket, true, false)
	h.wantGoes(tablet, true, false)
	if turn := h.wants(tablet, false); turn.TriedBy != bench || turn.State != trying || turn.NeededSeconds != 300 {
		t.Fatalf("the tablet hears %+v", turn)
	}
	h.wantGoes(bench, true, true)
	h.wantGoes(tablet, true, false)

	if turn := h.runs(bench, 3*time.Minute, time.Hour, 0); !turn.Goes || turn.State != trying {
		t.Fatalf("the phone that tries hears %+v", turn)
	}
	if turn := h.wants(pocket, true); turn.Goes || turn.OnScreenSeconds != 180 {
		t.Fatalf("the carried phone hears %+v", turn)
	}
	shown := h.shown()
	if *shown.TriedBy != (TrialPhone{DeviceID: bench, Name: bench}) || !shown.Installed || !slices.Equal(shown.Waiting, []TrialPhone{{DeviceID: pocket, Name: pocket}, {DeviceID: tablet, Name: tablet}}) || !shown.PassesAt.Equal(h.now.Add(11*time.Hour)) {
		t.Fatalf("the page shows %+v", shown)
	}
	if turn := h.runs(bench, 5*time.Minute, time.Hour, 1); turn.State != passed {
		t.Fatalf("after the trial the phone hears %+v", turn)
	}
	h.wantGoes(tablet, true, true)
	h.wantGoes(pocket, true, true)
	if shown := h.shown(); shown.State != passed {
		t.Fatalf("after the trial the page shows %+v", shown)
	}
}

func TestAPhoneThatNobodyOpensHoldsTheOthersForHalfADay(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.knows(tablet, pocket)
	h.wantGoes(tablet, true, true)
	h.runs(tablet, 0, time.Minute, 0)
	h.wantGoes(pocket, true, false)
	h.now = h.now.Add(12 * time.Hour)
	h.runs(tablet, 0, 12*time.Hour, 0)
	h.wantGoes(pocket, true, true)
}

func TestWhoGoesWhenTheFirstOneIsSilent(t *testing.T) {
	t.Parallel()
	for _, step := range []struct {
		name  string
		first AppRun
		after time.Duration
		want  bool
	}{
		{"it was there an hour ago", old(), time.Hour, false},
		{"it had half a day", old(), 12 * time.Hour, true},
		{"it does not update by itself", AppRun{VersionCode: oldApp, KnowsEnds: true}, 0, true},
		{"it cannot say why it ended", AppRun{VersionCode: oldApp, Follows: true}, 0, true},
		{"it has the version already", AppRun{VersionCode: newApp + 1, Follows: true, KnowsEnds: true}, 0, true},
	} {
		h := newHouse(t)
		h.says(tablet, step.first)
		h.wants(pocket, false)
		h.now = h.now.Add(step.after)
		if turn := h.wants(pocket, true); turn.Goes != step.want {
			t.Errorf("%s: the carried phone hears %+v", step.name, turn)
		}
	}
	h := newHouse(t)
	h.knows(tablet)
	h.now = h.now.Add(25 * time.Hour)
	h.wantGoes(pocket, true, true)
}

func TestATurnThatNobodyUsesGoesOn(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.knows(tablet, pocket)
	h.wantGoes(tablet, true, true)
	h.now = h.now.Add(11 * time.Hour)
	h.wantGoes(pocket, true, false)
	h.says(tablet, AppRun{VersionCode: oldApp, KnowsEnds: true})
	h.wantGoes(pocket, true, true)
	h.wantGoes(tablet, true, false)
}

func TestAVersionThatFailsStaysWhereItIs(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.knows(bench, tablet, pocket)
	h.wantGoes(tablet, true, true)
	h.runs(tablet, time.Minute, time.Minute, 1)
	if sent := h.fixture.Push.Sent(); len(sent) != 0 {
		t.Fatalf("one bad end was told: %+v", sent)
	}
	h.runs(tablet, 0, 0, 2)
	h.runs(tablet, 10*time.Minute, 13*time.Hour, 2)
	sent := h.fixture.Push.Sent()
	if len(sent) != 1 || !strings.HasSuffix(sent[0].Title.String(), tablet) || !strings.Contains(sent[0].Body.String(), "2 times") {
		t.Fatalf("the failure was told as %+v", sent)
	}
	h.now = h.now.Add(13 * time.Hour)
	h.wantGoes(pocket, true, false)
	if shown := h.shown(); shown.State != failed || shown.TriedBy.DeviceID != tablet || len(shown.Waiting) != 2 {
		t.Fatalf("the page shows %+v", shown)
	}

	h.code = newApp + 100
	broken := AppRun{VersionCode: newApp, Follows: true, KnowsEnds: true, BadEnds: 2, Next: &NextApp{VersionCode: h.code, Ready: true}}
	if turn := h.says(tablet, broken); !turn.Goes {
		t.Fatalf("the broken phone hears %+v about the repaired version", turn)
	}
	run := old()
	run.Next = &NextApp{VersionCode: h.code, Ready: true}
	if turn := h.says(bench, run); turn.Goes || turn.TriedBy != tablet {
		t.Fatalf("the others hear %+v about the repaired version", turn)
	}
}

func (h *house) wantsWithFaults(deviceID string, quiet time.Duration) AppTurn {
	h.t.Helper()
	run := old()
	run.BadEnds, run.QuietSeconds = tooManyEnds, int64(quiet/time.Second)
	run.Next = &NextApp{VersionCode: newApp, Ready: true}
	return h.says(deviceID, run)
}

func TestOnlyFreshFaultsLetAPhoneGoAhead(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.knows(tablet, pocket)
	if turn := h.wantsWithFaults(pocket, 30*24*time.Hour); turn.Goes {
		t.Fatalf("with old faults the carried phone goes first: %+v", turn)
	}
	h.wantGoes(tablet, true, true)
	if turn := h.wantsWithFaults(pocket, time.Minute); !turn.Goes {
		t.Fatalf("a phone that fails right now hears %+v", turn)
	}
	h.runs(tablet, 0, 0, 2)
	if turn := h.wantsWithFaults(pocket, time.Minute); turn.Goes || turn.State != failed {
		t.Fatalf("a phone that fails gets what fails on another one: %+v", turn)
	}
}

func TestThePageKeepsThePhoneThatTriedIt(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.marked = bench
	h.knows(bench, tablet, pocket)
	h.wantGoes(bench, true, true)
	h.now = h.now.Add(13 * time.Hour)
	h.knows(tablet, pocket)
	h.runs(tablet, 5*time.Minute, time.Hour, 0)
	h.now = h.now.Add(13 * time.Hour)
	h.knows(bench, pocket)
	if shown := h.shown(); shown.State != passed || shown.TriedBy.DeviceID != tablet || !shown.Installed || !slices.Equal(shown.Waiting, []TrialPhone{{DeviceID: bench, Name: bench}, {DeviceID: pocket, Name: pocket}}) {
		t.Fatalf("a day after the trial the page shows %+v", shown)
	}
}

type brokenPush struct {
	*coretest.Push
	isBroken bool
}

func (p *brokenPush) Send(ctx context.Context, message core.Message) error {
	if p.isBroken {
		return errors.New("the queue is full")
	}
	return p.Push.Send(ctx, message)
}

func TestAWarningThatWasNotTakenIsTriedAgainAlsoAfterARestart(t *testing.T) {
	t.Parallel()
	for name, reports := range map[string]AppRun{
		"it fails":     {VersionCode: newApp, Follows: true, KnowsEnds: true, BadEnds: 2},
		"it is silent": {VersionCode: oldApp, Follows: true, KnowsEnds: true, Next: &NextApp{VersionCode: newApp, Ready: true}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHouse(t)
			push := &brokenPush{Push: h.fixture.Push, isBroken: true}
			h.service.dependencies.Push = push
			h.marked = bench
			h.knows(bench, tablet, pocket)
			h.wantGoes(bench, true, true)
			teller := bench
			if reports.Next != nil {
				teller = pocket
				h.now = h.now.Add(12 * time.Hour)
			}
			h.says(teller, reports)
			h.wantGoes(tablet, true, false)
			h.service = New(h.service.dependencies, h, h, h)
			push.isBroken = false
			for range 2 {
				h.says(teller, reports)
			}
			if sent := push.Sent(); len(sent) != 1 {
				t.Fatalf("the warning was told as %+v", sent)
			}
		})
	}
}

func TestAVersionThatFailsLaterStopsAlsoWhenNobodyCanBeTold(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.marked = bench
	h.knows(bench, pocket)
	h.wantGoes(bench, true, true)
	if turn := h.runs(bench, 5*time.Minute, time.Hour, 0); turn.State != passed {
		t.Fatalf("after the trial the phone hears %+v", turn)
	}
	h.service.dependencies.Push = &brokenPush{Push: h.fixture.Push, isBroken: true}
	if turn := h.runs(bench, 6*time.Minute, 0, 2); turn.State != failed {
		t.Fatalf("after two bad ends the phone hears %+v", turn)
	}
	h.wantGoes(pocket, true, false)
}

func silentHouse(t *testing.T) *house {
	t.Helper()
	h := newHouse(t)
	h.marked = bench
	h.knows(bench, tablet, pocket)
	h.wantGoes(bench, true, true)
	h.now = h.now.Add(11 * time.Hour)
	h.wantGoes(pocket, true, false)
	h.wantGoes(tablet, true, false)
	if shown := h.shown(); shown.State != trying {
		t.Fatalf("within its turn the page shows %+v", shown)
	}
	h.now = h.now.Add(time.Hour)
	if shown := h.shown(); shown.State != silent || shown.TriedBy.DeviceID != bench || len(shown.Waiting) != 2 {
		t.Fatalf("after its turn the page shows %+v", shown)
	}
	for range 2 {
		if turn := h.wants(pocket, true); turn.Goes || turn.State != silent || turn.TriedBy != bench {
			t.Fatalf("the carried phone hears %+v", turn)
		}
		h.wantGoes(tablet, true, false)
	}
	sent := h.fixture.Push.Sent()
	if len(sent) != 1 || !strings.HasPrefix(sent[0].Title.String(), bench) || !strings.Contains(sent[0].Body.String(), "other phones") {
		t.Fatalf("the silence was told as %+v", sent)
	}
	h.now = h.now.Add(48 * time.Hour)
	if turn := h.wants(pocket, true); turn.Goes || turn.TriedBy != bench {
		t.Fatalf("two days later the carried phone hears %+v", turn)
	}
	return h
}

func TestAPhoneThatNeverComesBackHoldsTheOthers(t *testing.T) {
	t.Parallel()
	for name, opens := range map[string]func(*house){
		"it runs there after all":  func(h *house) { h.runs(bench, 0, 60*time.Hour, 0) },
		"it runs on another phone": func(h *house) { h.runs(tablet, 5*time.Minute, time.Hour, 0) },
		"a person gives it to all": func(h *house) {
			body := map[string]any{"versionCode": newApp}
			coretest.WantStatus(h.t, coretest.Serve(h.t, h.service, coretest.Caller).Put("/app-trial/given", body).Code, http.StatusNoContent)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := silentHouse(t)
			opens(h)
			h.wantGoes(pocket, true, true)
			if !slices.Contains(h.fixture.Push.Withdrawn(), pushKey) {
				t.Fatal("the message about the silence stays")
			}
		})
	}
}

func TestAPhoneThatComesBackWithTheOldAppTriesAgain(t *testing.T) {
	t.Parallel()
	h := silentHouse(t)
	h.wantGoes(bench, false, true)
	h.wantGoes(pocket, true, false)
	h.wantGoes(bench, true, true)
	h.wantGoes(pocket, true, false)
	if shown := h.shown(); shown.State != trying || shown.TriedBy.DeviceID != bench {
		t.Fatalf("the page shows %+v", shown)
	}
}

func TestATurnWithoutAnEndGoesToTheNextPhoneAlone(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.marked = bench
	h.knows(bench, tablet, pocket)
	h.wantGoes(bench, true, true)
	h.now = h.now.Add(12 * time.Hour)
	h.knows(bench, tablet)
	h.wantGoes(pocket, true, false)
	h.wantGoes(bench, true, false)
	h.wantGoes(tablet, true, true)
	h.wantGoes(pocket, true, false)
	if sent := h.fixture.Push.Sent(); len(sent) != 0 {
		t.Fatalf("a phone that was heard is told as silent: %+v", sent)
	}
}

func TestASecondInstallHidesNoSilence(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.marked = bench
	h.knows(tablet, pocket)
	h.wantGoes(bench, true, true)
	h.now = h.now.Add(11 * time.Hour)
	h.wantGoes(bench, false, true)
	h.wantGoes(bench, true, true)
	h.now = h.now.Add(time.Hour)
	if turn := h.wants(pocket, true); turn.Goes || turn.State != trying {
		t.Fatalf("an hour after the install the carried phone hears %+v", turn)
	}
	h.now = h.now.Add(time.Hour)
	if turn := h.wants(pocket, true); turn.Goes || turn.State != silent {
		t.Fatalf("two hours after the install the carried phone hears %+v", turn)
	}
	if sent := h.fixture.Push.Sent(); len(sent) != 1 {
		t.Fatalf("the silence was told as %+v", sent)
	}
}

func TestAPhoneThatNeverGetsItInstalledLosesItsTurn(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.marked = bench
	h.knows(tablet, pocket)
	h.wantGoes(bench, true, true)
	for range 11 {
		h.now = h.now.Add(time.Hour)
		h.wantGoes(bench, false, true)
		h.wantGoes(bench, true, true)
		h.wantGoes(tablet, true, false)
		h.wantGoes(pocket, true, false)
	}
	h.now = h.now.Add(time.Hour)
	h.wantGoes(bench, false, false)
	h.wantGoes(pocket, true, false)
	h.wantGoes(tablet, true, true)
	if sent := h.fixture.Push.Sent(); len(sent) != 0 {
		t.Fatalf("a phone that was heard is told as silent: %+v", sent)
	}
}

func TestAPhoneThatIsRemovedHoldsNobody(t *testing.T) {
	t.Parallel()
	for name, hours := range map[string]time.Duration{"within its turn": 1, "after it was silent": 12} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHouse(t)
			h.marked = bench
			h.knows(bench, tablet, pocket)
			h.wantGoes(bench, true, true)
			h.now = h.now.Add(hours * time.Hour)
			h.wantGoes(pocket, true, false)
			if _, err := h.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE devices SET removed_at = $1 WHERE id = 'bench'", h.now); err != nil {
				t.Fatal(err)
			}
			h.wantGoes(pocket, true, false)
			if shown := h.shown(); shown.State != trying || shown.TriedBy.DeviceID != tablet {
				t.Fatalf("the page shows %+v", shown)
			}
			h.wantGoes(tablet, true, true)
		})
	}
}

func TestAPersonGivesItToAllPhones(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.knows(tablet, pocket)
	h.wantGoes(tablet, true, true)
	h.runs(tablet, 0, 0, 2)
	h.wantGoes(pocket, true, false)
	press := func(caller identity.Caller, code int64, want int) {
		t.Helper()
		body := map[string]any{"versionCode": code}
		coretest.WantStatus(t, coretest.Serve(t, h.service, caller).Put("/app-trial/given", body).Code, want)
	}
	press(identity.Caller{DeviceID: "server", Tags: []string{"tag:server"}}, newApp, http.StatusForbidden)
	press(coretest.Caller, oldApp, http.StatusConflict)
	h.wantGoes(pocket, true, false)
	press(coretest.Caller, newApp, http.StatusNoContent)
	h.wantGoes(pocket, true, true)
	h.runs(tablet, 0, 0, 3)
	if shown := h.shown(); shown.State != given {
		t.Fatalf("after the press the page shows %+v", shown)
	}
	var outcomes []core.Outcome
	for _, entry := range h.fixture.Audit.Entries() {
		outcomes = append(outcomes, entry.Outcome)
	}
	if want := []core.Outcome{core.Refused, core.Refused, core.Succeeded}; !slices.Equal(outcomes, want) {
		t.Fatalf("the audit log has %v, want %v", outcomes, want)
	}
	coretest.WantStatus(t, coretest.Serve(t, h.service, coretest.Caller).Put("/devices/"+tablet+"/app-run", old()).Code, http.StatusForbidden)
}
