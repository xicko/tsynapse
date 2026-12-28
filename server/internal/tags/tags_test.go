package tags

import (
	"bytes"
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	deskID   = "desk"
	reportID = "0197f0a0-0000-7000-8000-000000000001"
)

var (
	wakeDesk  = core.Action{Kind: core.ActionWake, DeviceID: deskID}
	runReport = core.Action{Kind: core.ActionRunJob, JobID: reportID}
)

type actionsStandIn struct {
	mutex   sync.Mutex
	targets map[core.Action]core.ActionTarget
	ran     []core.Action
	sources []core.ActionSource
	failure error
}

func (a *actionsStandIn) Target(_ context.Context, action core.Action) (core.ActionTarget, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	target, found := a.targets[action]
	if !found {
		return core.ActionTarget{}, core.ErrNotFound
	}
	return target, nil
}

func (a *actionsStandIn) Preview(ctx context.Context, action core.Action) (wording.Text, error) {
	target, err := a.Target(ctx, action)
	return target.Name, err
}

func (a *actionsStandIn) Run(_ context.Context, source core.ActionSource, action core.Action) (core.Deed, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.ran = append(a.ran, action)
	a.sources = append(a.sources, source)
	return core.Deed{Said: wording.AsIs("Did " + a.targets[action].Name.String())}, a.failure
}

func (a *actionsStandIn) forget(action core.Action) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	delete(a.targets, action)
}

type rulesStandIn struct {
	mutex sync.Mutex
	count int
	told  []string
}

func (r *rulesStandIn) Note(moment core.Moment) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	state := " open"
	if moment.IsLocked {
		state = " locked"
	}
	r.told = append(r.told, moment.TagID+state)
}

func (r *rulesStandIn) CountStartedBy(context.Context, core.Moment) (int, error) {
	return r.count, nil
}

type bench struct {
	*coretest.Fixture
	t       *testing.T
	actions *actionsStandIn
	rules   *rulesStandIn
	service *Service
	api     humatest.TestAPI
	now     time.Time
}

func newBench(t *testing.T) *bench {
	t.Helper()
	made := &bench{Fixture: coretest.New(databasetest.New(t)), t: t, now: time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)}
	made.actions = &actionsStandIn{targets: map[core.Action]core.ActionTarget{
		wakeDesk:  {Name: wording.AsIs("desk")},
		runReport: {Name: wording.AsIs("Report"), StartsAgent: true},
	}}
	made.Dependencies.Now = func() time.Time { return made.now }
	made.rules = &rulesStandIn{}
	made.service = New(made.Dependencies, made.actions, made.rules)
	made.api = coretest.Serve(t, made.service, coretest.Caller)
	return made
}

func (b *bench) create(name string, action core.Action) NewTag {
	b.t.Helper()
	response := b.api.Post("/tags", map[string]any{"name": name, "action": action})
	coretest.WantStatus(b.t, response.Code, http.StatusCreated)
	if kept := response.Header().Get("Cache-Control"); kept != "no-store" {
		b.t.Fatalf("Cache-Control = %q", kept)
	}
	return coretest.Decode[NewTag](b.t, response.Body.Bytes())
}

func (b *bench) list() []Tag {
	b.t.Helper()
	response := b.api.Get("/tags")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[Tag]](b.t, response.Body.Bytes()).Items
}

func (b *bench) tap(code string, locked bool) TagTap {
	b.t.Helper()
	response := b.api.Post("/tag-taps", map[string]any{"code": code, "locked": locked})
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[TagTap](b.t, response.Body.Bytes())
}

func (b *bench) wantTapRefused(code string, status int, kind string) {
	b.t.Helper()
	response := b.api.Post("/tag-taps", map[string]any{"code": code})
	coretest.WantStatus(b.t, response.Code, status)
	if problem := coretest.Decode[huma.ErrorModel](b.t, response.Body.Bytes()); problem.Type != kind {
		b.t.Fatalf("the refusal has the type %q, want %q", problem.Type, kind)
	}
}

func (b *bench) wantRan(want ...core.Action) {
	b.t.Helper()
	b.actions.mutex.Lock()
	defer b.actions.mutex.Unlock()
	if !slices.Equal(b.actions.ran, want) {
		b.t.Fatalf("ran %v, want %v", b.actions.ran, want)
	}
}

func (b *bench) wantAudit(want ...coretest.AuditEntry) {
	b.t.Helper()
	if got := b.Audit.Entries(); !slices.Equal(got, want) {
		b.t.Fatalf("audit = %v, want %v", got, want)
	}
}

func tapped(tag Tag, outcome core.Outcome) coretest.AuditEntry {
	return coretest.AuditEntry{Action: "tag.tap", Target: tag.ID, Outcome: outcome}
}

func TestATagIsMadeChangedAndDeleted(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	made := bench.create("  Desk  ", wakeDesk)
	if made.Tag.Name != "Desk" || made.Tag.TargetName != "desk" || made.Tag.LastTappedAt != nil {
		t.Fatalf("made %+v", made.Tag)
	}

	changed := bench.api.Patch("/tags/"+made.Tag.ID, map[string]any{"action": runReport})
	coretest.WantStatus(t, changed.Code, http.StatusOK)
	if tag := coretest.Decode[Tag](t, changed.Body.Bytes()); tag.Name != "Desk" || tag.Action != runReport || tag.TargetName != "Report" {
		t.Fatalf("changed to %+v", tag)
	}
	bench.tap(made.Code, false)
	bench.wantRan(runReport)

	coretest.WantStatus(t, bench.api.Delete("/tags/"+made.Tag.ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, bench.api.Delete("/tags/"+made.Tag.ID).Code, http.StatusNotFound)
	bench.now = bench.now.Add(time.Minute)
	bench.wantTapRefused(made.Code, http.StatusNotFound, "urn:tsynapse:unknown-tag")
	bench.wantRan(runReport)
	if got, want := bench.Events.Published(), slices.Repeat([]events.Type{events.TagsUpdated}, 4); !slices.Equal(got, want) {
		t.Fatalf("published %v, want %v", got, want)
	}
}

func TestTheCodeIsAnsweredOnceAndNeverStored(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	made := bench.create("Desk", wakeDesk)
	bench.tap(made.Code, false)

	if listed := bench.api.Get("/tags").Body.String(); strings.Contains(listed, made.Code) {
		t.Fatalf("the list has the code: %s", listed)
	}
	var stored []byte
	if err := bench.Dependencies.Database.QueryRow(t.Context(), "SELECT code_hash FROM tags").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(stored, []byte(made.Code)) || len(stored) != 32 {
		t.Fatalf("stored %q", stored)
	}
	bench.wantAudit(tapped(made.Tag, core.Succeeded))
}

func TestTagsAreRefused(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	for name, body := range map[string]map[string]any{
		"a blank name":       {"name": "  ", "action": wakeDesk},
		"an unknown device":  {"name": "Desk", "action": core.Action{Kind: core.ActionWake, DeviceID: "other"}},
		"an unknown action":  {"name": "Desk", "action": map[string]any{"kind": "explode"}},
		"a message":          {"name": "Desk", "action": core.Action{Kind: core.ActionMessage, Text: "Hello"}},
		"a ringing phone":    {"name": "Desk", "action": core.Action{Kind: core.ActionRing, DeviceID: "n1"}},
		"no action":          {"name": "Desk"},
		"rules of a device":  {"name": "Desk", "action": core.Action{Kind: core.ActionStartRules, DeviceID: deskID}},
		"a name of one zero": {"name": "\x00", "action": wakeDesk},
	} {
		if code := bench.api.Post("/tags", body).Code; code != http.StatusUnprocessableEntity {
			t.Errorf("%s gave %d", name, code)
		}
	}
	if left := bench.list(); len(left) != 0 {
		t.Fatalf("stored %+v", left)
	}
}

func TestAnUnknownCodeDoesNothing(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.create("Desk", wakeDesk)
	bench.wantTapRefused(newCode(), http.StatusNotFound, "urn:tsynapse:unknown-tag")
	coretest.WantStatus(t, bench.api.Post("/tag-taps", map[string]any{"code": "short"}).Code, http.StatusUnprocessableEntity)
	bench.wantRan()
	bench.wantAudit(coretest.AuditEntry{Action: "tag.tap", Target: "unknown", Outcome: core.Refused})
}

func TestTapsAtTheSameTimeCountOnce(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	made := bench.create("Desk", wakeDesk)

	var group sync.WaitGroup
	states := make([]string, 4)
	for index := range states {
		group.Go(func() { states[index] = bench.tap(made.Code, false).State })
	}
	group.Wait()
	slices.Sort(states)
	if want := []string{"done", "repeated", "repeated", "repeated"}; !slices.Equal(states, want) {
		t.Fatalf("states = %v, want %v", states, want)
	}
	bench.wantRan(wakeDesk)

	bench.now = bench.now.Add(tapRest)
	if again := bench.tap(made.Code, false); again.State != "done" || again.Message != "Did desk" {
		t.Fatalf("a later tap gave %+v", again)
	}
	bench.wantRan(wakeDesk, wakeDesk)
	bench.wantAudit(tapped(made.Tag, core.Succeeded), tapped(made.Tag, core.Succeeded))
	if tag := bench.list()[0]; tag.LastTappedAt == nil || !tag.LastTappedAt.Equal(bench.now) {
		t.Fatalf("last tapped at %v, want %v", tag.LastTappedAt, bench.now)
	}
}

func TestATagOfSomethingThatIsGoneDoesNothing(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	made := bench.create("Desk", wakeDesk)
	bench.actions.forget(wakeDesk)
	bench.wantTapRefused(made.Code, http.StatusConflict, "urn:tsynapse:tag-target-gone")
	bench.wantRan()
	bench.wantAudit(tapped(made.Tag, core.Refused))
	if tag := bench.list()[0]; tag.TargetName != "" || tag.LastTappedAt != nil {
		t.Fatalf("listed %+v", tag)
	}
}

func TestATapSaysWhyNothingWasDone(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		failure error
		outcome core.Outcome
	}{
		"refused": {huma.Error429TooManyRequests("woken less than a minute ago"), core.Refused},
		"failed":  {huma.Error503ServiceUnavailable("no node can send packets"), core.Failed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench := newBench(t)
			made := bench.create("Desk", wakeDesk)
			bench.actions.failure = test.failure
			response := bench.api.Post("/tag-taps", map[string]any{"code": made.Code})
			if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Detail != test.failure.Error() {
				t.Fatalf("answered %d %q", response.Code, problem.Detail)
			}
			bench.wantAudit(tapped(made.Tag, test.outcome))
		})
	}
}

func TestATapThatFailedDoesNotCount(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	made := bench.create("Desk", wakeDesk)
	bench.actions.failure = huma.Error503ServiceUnavailable("no node can send packets")
	bench.wantTapRefused(made.Code, http.StatusServiceUnavailable, "")
	if tag := bench.list()[0]; tag.LastTappedAt != nil {
		t.Fatalf("a failed tap counts at %v", tag.LastTappedAt)
	}

	bench.actions.failure = nil
	if again := bench.tap(made.Code, false); again.State != "done" {
		t.Fatalf("the next tap gave %+v", again)
	}
	succeeded := bench.now

	bench.now = bench.now.Add(tapRest)
	bench.actions.failure = huma.Error503ServiceUnavailable("no node can send packets")
	bench.wantTapRefused(made.Code, http.StatusServiceUnavailable, "")
	if tag := bench.list()[0]; tag.LastTappedAt == nil || !tag.LastTappedAt.Equal(succeeded) {
		t.Fatalf("last tapped at %v, want %v", tag.LastTappedAt, succeeded)
	}
}

func TestATapThatFailedAfterItStartedRulesStillCounts(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	made := bench.create("Desk", wakeDesk)
	bench.rules.count = 1
	bench.actions.failure = huma.Error503ServiceUnavailable("no node can send packets")
	bench.wantTapRefused(made.Code, http.StatusServiceUnavailable, "")
	bench.actions.failure = nil
	if again := bench.tap(made.Code, false); again.State != "repeated" {
		t.Fatalf("the next tap gave %+v, so its rules started twice", again)
	}
}

func TestATapStartsRules(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	door, desk := bench.create("Door", startRules), bench.create("Desk", wakeDesk)
	if door.Tag.TargetName != "its rules" {
		t.Errorf("the tag is for %q", door.Tag.TargetName)
	}
	bench.wantTapRefused(door.Code, http.StatusConflict, "urn:tsynapse:tag-without-rules")
	bench.rules.count = 1
	if locked := bench.tap(door.Code, true); locked.State != "locked" {
		t.Errorf("a locked phone got %+v", locked)
	}
	if done := bench.tap(door.Code, false); done.State != "done" || done.Message != "Started its rules" {
		t.Errorf("the tap gave %+v", done)
	}
	bench.tap(door.Code, false)
	bench.tap(desk.Code, true)
	bench.wantRan(wakeDesk)
	if want := []string{door.Tag.ID + " open", desk.Tag.ID + " locked"}; !slices.Equal(bench.rules.told, want) {
		t.Errorf("told %q, want %q", bench.rules.told, want)
	}
}

func TestOnlyAPromptAsksForTheAppLock(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	desk, report := bench.create("Desk", wakeDesk), bench.create("Report", runReport)

	if locked := bench.tap(report.Code, true); locked.State != "locked" {
		t.Fatalf("a locked phone got %+v", locked)
	}
	bench.wantRan()
	bench.wantAudit()

	if opened := bench.tap(report.Code, false); opened.State != "done" {
		t.Fatalf("an opened phone got %+v", opened)
	}
	if woken := bench.tap(desk.Code, true); woken.State != "done" {
		t.Fatalf("waking on a locked phone gave %+v", woken)
	}
	bench.wantRan(runReport, wakeDesk)
}

func TestATapAnswersInTheLanguageOfTheReader(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	door := bench.create("Door", startRules)
	bench.rules.count = 1
	if listed := coretest.AnswerIn[core.Page[Tag]](t, "mn", bench.service, http.MethodGet, "/tags", nil).Items; len(listed) != 1 || listed[0].TargetName != "дүрмүүд нь" {
		t.Errorf("listed %+v", listed)
	}
	for _, test := range []struct {
		isLocked bool
		want     string
	}{
		{true, "Дүрмүүдийг нь эхлүүлэхийн тулд tsynapse-ийн түгжээг тайлна уу"},
		{false, "Дүрмүүд нь эхэллээ"},
		{false, "Хоёр удаа уншуулсан, нэг удаад тооцно"},
	} {
		tap := map[string]any{"code": door.Code, "locked": test.isLocked}
		if got := coretest.AnswerIn[TagTap](t, "mn", bench.service, http.MethodPost, "/tag-taps", tap); got.Message != test.want {
			t.Errorf("the tap says %q, want %q", got.Message, test.want)
		}
	}
}
