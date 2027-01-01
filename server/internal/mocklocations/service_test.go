package mocklocations

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	phoneID = "phone"
	path    = "/devices/" + phoneID + "/mock-location"
)

var (
	laptop = identity.Caller{Login: "me@example.com", DeviceID: "laptop", DeviceName: "laptop.example.ts.net"}
	itself = identity.Caller{Login: "me@example.com", DeviceID: phoneID, DeviceName: "phone.example.ts.net"}
	agent  = uuid.MustParse("0190a000-0000-7000-8000-000000000001")
	route  = []core.GeoPoint{{Latitude: 52.5, Longitude: 13.4}, {Latitude: 52.51, Longitude: 13.4}, {Latitude: 52.51, Longitude: 13.42}}
)

type bench struct {
	t       *testing.T
	service *Service
	fixture *coretest.Fixture
	desk    humatest.TestAPI
	phone   humatest.TestAPI

	mutex    sync.Mutex
	now      time.Time
	hasApp   bool
	isActive bool
	isHeld   bool
	refusal  error
	allowed  int
	atPhone  chan struct{}
}

func (b *bench) ReachesApp(context.Context, string) (bool, error) { return b.hasApp, nil }

func (b *bench) AllowMockLocation(context.Context, string) error {
	if b.atPhone != nil {
		<-b.atPhone
	}
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.allowed++
	return b.refusal
}

func (b *bench) Holds(context.Context, uuid.UUID, string) (bool, error) { return b.isHeld, nil }

type users struct {
	core.PhoneUsers
	bench *bench
}

func (u users) PhoneUser(_ context.Context, sessionID uuid.UUID) (core.PhoneUser, error) {
	return core.PhoneUser{SessionID: sessionID, Title: "Try the map", IsActive: u.bench.isActive}, nil
}

func newBench(t *testing.T) *bench {
	t.Helper()
	pool := databasetest.New(t)
	b := &bench{t: t, fixture: coretest.New(pool), now: time.Date(2026, 1, 2, 15, 0, 0, 0, time.UTC), hasApp: true, isActive: true}
	for _, id := range []string{phoneID, laptop.DeviceID} {
		if _, err := pool.Exec(t.Context(), "INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ($1, $1 || '.example.ts.net', $1, 'android', '{}', true)", id); err != nil {
			t.Fatal(err)
		}
	}
	b.fixture.Devices.Items = []core.Device{{ID: phoneID, Name: "phone.example.ts.net", OS: "android"}, {ID: "laptop", Name: "laptop.example.ts.net", OS: "linux"}}
	b.fixture.Dependencies.Now = func() time.Time { return b.now }
	b.service = New(b.fixture.Dependencies, b, b, users{bench: b}, b)
	b.desk, b.phone = coretest.Serve(t, b.service, laptop), coretest.Serve(t, b.service, itself)
	return b
}

func (b *bench) start() MockLocation {
	b.t.Helper()
	return b.wants(b.desk.Put(path, map[string]any{"points": route, "metersPerSecond": 10}))
}

type answer interface {
	Result() *http.Response
}

func (b *bench) wants(response answer) MockLocation {
	b.t.Helper()
	result := response.Result()
	coretest.WantStatus(b.t, result.StatusCode, http.StatusOK)
	return b.state()
}

func (b *bench) state() MockLocation {
	b.t.Helper()
	read := b.desk.Get(path)
	coretest.WantStatus(b.t, read.Code, http.StatusOK)
	return coretest.Decode[MockLocation](b.t, read.Body.Bytes())
}

func (b *bench) reports(revision int64, state, problem string) MockLocation {
	b.t.Helper()
	body := map[string]any{"revision": revision, "state": state}
	if problem != "" {
		body["problem"] = problem
	}
	return b.wants(b.phone.Post(path+"/report", body))
}

func (b *bench) settle() MockLocation {
	b.t.Helper()
	if _, err := b.service.settle(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
	return b.state()
}

func (b *bench) wantsRecorded(wanted ...string) {
	b.t.Helper()
	recorded := []string{}
	for _, entry := range b.fixture.Audit.Entries() {
		recorded = append(recorded, entry.Action+" "+string(entry.Outcome))
	}
	if !slices.Equal(recorded, wanted) {
		b.t.Fatalf("recorded %q, want %q", recorded, wanted)
	}
}

func (b *bench) begins(whileHeld bool) {
	b.t.Helper()
	id := agent
	if _, err := b.service.begin(b.t.Context(), phoneID, wish{points: route, metersPerSecond: 10, repeat: repeatOnce, lasts: time.Hour, starter: "Try the map", sessionID: &id, whileHeld: whileHeld}); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) nudges() int { return len(b.fixture.Push.Nudged(core.NudgeMockLocation)) }

func wantState(t *testing.T, got MockLocation, state, problem string) {
	t.Helper()
	if got.State != state || got.Problem != problem {
		t.Fatalf("it is %s %s, want %s %s", got.State, got.Problem, state, problem)
	}
}

func TestAPhoneNeverJumpsWhenSomethingChanges(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if none := b.state(); none.State != stateStopped || none.Revision != 0 || none.StartedBy != nil {
		t.Fatalf("a phone without one has %+v", none)
	}
	started := b.start()
	wantState(t, started, stateAsked, "")
	if started.StartedBy.Name != "laptop" || !started.EndsAt.Equal(b.now.Add(time.Hour)) || b.nudges() != 1 {
		t.Fatalf("it starts as %+v after %d nudges", started, b.nudges())
	}
	wantState(t, b.reports(started.Revision, stateRunning, ""), stateRunning, "")
	b.now = b.now.Add(30 * time.Second)
	faster := b.wants(b.desk.Patch(path, map[string]any{"metersPerSecond": 20}))
	if faster.State != stateRunning || faster.Travelled != 300 || !faster.Since.Equal(b.now) || faster.Revision <= started.Revision || faster.PhoneRevision != started.Revision || b.nudges() != 2 {
		t.Fatalf("after a change of the speed it is %+v", faster)
	}
	b.now = b.now.Add(10 * time.Second)
	paused := b.wants(b.desk.Patch(path, map[string]any{"isPaused": true}))
	b.now = b.now.Add(10 * time.Minute)
	b.wants(b.desk.Patch(path, map[string]any{"isPaused": false}))
	resumed := b.wants(b.desk.Patch(path, map[string]any{"minutes": 5}))
	if paused.Travelled != 500 || resumed.Travelled != 500 || !resumed.EndsAt.Equal(b.now.Add(5*time.Minute)) {
		t.Fatalf("a pause goes from %+v to %+v", paused, resumed)
	}
}

func TestAPhoneThatDoesNotAnswerHasFailed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	started := b.start()
	b.now = b.now.Add(answersWithin - time.Second)
	wantState(t, b.settle(), stateAsked, "")
	b.now = b.now.Add(time.Second)
	wantState(t, b.settle(), stateFailed, problemNoAnswer)
	coretest.WantStatus(t, b.desk.Patch(path, map[string]any{"isPaused": true}).Code, http.StatusConflict)
	wantState(t, b.reports(started.Revision, stateRunning, ""), stateFailed, problemNoAnswer)
	wantState(t, b.state(), stateFailed, problemNoAnswer)
}

func TestAMockLocationEndsAndItsRouteIsForgotten(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	started := b.start()
	b.reports(started.Revision, stateRunning, "")
	b.now = started.EndsAt
	wantState(t, b.state(), stateStopped, "")
	coretest.WantStatus(t, b.desk.Patch(path, map[string]any{"minutes": 5}).Code, http.StatusConflict)
	b.settle()
	var points string
	if err := b.fixture.Dependencies.Database.QueryRow(t.Context(), "SELECT points FROM mock_locations").Scan(&points); err != nil || points != "[]" {
		t.Fatalf("the hub keeps the route %s, %v", points, err)
	}
	if b.nudges() != 1 {
		t.Error("the phone is woken although it ends by itself")
	}
	coretest.WantStatus(t, b.desk.Patch(path, map[string]any{"minutes": 5}).Code, http.StatusConflict)
}

func TestAStopOnThePhoneCounts(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first := b.start()
	b.reports(first.Revision, stateRunning, "")
	b.wants(b.desk.Patch(path, map[string]any{"metersPerSecond": 20}))
	stopped := b.reports(first.Revision, stateStopped, "")
	if stopped.State != stateStopped || stopped.PhoneRevision != stopped.Revision || b.nudges() != 2 {
		t.Fatalf("after a stop on the phone it is %+v with %d nudges", stopped, b.nudges())
	}
	b.start()
	wantState(t, b.reports(first.Revision, stateStopped, ""), stateAsked, "")
	wantState(t, b.reports(first.Revision, stateFailed, "location-off"), stateAsked, "")
	wantState(t, b.wants(b.desk.Delete(path)), stateStopped, "")
	if b.nudges() != 4 {
		t.Errorf("the phone was woken %d times", b.nudges())
	}
	wantState(t, b.reports(first.Revision, stateRunning, ""), stateStopped, "")
}

func TestAPhoneThatHasNotHeardOfAStopStaysInTheList(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	listed := func() []MockLocationNote {
		read := b.desk.Get("/mock-locations")
		coretest.WantStatus(t, read.Code, http.StatusOK)
		return coretest.Decode[MockLocationList](t, read.Body.Bytes()).Items
	}
	started := b.start()
	b.reports(started.Revision, stateRunning, "")
	if all := listed(); len(all) != 1 || !all[0].IsConfirmed {
		t.Fatalf("a phone that answered is %+v", all)
	}
	b.wants(b.desk.Patch(path, map[string]any{"minutes": 5}))
	stopped := b.wants(b.desk.Delete(path))
	if !stopped.MayLastUntil.Equal(started.EndsAt) || stopped.EndsAt.After(b.now) {
		t.Fatalf("a phone that heard only of the start is %+v", stopped)
	}
	if all := listed(); len(all) != 1 || all[0].State != stateStopped || all[0].IsConfirmed || !all[0].MayLastUntil.Equal(started.EndsAt) {
		t.Fatalf("a stop that the phone has not heard of is %+v", all)
	}
	b.now = started.EndsAt
	if all := listed(); len(all) != 0 {
		t.Fatalf("after the longest time it is %+v", all)
	}
	b.now = started.EndsAt.Add(-time.Minute)
	b.reports(stopped.Revision, stateStopped, "")
	if all := listed(); len(all) != 0 {
		t.Fatalf("after the phone confirmed the stop it is %+v", all)
	}
}

func TestASecondStopNeverShortensHowLongThePhoneMayGoOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first := b.start()
	b.reports(first.Revision, stateRunning, "")
	b.wants(b.desk.Delete(path))
	b.now = b.now.Add(time.Minute)
	b.wants(b.desk.Put(path, map[string]any{"points": route, "minutes": 5}))
	for range 2 {
		b.now = b.now.Add(time.Minute)
		if stopped := b.wants(b.desk.Delete(path)); stopped.State != stateStopped || !stopped.MayLastUntil.Equal(first.EndsAt) {
			t.Fatalf("a phone that heard only of the first start is %+v", stopped)
		}
	}
	if confirmed := b.reports(b.state().Revision, stateStopped, ""); confirmed.MayLastUntil.After(b.now) || confirmed.PhoneRevision != confirmed.Revision {
		t.Fatalf("a phone that confirmed the stop is %+v", confirmed)
	}
}

func TestNothingIsLeftOfAStartThatThePhoneRefused(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.reports(b.start().Revision, stateFailed, "location-off")
	b.now = b.now.Add(time.Second)
	if stopped := b.wants(b.desk.Delete(path)); stopped.MayLastUntil.After(b.now) {
		t.Fatalf("a phone that had refused it is %+v", stopped)
	}
}

func TestAShorterTimeThatThePhoneMissedIsNotOverYet(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	started := b.start()
	b.reports(started.Revision, stateRunning, "")
	shorter := b.wants(b.desk.Patch(path, map[string]any{"minutes": 5}))
	b.now = shorter.EndsAt
	over := b.settle()
	if over.State != stateStopped || over.PhoneRevision == over.Revision || !over.MayLastUntil.Equal(started.EndsAt) {
		t.Fatalf("after a shorter time that the phone missed it is %+v", over)
	}
}

func TestOnlyThePhoneSaysWhatItDoes(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	started := b.start()
	coretest.WantStatus(t, b.desk.Post(path+"/report", map[string]any{"revision": started.Revision, "state": stateRunning}).Code, http.StatusForbidden)
	wantState(t, b.state(), stateAsked, "")
}

func TestOnlyAnAndroidPhoneWithTheAppIsAsked(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	body := map[string]any{"points": route}
	coretest.WantStatus(t, b.desk.Put("/devices/laptop/mock-location", body).Code, http.StatusConflict)
	coretest.WantStatus(t, b.desk.Put("/devices/nobody/mock-location", body).Code, http.StatusNotFound)
	b.hasApp = false
	coretest.WantStatus(t, b.desk.Put(path, body).Code, http.StatusConflict)
	if b.nudges() != 0 {
		t.Error("a phone was woken")
	}
}

func TestTheHubAllowsItOnceOverADB(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.atPhone = make(chan struct{})
	started := b.start()
	wantState(t, b.reports(started.Revision, stateFailed, problemNotAllowed), stateAsked, "")
	changed := b.wants(b.desk.Patch(path, map[string]any{"metersPerSecond": 20}))
	wantState(t, b.reports(changed.Revision, stateFailed, problemNotAllowed), stateAsked, "")
	close(b.atPhone)
	until.True(t, "the phone is asked again after a change", func() bool { return b.state().Revision > changed.Revision })
	again := b.state()
	if again.State != stateAsked || again.MetersPerSecond != 20 || b.nudges() != 3 {
		t.Fatalf("it is %+v after %d nudges", again, b.nudges())
	}
	wantState(t, b.reports(changed.Revision, stateFailed, problemNotAllowed), stateAsked, "")
	wantState(t, b.reports(again.Revision, stateRunning, ""), stateRunning, "")
	wantState(t, b.reports(changed.Revision, stateFailed, "location-off"), stateRunning, "")
	b.refusal = errors.New("no computer reaches the phone")
	next := b.start()
	b.reports(next.Revision, stateFailed, problemNotAllowed)
	until.Equal(t, "what is wrong", problemNotAllowed, func() string { return b.state().Problem })
	b.service.allowing.Wait()
	b.wantsRecorded(startAction+" succeeded", allowAction+" succeeded", startAction+" succeeded", allowAction+" failed")
}

func TestARightThatIsTakenAwayWhileItRunsStaysAway(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	started := b.start()
	b.reports(started.Revision, stateRunning, "")
	wantState(t, b.reports(started.Revision, stateFailed, problemNotAllowed), stateFailed, problemTakenAway)
	b.service.allowing.Wait()
	b.wantsRecorded(startAction + " succeeded")
}

func TestARightThatIsTakenAwayAfterALostReportStaysAway(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	started := b.start()
	paused := b.wants(b.phone.Patch(path, map[string]any{"isPaused": true}))
	if started.FirstRevision != started.Revision || paused.FirstRevision != started.Revision || paused.Revision == started.Revision {
		t.Fatalf("it began with %+v and is %+v", started, paused)
	}
	told := map[string]any{"revision": paused.Revision, "state": stateFailed, "problem": problemNotAllowed, "hasBegun": true}
	wantState(t, b.wants(b.phone.Post(path+"/report", told)), stateFailed, problemTakenAway)
	b.service.allowing.Wait()
	if b.allowed != 0 {
		t.Fatal("the hub allowed again what the owner took away")
	}
	if again := b.start(); again.FirstRevision != again.Revision || again.FirstRevision == started.FirstRevision {
		t.Fatalf("a new start is %+v", again)
	}
}

func TestAPhoneThatStillSaysNoHasFailed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	started := b.start()
	b.reports(started.Revision, stateFailed, problemNotAllowed)
	until.True(t, "the phone is asked again", func() bool { return b.state().Revision > started.Revision })
	wantState(t, b.reports(b.state().Revision, stateFailed, problemNotAllowed), stateFailed, problemNotAllowed)
	b.service.allowing.Wait()
	if b.allowed != 1 {
		t.Errorf("the hub tried it %d times", b.allowed)
	}
}

func TestAComputerNeedsThePhoneToMoveIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Consents.Phones = []string{"hand"}
	body := map[string]any{"points": route, "metersPerSecond": 10}
	coretest.WantStatus(t, b.desk.Put(path, body).Code, http.StatusForbidden)
	coretest.WantStatus(t, b.phone.Put(path, body).Code, http.StatusForbidden)
	wantState(t, b.state(), stateStopped, "")
	hand := coretest.Serve(t, b.service, identity.Caller{Login: "me@example.com", DeviceID: "hand", DeviceName: "hand.example.ts.net"})
	started := b.wants(hand.Put(path, body))
	coretest.WantStatus(t, b.desk.Patch(path, map[string]any{"isPaused": true}).Code, http.StatusForbidden)
	coretest.WantStatus(t, b.desk.Patch(path, map[string]any{"minutes": 1440}).Code, http.StatusForbidden)
	if now := b.state(); now.Revision != started.Revision || b.nudges() != 1 {
		t.Fatalf("without a yes it changed to %+v", now)
	}
	b.fixture.Consents.Lasts = true
	b.wants(b.desk.Patch(path, map[string]any{"isPaused": true}))
	coretest.WantStatus(t, b.desk.Patch(path, map[string]any{"minutes": 1440}).Code, http.StatusForbidden)
	coretest.WantStatus(t, b.desk.Patch(path, map[string]any{"minutes": 1440, "metersPerSecond": 300}).Code, http.StatusUnprocessableEntity)
	wantState(t, b.wants(b.desk.Delete(path)), stateStopped, "")
	b.wantsRecorded(startAction+" refused", startAction+" refused", startAction+" succeeded", stopAction+" succeeded")
}

func TestAMockLocationOfAnAgentEndsWithItsSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.begins(false)
	if state := b.settle(); state.State != stateAsked || state.StartedBy.Kind != "agent" || state.StartedBy.SessionID != agent.String() {
		t.Fatalf("an agent starts %+v", state)
	}
	b.isActive = false
	wantState(t, b.settle(), stateStopped, "")
	if err := b.service.StopForAgent(t.Context(), agent, phoneID); !errors.Is(err, errNoneNow) {
		t.Errorf("an agent stops what is over: %v", err)
	}
	b.begins(false)
	other := uuid.New()
	if err := b.service.StopForAgent(t.Context(), other, phoneID); !errors.Is(err, errNotYours) {
		t.Errorf("another agent stops it: %v", err)
	}
	if err := b.service.ChangeForAgent(t.Context(), other, phoneID, core.MockLocationChange{IsPaused: new(true)}); !errors.Is(err, errNotYours) {
		t.Errorf("another agent changes it: %v", err)
	}
	b.service.EndOfSession(t.Context(), other, phoneID)
	wantState(t, b.state(), stateAsked, "")
	b.service.EndOfSession(t.Context(), agent, phoneID)
	wantState(t, b.state(), stateStopped, "")
	b.wantsRecorded(stopAction+" succeeded", stopAction+" succeeded")
}

func TestAMockLocationWithoutAQuestionEndsWithTheHold(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.isHeld = true
	b.begins(true)
	wantState(t, b.settle(), stateAsked, "")
	b.isHeld = false
	wantState(t, b.settle(), stateStopped, "")
	b.begins(false)
	wantState(t, b.settle(), stateAsked, "")
	b.wantsRecorded(stopAction + " succeeded")
}

func TestAnAgentReplacesOnlyWhatTheOwnerSaw(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	running := b.start()
	b.reports(running.Revision, stateRunning, "")
	replaces, err := b.service.CanStart(t.Context(), agent, phoneID)
	if err != nil || replaces != (core.ReplacedMockLocation{Revision: running.Revision, Starter: "laptop"}) {
		t.Fatalf("it would replace %+v, %v", replaces, err)
	}
	wanted := core.MockLocationWish{SessionID: agent, Points: route, MetersPerSecond: 10, Repeat: repeatOnce, Lasts: time.Hour, WhileHeld: true}
	if _, err := b.service.StartForAgent(t.Context(), phoneID, wanted); !errors.Is(err, errReplaced) || b.state().Revision != running.Revision {
		t.Fatalf("an agent replaces it without a word: %v", err)
	}
	wanted.Replaces = replaces.Revision
	b.start()
	if _, err := b.service.StartForAgent(t.Context(), phoneID, wanted); !errors.Is(err, errReplaced) {
		t.Fatalf("a yes for one counts for the next of the same starter: %v", err)
	}
	b.wants(b.desk.Delete(path))
	b.begins(false)
	if replaces, err := b.service.CanStart(t.Context(), agent, phoneID); err != nil || replaces.Revision != 0 {
		t.Errorf("its own counts as %+v, %v", replaces, err)
	}
}

func TestAnAgentLearnsWhetherThePhoneMoves(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.service.dependencies.Now = time.Now
	type told struct {
		started core.StartedMockLocation
		err     error
	}
	ended := make(chan told, 1)
	go func() {
		started, err := b.service.StartForAgent(t.Context(), phoneID, core.MockLocationWish{SessionID: agent, Points: route, MetersPerSecond: 10, Repeat: repeatOnce, Lasts: 15 * time.Minute})
		ended <- told{started, err}
	}()
	until.True(t, "the phone is asked", func() bool { return b.state().State == stateAsked })
	b.reports(b.state().Revision, stateFailed, "location-off")
	if got := until.Received(t, ended); got.err != nil || got.started.Problem != "location-off" {
		t.Errorf("the agent learns %+v", got)
	}
}
