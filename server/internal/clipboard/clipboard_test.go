package clipboard

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

var (
	laptop   = identity.Caller{Login: "me@example.com", DeviceID: "laptop1", DeviceName: "laptop.example.ts.net"}
	desk     = identity.Caller{Login: "me@example.com", DeviceID: "desk1", DeviceName: "desk.example.ts.net"}
	stranger = identity.Caller{Login: "you@example.com", DeviceID: "other1", DeviceName: "other.example.ts.net"}
	server   = identity.Caller{DeviceID: "server1", DeviceName: "server.example.ts.net", Tags: []string{"tag:server"}}
)

type rig struct {
	t       *testing.T
	fixture *coretest.Fixture
	service *Service
	logs    bytes.Buffer
	now     time.Time
}

func newRig(t *testing.T) *rig {
	t.Helper()
	made := &rig{t: t, fixture: coretest.New(nil), now: time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC)}
	made.fixture.Settings.Values.ClipboardShared = true
	made.fixture.Dependencies.Now = func() time.Time { return made.now }
	made.fixture.Dependencies.Logger = slog.New(slog.NewTextHandler(&made.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	made.service = New(made.fixture.Dependencies)
	return made
}

func (r *rig) as(caller identity.Caller) humatest.TestAPI {
	return coretest.Serve(r.t, r.service, caller)
}

func (r *rig) copies(caller identity.Caller, text string, more ...any) Clip {
	r.t.Helper()
	response := r.as(caller).Post("/clips", append([]any{map[string]any{"text": text}}, more...)...)
	coretest.WantStatus(r.t, response.Code, http.StatusCreated)
	return coretest.Decode[Clip](r.t, response.Body.Bytes())
}

func (r *rig) sees(caller identity.Caller, query string) core.Page[Clip] {
	r.t.Helper()
	response := r.as(caller).Get("/clips" + query)
	coretest.WantStatus(r.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[Clip]](r.t, response.Body.Bytes())
}

func (r *rig) told() int {
	count := 0
	for _, published := range r.fixture.Events.Published() {
		if published == events.ClipboardUpdated {
			count++
		}
	}
	return count
}

func (r *rig) wantTexts(caller identity.Caller, query string, want ...string) {
	r.t.Helper()
	got := []string{}
	for _, one := range r.sees(caller, query).Items {
		got = append(got, one.Text)
	}
	if !slices.Equal(got, want) {
		r.t.Fatalf("%s sees %q, want %q", caller.DeviceID, got, want)
	}
}

func problemOf(t *testing.T, body []byte) huma.ErrorModel {
	t.Helper()
	return coretest.Decode[huma.ErrorModel](t, body)
}

func TestWhatIsCopiedOnOneDeviceIsOnTheOthers(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	coretest.WantStatus(t, r.as(desk).Get("/clips/latest").Code, http.StatusNotFound)
	r.copies(laptop, "first")
	r.copies(laptop, "Second line\nand a third")
	response := r.as(desk).Get("/clips/latest")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	got := coretest.Decode[Clip](t, response.Body.Bytes())
	if got.Text != "Second line\nand a third" || got.DeviceID != laptop.DeviceID || got.DeviceName != "laptop" || got.Sensitive || !got.ExpiresAt.Equal(r.now.Add(keptFor)) {
		t.Fatalf("the other device sees %+v", got)
	}
	if kept := response.Header().Get("Cache-Control"); kept != "no-store" {
		t.Errorf("a browser may keep it: %q", kept)
	}
	r.wantTexts(desk, "", "Second line\nand a third", "first")
	r.wantTexts(desk, "?search=THIRD", "Second line\nand a third")
	if r.told() != 2 {
		t.Errorf("told %d times", r.told())
	}
}

func TestOnlyThePhonesOfTheOwnerThatWantItAreTold(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	device := func(id, login string, takes bool) core.Device {
		return core.Device{ID: id, Name: id, OwnerLogin: login, ReceivesCopies: takes}
	}
	r.fixture.Devices.Items = []core.Device{
		device("pocket1", laptop.Login, true),
		device("old1", laptop.Login, false),
		device("theirs1", stranger.Login, true),
		device("nobody1", "", true),
		device(desk.DeviceID, desk.Login, true),
	}
	told := func(want ...string) {
		t.Helper()
		if got := r.fixture.Push.Nudged(core.NudgeClipboard); !slices.Equal(got, want) {
			t.Fatalf("told %q, want %q", got, want)
		}
	}
	r.copies(desk, "Milk")
	told("pocket1")
	r.copies(laptop, "Milk")
	told("pocket1")
	r.copies(laptop, "Bread")
	told("pocket1", "pocket1", desk.DeviceID)
	response := r.as(laptop).Post("/clips", map[string]any{"text": "482913", "sensitive": true})
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	told("pocket1", "pocket1", desk.DeviceID)
}

func TestNothingIsTakenWhileItIsOff(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.copies(laptop, "kept before")
	r.fixture.Settings.Values.ClipboardShared = false
	for _, response := range []int{
		r.as(laptop).Post("/clips", map[string]any{"text": "hello"}).Code,
		r.as(laptop).Post("/clips", map[string]any{"text": "hello", "sensitive": true}).Code,
		r.as(desk).Get("/clips/latest").Code,
	} {
		coretest.WantStatus(t, response, http.StatusConflict)
	}
	r.wantTexts(desk, "")
	r.fixture.Settings.Values.ClipboardShared = true
	r.wantTexts(desk, "")
}

func TestTurningItOffEmptiesItWithoutAnybodyAsking(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.copies(laptop, "kept before")
	r.fixture.Settings.Values.ClipboardShared = false
	r.service.clean(t.Context())
	if len(r.service.shelf.clips) != 0 {
		t.Fatal("the hub still holds it")
	}
}

type turnedOffWhileAsked struct {
	service *Service
}

func (s *turnedOffWhileAsked) Current(context.Context) (core.SettingsValues, error) {
	s.service.ForgetUnpinned()
	return core.SettingsValues{ClipboardShared: true}, nil
}

func TestATextThatArrivesWhileItIsTurnedOffIsNotKept(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.service.settings = &turnedOffWhileAsked{service: r.service}
	response := r.as(laptop).Post("/clips", map[string]any{"text": "hello"})
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	if len(r.service.shelf.clips) != 0 {
		t.Fatal("the hub holds it")
	}
}

func TestSecretsStayUntilSomebodySendsThem(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for text, kind := range map[string]string{"482913": "code", "Summer2026!": "password", "tskey-auth-example-Example0": "key"} {
		response := r.as(laptop).Post("/clips", map[string]any{"text": text})
		coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
		problem := problemOf(t, response.Body.Bytes())
		if problem.Type != core.ProblemType(heldProblem) || len(problem.Errors) != 1 || problem.Errors[0].Message != kind {
			t.Errorf("%q was refused with %+v", text, problem)
		}
		if strings.Contains(response.Body.String(), text) {
			t.Errorf("the refusal repeats %q", text)
		}
	}
	r.wantTexts(desk, "")
	if r.told() != 0 {
		t.Fatal("others were told about a held text")
	}
	coretest.WantStatus(t, r.as(laptop).Post("/clips", map[string]any{"text": "482913", "sensitive": true}).Code, http.StatusCreated)
	sent := r.sees(desk, "").Items
	if len(sent) != 1 || !sent[0].Sensitive || !sent[0].ExpiresAt.Equal(r.now.Add(sensitiveKeptFor)) {
		t.Fatalf("the other device sees %+v", sent)
	}
	r.wantTexts(desk, "?search=4829")
	r.now = r.now.Add(sensitiveKeptFor)
	r.wantTexts(desk, "")
}

func TestATextGoesAwayAfterADay(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.copies(laptop, "old")
	r.now = r.now.Add(time.Hour)
	r.copies(laptop, "new")
	r.now = r.now.Add(keptFor - time.Hour)
	told := r.told()
	r.service.clean(t.Context())
	if r.told() != told+1 {
		t.Error("nobody heard that a text is gone")
	}
	r.wantTexts(desk, "", "new")
	r.now = r.now.Add(time.Hour)
	r.service.clean(t.Context())
	if len(r.service.shelf.clips) != 0 {
		t.Error("the hub still holds it")
	}
}

func TestTheOldestGiveWay(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	large := strings.Repeat("word ", longestText/5)
	for number := range 60 {
		if _, _, err := r.service.shelf.put(laptop.Login, clip{id: core.IDAt(r.now.Add(time.Duration(number) * time.Second)), text: fmt.Sprint(number) + large, copiedAt: r.now, expiresAt: r.now.Add(keptFor)}, echo, emptied{}); err != nil {
			t.Fatal(err)
		}
	}
	size := 0
	kept := r.service.shelf.clips[laptop.Login]
	for _, one := range kept {
		size += len(one.text)
	}
	if size > mostBytes || size < mostBytes-longestText-2 || !strings.HasPrefix(kept[len(kept)-1].text, "59word") {
		t.Fatalf("%d texts with %d bytes are kept", len(kept), size)
	}
	for number := range mostClips + 5 {
		r.copies(laptop, fmt.Sprint("text ", number, " of many"))
	}
	if kept := r.service.shelf.clips[laptop.Login]; len(kept) != mostClips || kept[0].text != "text 5 of many" {
		t.Fatalf("%d are kept, the first is %.20q", len(kept), kept[0].text)
	}
	coretest.WantStatus(t, r.as(laptop).Post("/clips", map[string]any{"text": strings.Repeat("ө", longestText/2+1)}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, r.as(laptop).Post("/clips", map[string]any{"text": " \n"}).Code, http.StatusUnprocessableEntity)
}

func TestAListHasPages(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for number := range 5 {
		r.copies(laptop, fmt.Sprint("text ", number))
	}
	seen := []string{}
	for query := "?limit=2"; ; {
		page := r.sees(desk, query)
		for _, one := range page.Items {
			seen = append(seen, one.Text)
		}
		if page.NextCursor == "" {
			break
		}
		query = "?limit=2&cursor=" + url.QueryEscape(page.NextCursor)
	}
	if want := []string{"text 4", "text 3", "text 2", "text 1", "text 0"}; !slices.Equal(seen, want) {
		t.Fatalf("the pages hold %q", seen)
	}
}

func TestTheSameTextDoesNotGoAroundForever(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	first := r.copies(laptop, "around")
	r.now = r.now.Add(time.Second)
	if echoed := r.copies(desk, "around"); echoed.ID != first.ID || echoed.DeviceID != laptop.DeviceID {
		t.Fatalf("an echo became %+v", echoed)
	}
	if r.told() != 1 {
		t.Fatalf("told %d times", r.told())
	}
	r.copies(laptop, "between")
	r.now = r.now.Add(time.Second)
	r.copies(desk, "around")
	r.wantTexts(laptop, "", "around", "between")
	r.now = r.now.Add(echo)
	if again := r.copies(laptop, "around"); again.DeviceID != laptop.DeviceID || r.told() != 4 {
		t.Fatalf("the same text later became %+v, told %d times", again, r.told())
	}
}

func TestATextThatArrivedLateDoesNotComeBack(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	first := r.copies(laptop, "late")
	r.now = r.now.Add(10 * time.Minute)
	coretest.WantStatus(t, r.as(desk).Get("/clips/latest").Code, http.StatusOK)
	r.now = r.now.Add(echo - time.Second)
	if echoed := r.copies(laptop, "late"); echoed.ID != first.ID || r.told() != 1 {
		t.Fatalf("a text that came back late became %+v, told %d times", echoed, r.told())
	}
}

func TestTheNewestTextCopiedAgainArrives(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	last := r.copies(laptop, "again")
	for times, minutes := range []time.Duration{2, 5, 9} {
		coretest.WantStatus(t, r.as(desk).Get("/clips/latest").Code, http.StatusOK)
		r.now = r.now.Add(minutes * time.Minute)
		again := r.copies(laptop, "again")
		if again.ID == last.ID || r.told() != times+2 {
			t.Fatalf("copied again after %d minutes it became %+v, told %d times", minutes, again, r.told())
		}
		last = again
	}
}

func TestATextThatIsSentAsSensitiveLaterIsNoEcho(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	first := r.copies(laptop, "correct horse battery staple")
	r.now = r.now.Add(time.Second)
	response := r.as(desk).Post("/clips", map[string]any{"text": "correct horse battery staple", "sensitive": true})
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	if hidden := coretest.Decode[Clip](t, response.Body.Bytes()); hidden.ID == first.ID || !hidden.Sensitive {
		t.Fatalf("the sensitive text became %+v", hidden)
	}
	r.wantTexts(laptop, "", "correct horse battery staple")
}

func TestARepeatedRequestSharesNothingTwice(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	const key = "Idempotency-Key: example-1"
	first := r.copies(laptop, "first", key)
	r.copies(desk, "second")
	if again := r.copies(laptop, "first", key); again.ID != first.ID {
		t.Fatal("a repeated request made another clip")
	}
	r.wantTexts(desk, "", "second", "first")
	r.copies(desk, "from another device", key)
	r.wantTexts(laptop, "", "from another device", "second", "first")
}

func TestNobodyElseSeesIt(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	mine := r.copies(laptop, "mine")
	r.wantTexts(stranger, "")
	coretest.WantStatus(t, r.as(stranger).Get("/clips/latest").Code, http.StatusNotFound)
	coretest.WantStatus(t, r.as(stranger).Delete("/clips/"+mine.ID).Code, http.StatusNotFound)
	coretest.WantStatus(t, r.as(stranger).Delete("/clips").Code, http.StatusNoContent)
	tagged := r.as(server)
	for _, code := range []int{
		tagged.Get("/clips").Code, tagged.Get("/clips/latest").Code, tagged.Post("/clips", map[string]any{"text": "hello"}).Code,
		tagged.Delete("/clips/" + mine.ID).Code, tagged.Delete("/clips").Code,
	} {
		coretest.WantStatus(t, code, http.StatusForbidden)
	}
	r.wantTexts(desk, "", "mine")
}

func TestForgettingOneAndAll(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	first := r.copies(laptop, "first")
	r.copies(laptop, "second")
	coretest.WantStatus(t, r.as(desk).Delete("/clips/"+first.ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, r.as(desk).Delete("/clips/"+first.ID).Code, http.StatusNotFound)
	r.wantTexts(laptop, "", "second")
	coretest.WantStatus(t, r.as(desk).Delete("/clips").Code, http.StatusNoContent)
	r.wantTexts(laptop, "")
	if r.told() != 4 {
		t.Errorf("told %d times", r.told())
	}
}

func TestNoTextLeavesTheListOnItsOwn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.copies(laptop, "a quiet sentence")
	r.as(laptop).Post("/clips", map[string]any{"text": "Summer2026!"})
	r.as(laptop).Post("/clips", map[string]any{"text": "Summer2026!", "sensitive": true})
	r.sees(desk, "?search=quiet")
	r.service.clean(t.Context())
	stopped, stop := context.WithCancel(t.Context())
	stop()
	r.service.clean(stopped)
	r.as(desk).Delete("/clips")
	if r.logs.Len() != 0 {
		t.Errorf("the log says %s", r.logs.String())
	}
	if entries := r.fixture.Audit.Entries(); len(entries) != 0 {
		t.Errorf("the audit log says %+v", entries)
	}
	if sent := r.fixture.Push.Sent(); len(sent) != 0 {
		t.Errorf("phones got %+v", sent)
	}
}
