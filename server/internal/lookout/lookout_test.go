package lookout

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	hub    = "nHUB1CNTRL"
	beside = "nBESIDE2CNTRL"
	far    = "nFAR3CNTRL"
	laptop = "nLAPTOP4CNTRL"
	access = "access-secret"
)

type order struct {
	to       string
	isAccess bool
}

type lender struct {
	mutex  sync.Mutex
	times  int
	err    error
	during func()
}

func (l *lender) LendAccess(context.Context) (nodelink.Lookout, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.times++
	if l.during != nil {
		l.during()
	}
	if l.err != nil {
		return nodelink.Lookout{}, l.err
	}
	return nodelink.Lookout{Project: "example", Access: access, LastsSeconds: 3600, Phones: []nodelink.LookoutPhone{{DeviceID: "nPHONE", Address: "address-secret"}}}, nil
}

type steady []string

func (s steady) IsAlwaysOn(_ context.Context, deviceID string) (bool, error) {
	return slices.Contains(s, deviceID), nil
}

type givers struct{ refusal string }

func (g *givers) WhyNotGiver(context.Context, identity.Caller) (string, error) { return g.refusal, nil }

type bench struct {
	*Service
	fixture *coretest.Fixture
	api     humatest.TestAPI
	lender  *lender
	givers  *givers
	now     time.Time
	tooOld  map[string]bool
	mutex   sync.Mutex
	orders  []order
	left    []string
	logs    bytes.Buffer
}

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{fixture: coretest.New(databasetest.New(t)), lender: &lender{}, givers: &givers{}, now: time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC), tooOld: map[string]bool{}}
	b.fixture.Dependencies.Now = func() time.Time { return b.now }
	b.fixture.Dependencies.Logger = slog.New(slog.NewJSONHandler(&b.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	b.fixture.Places.Hub = hub
	b.fixture.Places.Near = map[string][]string{hub: {beside}}
	for deviceID, name := range map[string]string{hub: "server", beside: "desk", far: "mini", laptop: "laptop"} {
		b.fixture.Devices.Items = append(b.fixture.Devices.Items, core.Device{ID: deviceID, Name: name, Hostname: name, OwnerLogin: "me@example.com"})
	}
	b.fixture.Nodes.Linked = []string{hub, beside, far, laptop}
	b.fixture.Nodes.Handlers[nodelink.MethodLookout] = func(nodeID string, parameters any) (any, error) {
		b.mutex.Lock()
		defer b.mutex.Unlock()
		if !slices.Contains(b.fixture.Nodes.Linked, nodeID) {
			return nil, nodelink.ErrDisconnected
		}
		if b.tooOld[nodeID] {
			return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "not known")
		}
		b.orders = append(b.orders, order{to: nodeID, isAccess: parameters.(nodelink.Lookout).Access != ""})
		return struct{}{}, nil
	}
	b.fixture.Nodes.Handlers[nodelink.MethodHubLeaves] = func(nodeID string, _ any) (any, error) {
		b.left = append(b.left, nodeID)
		return struct{}{}, nil
	}
	b.Service = New(b.fixture.Dependencies, b.lender, steady{hub, beside, far})
	b.UseGivers(b.givers)
	b.api = coretest.Serve(t, b.Service, coretest.Caller)
	t.Cleanup(func() {
		if text := b.logs.String(); strings.Contains(text, access) || strings.Contains(text, "address-secret") {
			t.Errorf("a secret is in the log: %s", text)
		}
	})
	return b
}

func (b *bench) choose(t *testing.T, enabled bool, chosenID string, want int) {
	t.Helper()
	body := map[string]any{"enabled": enabled}
	if chosenID != "" {
		body["chosenId"] = chosenID
	}
	coretest.WantStatus(t, b.api.Put("/lookout", body).Code, want)
}

func (b *bench) looks(t *testing.T) {
	t.Helper()
	if err := b.look(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func (b *bench) wantOrders(t *testing.T, want ...order) {
	t.Helper()
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if !slices.Equal(b.orders, want) {
		t.Fatalf("the computers got %+v, want %+v", b.orders, want)
	}
	b.orders = nil
}

func (b *bench) read(t *testing.T) Lookout {
	t.Helper()
	answer := b.api.Get("/lookout")
	coretest.WantStatus(t, answer.Code, http.StatusOK)
	return coretest.Decode[Lookout](t, answer.Body.Bytes())
}

func TestNobodyGetsAccessUntilTheOwnerTurnsItOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.NodeChanged(t.Context(), far, nil)
	b.looks(t)
	b.wantOrders(t, order{far, false})
	if shown := b.read(t); shown.Enabled || shown.Watcher != nil || b.lender.times != 0 {
		t.Errorf("shows %+v after %d accesses", shown, b.lender.times)
	}
}

func TestTheHubFindsOneComputerThatIsAlwaysOnAndNotBesideIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.choose(t, true, "", http.StatusNoContent)
	b.looks(t)
	b.wantOrders(t, order{far, true})
	shown := b.read(t)
	if shown.Watcher == nil || shown.Watcher.Name != "mini" || !shown.IsWatched || shown.ChosenID != "" || shown.Problem != "" {
		t.Errorf("shows %+v", shown)
	}
	names := []string{}
	for _, one := range shown.Computers {
		names = append(names, one.Name)
	}
	if !slices.Equal(names, []string{"desk", "laptop", "mini"}) {
		t.Errorf("offers %v", names)
	}
	told := len(b.fixture.Events.Published())
	b.now = b.now.Add(lendEvery - time.Second)
	b.looks(t)
	b.wantOrders(t)
	if told != 2 || len(b.fixture.Events.Published()) != told {
		t.Errorf("the apps heard %d times of it, then %d times", told, len(b.fixture.Events.Published()))
	}
	b.now = b.now.Add(time.Second)
	b.looks(t)
	b.wantOrders(t, order{far, true})
	b.NodeChanged(t.Context(), far, nil)
	b.NodeChanged(t.Context(), laptop, nil)
	b.looks(t)
	b.wantOrders(t, order{laptop, false}, order{far, true})
}

func TestTurningItOffOrChoosingAnotherTakesTheAccessBackAtOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.choose(t, true, "", http.StatusNoContent)
	b.looks(t)
	b.wantOrders(t, order{far, true})
	b.choose(t, true, laptop, http.StatusNoContent)
	b.wantOrders(t, order{far, false})
	b.looks(t)
	b.wantOrders(t, order{laptop, true})
	b.choose(t, false, "", http.StatusNoContent)
	b.wantOrders(t, order{laptop, false})
	b.now = b.now.Add(24 * time.Hour)
	b.looks(t)
	b.wantOrders(t)
}

func TestAChoiceWhileTheAccessIsOnItsWayStopsIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.choose(t, true, "", http.StatusNoContent)
	b.lender.during = func() {
		b.lender.during = nil
		b.choose(t, false, "", http.StatusNoContent)
	}
	b.looks(t)
	b.looks(t)
	for _, given := range b.orders {
		if given.isAccess {
			t.Errorf("%s got access after it was turned off", given.to)
		}
	}
}

func TestAFailedHandOverIsStillTakenBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.choose(t, true, "", http.StatusNoContent)
	b.looks(t)
	b.wantOrders(t, order{far, true})
	b.now = b.now.Add(lendEvery)
	b.lender.err = errors.New("google is away")
	b.looks(t)
	if shown := b.read(t); shown.IsWatched || !strings.Contains(shown.Problem, "Google") {
		t.Errorf("shows %+v", shown)
	}
	b.choose(t, false, "", http.StatusNoContent)
	b.wantOrders(t, order{far, false})
}

func TestOnlyADeviceThatMayTrustComputersTurnsItOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.choose(t, true, "", http.StatusNoContent)
	b.givers.refusal = "only a phone or tablet can allow this"
	b.choose(t, true, laptop, http.StatusForbidden)
	b.choose(t, false, "", http.StatusNoContent)
	b.choose(t, true, "", http.StatusForbidden)
	if shown := b.read(t); shown.Enabled || shown.Refusal == "" {
		t.Errorf("shows %+v", shown)
	}
	b.givers.refusal = ""
	b.choose(t, true, hub, http.StatusConflict)
	b.choose(t, true, "nNOBODY", http.StatusNotFound)
	var said []string
	for _, entry := range b.fixture.Audit.Entries() {
		said = append(said, entry.Action+" "+entry.Target+" "+string(entry.Outcome))
	}
	want := []string{"lookout.switch automatic succeeded", "lookout.switch " + laptop + " refused", "lookout.switch off succeeded", "lookout.switch automatic refused"}
	if !slices.Equal(said, want) {
		t.Errorf("recorded %q, want %q", said, want)
	}
}

func TestAComputerThatIsTooOldOrGoneGivesItsPlaceAway(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.tooOld[far] = true
	b.choose(t, true, "", http.StatusNoContent)
	b.looks(t)
	b.looks(t)
	b.wantOrders(t, order{beside, true})
	b.fixture.Nodes.Linked = []string{hub, far, laptop}
	b.tooOld[far] = false
	b.NodeChanged(t.Context(), far, nil)
	b.looks(t)
	b.wantOrders(t, order{far, false})
	if shown := b.read(t); shown.Watcher.DeviceID != beside || shown.IsWatched || shown.Problem != isNotConnected {
		t.Errorf("shows %+v", shown)
	}
	b.now = b.now.Add(waitsFor)
	b.looks(t)
	b.wantOrders(t, order{far, true})
}

func TestAChosenComputerIsNeverReplaced(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.choose(t, true, laptop, http.StatusNoContent)
	b.fixture.Nodes.Linked = []string{hub, far}
	b.looks(t)
	b.now = b.now.Add(24 * time.Hour)
	b.looks(t)
	b.wantOrders(t)
	if shown := b.read(t); shown.Problem != isNotConnected || len(shown.Computers) != 2 {
		t.Errorf("shows %+v", shown)
	}
}

func TestTheOwnerHearsWhyNobodyWatches(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Nodes.Linked = []string{hub, laptop}
	b.choose(t, true, "", http.StatusNoContent)
	b.looks(t)
	if shown := b.read(t); shown.Watcher != nil || shown.Problem != nobodyIsAlwaysOn {
		t.Errorf("shows %+v", shown)
	}
	look := b.Checks()[0].Look
	found := func() core.Finding {
		findings, err := look(t.Context())
		if err != nil || len(findings) != 1 {
			t.Fatalf("Look() = %+v, %v", findings, err)
		}
		return findings[0]
	}
	level := func() int32 { return found().Level }
	if level() != 0 {
		t.Error("it is a problem at once")
	}
	b.now = b.now.Add(unwatchedAfter)
	if level() != 1 {
		t.Error("it is no problem after an hour")
	}
	if why := found().Detail; why.String() != nobodyIsAlwaysOn || !strings.HasPrefix(why.In(wording.Mongolian), "Таны өөр ямар ч компьютер") {
		t.Errorf("the reason is %q, and %q in Mongolian", why, why.In(wording.Mongolian))
	}
	b.fixture.Nodes.Linked = append(b.fixture.Nodes.Linked, far)
	b.looks(t)
	if level() != 0 {
		t.Error("it is still a problem")
	}
}

func TestTheComputerHearsThatTheHubStops(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.choose(t, true, "", http.StatusNoContent)
	b.looks(t)
	stopped, stop := context.WithCancel(t.Context())
	stop()
	if err := b.Run(stopped); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(b.left, []string{far}) {
		t.Errorf("told %v that the hub stops", b.left)
	}
}

func TestOnlyTheComputerThatWatchesReportsThatTheHubWasAway(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.choose(t, true, "", http.StatusNoContent)
	b.looks(t)
	report := func(nodeID string, seconds int64, phones ...string) error {
		body, err := json.Marshal(nodelink.LookoutTold{AwaySeconds: seconds, DeviceIDs: phones})
		if err != nil {
			t.Fatal(err)
		}
		_, err = b.LinkHandlers(nodeID)[nodelink.MethodLookoutTold](t.Context(), body, nil)
		return err
	}
	if err := report(laptop, 60, "nPHONE"); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Errorf("a stranger gets %v", err)
	}
	if err := report(far, -1, "nPHONE"); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("a time before now gets %v", err)
	}
	if err := report(far, 40*60, "nPHONE", "nTABLET"); err != nil {
		t.Fatal(err)
	}
	sent := b.fixture.Push.Sent()
	if len(sent) != 2 || sent[0].OnlyDeviceID != "nPHONE" || sent[1].OnlyDeviceID != "nTABLET" || sent[0].Title.String() != "The hub is back" || sent[0].Body.String() != "It did not answer for 40 minutes." {
		t.Errorf("sent %+v", sent)
	}
}

func TestSpansInWords(t *testing.T) {
	t.Parallel()
	for span, want := range map[time.Duration]string{0: "a minute", 5*time.Minute + 10*time.Second: "5 minutes", 119 * time.Minute: "119 minutes", 9*time.Hour + 20*time.Minute: "9 hours"} {
		if got := inWords(span).String(); got != want {
			t.Errorf("inWords(%v) = %q, want %q", span, got, want)
		}
	}
}
