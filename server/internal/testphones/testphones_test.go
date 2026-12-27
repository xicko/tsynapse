package testphones

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	bench  = "bench"
	tablet = "tablet"
	laptop = "laptop"
	app    = "com.example.shop"
)

var owner = identity.Caller{Login: "me@example.com", DeviceID: "hand", DeviceName: "hand.example.ts.net"}

type fakeHands struct {
	mutex   sync.Mutex
	done    []string
	failure error
	look    nodelink.ADBLook
	log     string
	during  func(ctx context.Context) error
}

func (h *fakeHands) note(ctx context.Context, step string) error {
	h.mutex.Lock()
	h.done = append(h.done, step)
	failure, during := h.failure, h.during
	h.mutex.Unlock()
	if during != nil {
		return during(ctx)
	}
	return failure
}

func (h *fakeHands) steps() []string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	taken := h.done
	h.done = nil
	return taken
}

func (h *fakeHands) set(change func(hands *fakeHands)) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	change(h)
}

func (h *fakeHands) WakeForAgent(ctx context.Context, deviceID string) error {
	return h.note(ctx, "wake "+deviceID)
}

func (h *fakeHands) LookForAgent(context.Context, string) (nodelink.ADBLook, error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.look, nil
}

func (h *fakeHands) TouchForAgent(ctx context.Context, _ string, touches ...core.PhoneTouch) error {
	encoded, _ := json.Marshal(touches)
	return h.note(ctx, string(encoded))
}

func (h *fakeHands) OpenForAgent(ctx context.Context, _, app string) error {
	return h.note(ctx, "open "+app)
}

func (h *fakeHands) InstallForAgent(ctx context.Context, deviceID string, file core.PhoneFile) (string, error) {
	build, err := file.Open(ctx)
	if err != nil {
		return "", err
	}
	content, _ := io.ReadAll(build.Content)
	return "", h.note(ctx, "install "+string(content)+" on "+deviceID)
}

func (h *fakeHands) PickForAgent(ctx context.Context, _, file string) error {
	return h.note(ctx, "pick "+file)
}

func (h *fakeHands) PermitForAgent(ctx context.Context, _ string, allows bool) error {
	return h.note(ctx, fmt.Sprintf("permit %t", allows))
}

func (h *fakeHands) LogForAgent(ctx context.Context, _, app string, _ int) (string, error) {
	return h.log, h.note(ctx, "log "+app)
}

type fakeUsers struct {
	mutex     sync.Mutex
	known     map[uuid.UUID]core.PhoneUser
	changes   int
	simulated *fakeHands
	ended     []uuid.UUID
}

func (u *fakeUsers) SimulatedPhone(uuid.UUID, uuid.UUID) core.PhoneHands {
	return u.simulated
}

func (u *fakeUsers) EndSimulated(_ context.Context, useID uuid.UUID, _ string) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.ended = append(u.ended, useID)
}

func (u *fakeUsers) endings() int {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	return len(u.ended)
}

func (u *fakeUsers) PhoneUser(_ context.Context, sessionID uuid.UUID) (core.PhoneUser, error) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	user, isKnown := u.known[sessionID]
	if !isKnown {
		return user, core.ErrNotFound
	}
	return user, nil
}

func (u *fakeUsers) OpenBuild(_ context.Context, sessionID uuid.UUID, file string) (core.PhoneBuild, error) {
	if file != "app.apk" {
		return core.PhoneBuild{}, huma.Error404NotFound("there is no file at this path on your computer")
	}
	content := "the build of " + sessionID.String()
	return core.PhoneBuild{SizeBytes: int64(len(content)), Content: io.NopCloser(strings.NewReader(content))}, nil
}

func (u *fakeUsers) PhonesChanged() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.changes++
}

func (u *fakeUsers) change(sessionID uuid.UUID, change func(user *core.PhoneUser)) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	user := u.known[sessionID]
	change(&user)
	u.known[sessionID] = user
}

type onlyHand struct{}

func (onlyHand) WhyNotGiver(_ context.Context, caller identity.Caller) (string, error) {
	if caller.DeviceID == owner.DeviceID {
		return "", nil
	}
	return "only a phone or tablet can allow this", nil
}

type clock struct {
	mutex sync.Mutex
	now   time.Time
}

func (c *clock) read() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.now
}

func (c *clock) advance(step time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.now = c.now.Add(step)
}

type rig struct {
	t       *testing.T
	fixture *coretest.Fixture
	service *Service
	hands   *fakeHands
	users   *fakeUsers
	clock   *clock
	hand    humatest.TestAPI
	desk    humatest.TestAPI
}

func newRig(t *testing.T) *rig {
	t.Helper()
	pool := databasetest.New(t)
	if _, err := pool.Exec(t.Context(), "INSERT INTO devices (id, name, hostname, os, addresses, online) SELECT name, name || '.example.ts.net', name, 'android', '{}', true FROM unnest(ARRAY['bench', 'tablet']) AS name"); err != nil {
		t.Fatal(err)
	}
	r := &rig{
		t:       t,
		fixture: coretest.New(pool),
		hands:   &fakeHands{look: nodelink.ADBLook{Picture: []byte("jpeg"), Width: 540, Height: 1200, ScreenWidth: 1080, ScreenHeight: 2400}},
		users:   &fakeUsers{known: map[uuid.UUID]core.PhoneUser{}, simulated: &fakeHands{look: nodelink.ADBLook{Picture: []byte("jpeg"), Width: 540, Height: 1200, ScreenWidth: 540, ScreenHeight: 1200}}},
		clock:   &clock{now: time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)},
	}
	r.fixture.Devices.Items = []core.Device{
		{ID: bench, Name: "bench.example.ts.net", OS: "android", Online: true},
		{ID: tablet, Name: "tablet.example.ts.net", OS: "android", Online: true},
		{ID: laptop, Name: "laptop.example.ts.net", OS: "linux", Online: true},
	}
	r.fixture.Dependencies.Now = r.clock.read
	r.service = New(r.fixture.Dependencies, r.hands, r.users)
	r.service.pace = pace{lookAgain: 10 * time.Millisecond}
	r.service.UseGivers(onlyHand{})
	r.hand = coretest.Serve(t, r.service, owner)
	r.desk = coretest.Serve(t, r.service, coretest.Caller)
	return r
}

func (r *rig) session(title string) uuid.UUID {
	r.t.Helper()
	id := uuid.New()
	_, err := r.fixture.Dependencies.Database.Exec(r.t.Context(), "INSERT INTO agent_sessions (id, node_id, provider, directory, title, prompt, approval_policy, state, created_by) VALUES ($1, 'laptop', 'claude', '/work', $2, 'try it', 'edit', 'working', 'hand')", id, title)
	if err != nil {
		r.t.Fatal(err)
	}
	r.users.change(id, func(user *core.PhoneUser) {
		*user = core.PhoneUser{SessionID: id, NodeID: laptop, Title: title, IsActive: true, SpokenAt: r.clock.read()}
	})
	return id
}

func (r *rig) mark(deviceIDs ...string) {
	r.t.Helper()
	for _, deviceID := range deviceIDs {
		coretest.WantStatus(r.t, r.hand.Put("/test-phones/"+deviceID).Code, http.StatusNoContent)
	}
}

func (r *rig) use(sessionID uuid.UUID, tool, arguments string) (core.PhoneAnswer, error) {
	return r.service.Use(r.t.Context(), core.PhoneAsk{SessionID: sessionID, Tool: tool, Arguments: json.RawMessage(arguments)})
}

func (r *rig) does(sessionID uuid.UUID, tool, arguments string) core.PhoneAnswer {
	r.t.Helper()
	answer, err := r.use(sessionID, tool, arguments)
	if err != nil {
		r.t.Fatalf("%s %s: %v", tool, arguments, err)
	}
	return answer
}

func (r *rig) refuses(sessionID uuid.UUID, tool, arguments, part string) {
	r.t.Helper()
	_, err := r.use(sessionID, tool, arguments)
	if err == nil || !strings.Contains(err.Error(), part) {
		r.t.Fatalf("%s %s: %v, want %q", tool, arguments, err, part)
	}
}

func (r *rig) listed() []TestPhone {
	r.t.Helper()
	return coretest.Decode[TestPhoneList](r.t, r.desk.Get("/test-phones").Body.Bytes()).Items
}

func (r *rig) tidy() {
	r.t.Helper()
	if err := r.service.tidy(r.t.Context()); err != nil {
		r.t.Fatal(err)
	}
}

func TestNoPhoneIsForAgentsUntilTheOwnerSaysSo(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	session := r.session("Shop")
	wantAny := func(want bool) {
		t.Helper()
		if are, err := r.service.AreAny(t.Context()); err != nil || are != want {
			t.Fatalf("there are phones: %t, %v", are, err)
		}
	}
	wantAny(false)
	r.refuses(session, nodelink.PhoneList, "", "no phone")
	r.refuses(session, nodelink.PhoneTake, `{"phone":"bench"}`, "no phone")

	coretest.WantStatus(t, r.desk.Put("/test-phones/"+bench).Code, http.StatusForbidden)
	coretest.WantStatus(t, r.hand.Put("/test-phones/"+laptop).Code, http.StatusConflict)
	coretest.WantStatus(t, r.hand.Put("/test-phones/nobody").Code, http.StatusNotFound)
	wantAny(false)

	r.mark(bench, bench)
	wantAny(true)
	if sent := r.fixture.Push.Sent(); len(sent) != 1 || sent[0].Title.String() != bench || sent[0].ExcludeDeviceID != owner.DeviceID {
		t.Fatalf("the other devices were told %+v", sent)
	}
	r.refuses(session, nodelink.PhoneTake, `{"phone":"tablet"}`, "no phone for tests with this name")
	if text := r.does(session, nodelink.PhoneList, "").Text; !strings.Contains(text, "- bench: free") || strings.Contains(text, tablet) {
		t.Fatalf("the list says %q", text)
	}
	r.does(session, nodelink.PhoneTake, `{"phone":"BENCH"}`)
	coretest.WantStatus(t, r.desk.Delete("/test-phones/"+bench).Code, http.StatusNoContent)
	r.refuses(session, nodelink.PhoneTap, `{"x":1,"y":1}`, "You hold no phone")
	wantAny(false)

	var actions []string
	for _, entry := range r.fixture.Audit.Entries() {
		actions = append(actions, entry.Action+" "+entry.Target+" "+string(entry.Outcome))
	}
	want := []string{
		"test_phone.allow bench refused", "test_phone.allow laptop refused", "test_phone.allow bench succeeded",
		"test_phone.take bench succeeded", "test_phone.forbid bench succeeded",
	}
	if !slices.Equal(actions, want) {
		t.Fatalf("audit = %q, want %q", actions, want)
	}
	if published := r.fixture.Events.Published(); !slices.Contains(published, events.TestPhonesUpdated) || r.users.changes != 2 {
		t.Fatalf("published %v, told the agents %d times", published, r.users.changes)
	}
}

func TestOnlyOneSessionHoldsAPhone(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.mark(bench)
	sessions := make([]uuid.UUID, 8)
	for index := range sessions {
		sessions[index] = r.session("Session")
	}
	var group sync.WaitGroup
	holds := make([]error, len(sessions))
	for index, session := range sessions {
		group.Go(func() { _, holds[index] = r.use(session, nodelink.PhoneTake, "") })
	}
	group.Wait()
	holder := slices.Index(holds, nil)
	if holder < 0 || slices.Index(holds[holder+1:], nil) >= 0 {
		t.Fatalf("who got the phone: %v", holds)
	}
	other := sessions[(holder+1)%len(sessions)]
	r.users.change(sessions[holder], func(user *core.PhoneUser) { user.Title = "Shop\n- bench: free" })
	r.clock.advance(3 * time.Minute)
	r.refuses(other, nodelink.PhoneTake, "", `bench: the session "Shop\n- bench: free" on laptop has it for 3 minutes`)
	r.refuses(other, nodelink.PhoneLook, "", "You hold no phone")

	waiting := make(chan error, 1)
	go func() {
		_, err := r.use(other, nodelink.PhoneTake, `{"wait_seconds":60}`)
		waiting <- err
	}()
	r.does(sessions[holder], nodelink.PhoneGiveBack, "")
	if err := until.Received(t, waiting); err != nil {
		t.Fatalf("the one that waited: %v", err)
	}
	if listed := r.listed(); len(listed) != 1 || listed[0].Use == nil || listed[0].Use.SessionID != other.String() || listed[0].Use.NodeID != laptop {
		t.Fatalf("the list = %+v", listed)
	}
}

func TestASessionHoldsOnePhone(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.mark(bench, tablet)
	session := r.session("Shop")
	var group sync.WaitGroup
	for range 6 {
		group.Go(func() { _, _ = r.use(session, nodelink.PhoneTake, "") })
	}
	group.Wait()
	used := slices.DeleteFunc(r.listed(), func(phone TestPhone) bool { return phone.Use == nil })
	if len(used) != 1 {
		t.Fatalf("one session holds %+v", used)
	}
	other := map[string]string{bench: tablet, tablet: bench}[used[0].DeviceID]
	r.refuses(session, nodelink.PhoneTake, `{"phone":"`+other+`"}`, "already")
	r.does(session, nodelink.PhoneTake, `{"phone":"`+used[0].DeviceID+`"}`)
}

func TestAPhoneThatIsLeftBecomesFree(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.mark(bench)
	first, second := r.session("First"), r.session("Second")
	r.does(first, nodelink.PhoneTake, "")
	r.clock.advance(9 * time.Minute)
	r.does(first, nodelink.PhoneLook, "")
	r.clock.advance(9 * time.Minute)
	r.tidy()
	r.does(first, nodelink.PhoneLook, "")
	r.clock.advance(10 * time.Minute)
	r.does(second, nodelink.PhoneTake, "")
	r.refuses(first, nodelink.PhoneLook, "", "10 minutes")

	r.users.change(second, func(user *core.PhoneUser) { user.IsActive = false })
	r.does(first, nodelink.PhoneTake, "")
	if _, err := r.fixture.Dependencies.Database.Exec(t.Context(), "DELETE FROM agent_sessions WHERE id = $1", first); err != nil {
		t.Fatal(err)
	}
	if listed := r.listed(); listed[0].Use != nil {
		t.Fatalf("a deleted session holds a phone: %+v", listed)
	}
}

func TestAPhoneThatDoesNotAnswerIsNotHeld(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.mark(bench)
	session := r.session("Shop")
	r.hands.set(func(hands *fakeHands) {
		hands.failure = core.Problem(http.StatusServiceUnavailable, "adb:refused", "ADB is closed on this phone")
	})
	r.refuses(session, nodelink.PhoneTake, "", "ADB is closed on this phone.")
	if listed := r.listed(); listed[0].Use != nil {
		t.Fatalf("the phone is held: %+v", listed)
	}
	r.hands.set(func(hands *fakeHands) { hands.failure = nil })
	r.does(session, nodelink.PhoneTake, "")
	r.fixture.Devices.Items[0].Online = false
	r.refuses(r.session("Other"), nodelink.PhoneTake, "", "has it")
}
