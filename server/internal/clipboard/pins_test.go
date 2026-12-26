package clipboard

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func newRigWithPins(t *testing.T) *rig {
	t.Helper()
	made := newRig(t)
	made.fixture.Dependencies.Database = databasetest.New(t)
	made.service = New(made.fixture.Dependencies)
	return made
}

func (r *rig) pins(caller identity.Caller, one Clip) PinnedClip {
	r.t.Helper()
	response := r.as(caller).Post("/clips/" + one.ID + "/pin")
	coretest.WantStatus(r.t, response.Code, http.StatusCreated)
	return coretest.Decode[PinnedClip](r.t, response.Body.Bytes())
}

func (r *rig) wantPins(caller identity.Caller, want ...string) {
	r.t.Helper()
	response := r.as(caller).Get("/clips/pins")
	coretest.WantStatus(r.t, response.Code, http.StatusOK)
	got := []string{}
	for _, one := range coretest.Decode[core.Page[PinnedClip]](r.t, response.Body.Bytes()).Items {
		got = append(got, one.Text)
	}
	if !slices.Equal(got, want) {
		r.t.Fatalf("%s sees the pins %q, want %q", caller.DeviceID, got, want)
	}
}

func (r *rig) rows() int {
	r.t.Helper()
	var count int
	if err := r.fixture.Dependencies.Database.QueryRow(r.t.Context(), "SELECT count(*) FROM clip_pins").Scan(&count); err != nil {
		r.t.Fatal(err)
	}
	return count
}

func TestAPinOutlivesTheDayAndARestart(t *testing.T) {
	t.Parallel()
	r := newRigWithPins(t)
	r.copies(laptop, "not pinned")
	address := r.copies(laptop, "1 Example Street")
	if r.rows() != 0 {
		t.Fatal("a text that nobody pinned is in the database")
	}
	pin := r.pins(desk, address)
	if pin.DeviceID != laptop.DeviceID || pin.DeviceName != "laptop" || !pin.PinnedAt.Equal(r.now) {
		t.Fatalf("the pin is %+v", pin)
	}
	coretest.WantStatus(t, r.as(desk).Delete("/clips").Code, http.StatusNoContent)
	r.now = r.now.Add(2 * keptFor)
	r.service = New(r.fixture.Dependencies)
	r.wantTexts(laptop, "")
	r.wantPins(laptop, "1 Example Street")
	r.fixture.Settings.Values.ClipboardShared = false
	r.wantPins(laptop, "1 Example Street")
	told := r.told()
	coretest.WantStatus(t, r.as(laptop).Delete("/clips/pins/"+pin.ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, r.as(laptop).Delete("/clips/pins/"+pin.ID).Code, http.StatusNotFound)
	if r.rows() != 0 || r.told() != told+1 {
		t.Errorf("%d rows are left, told %d times", r.rows(), r.told()-told)
	}
}

func TestASecretIsNeverPinned(t *testing.T) {
	t.Parallel()
	r := newRigWithPins(t)
	for text, kind := range map[string]string{"482913": "code", "quiet words that somebody hides": "password"} {
		response := r.as(laptop).Post("/clips", map[string]any{"text": text, "sensitive": true})
		coretest.WantStatus(t, response.Code, http.StatusCreated)
		one := coretest.Decode[Clip](t, response.Body.Bytes())
		refused := r.as(laptop).Post("/clips/" + one.ID + "/pin")
		coretest.WantStatus(t, refused.Code, http.StatusUnprocessableEntity)
		problem := problemOf(t, refused.Body.Bytes())
		if problem.Type != core.ProblemType(heldProblem) || len(problem.Errors) != 1 || problem.Errors[0].Message != kind || strings.Contains(refused.Body.String(), text) {
			t.Errorf("%q was refused with %+v", text, problem)
		}
	}
	unkept := r.copies(laptop, "a zero \x00 inside")
	coretest.WantStatus(t, r.as(laptop).Post("/clips/"+unkept.ID+"/pin").Code, http.StatusUnprocessableEntity)
	if r.rows() != 0 {
		t.Fatal("a secret is in the database")
	}
}

func TestTheSameTextIsPinnedOnce(t *testing.T) {
	t.Parallel()
	r := newRigWithPins(t)
	one := r.copies(laptop, "twice")
	var group sync.WaitGroup
	ids := make([]string, 8)
	for number := range ids {
		group.Go(func() {
			response := r.as(desk).Post("/clips/" + one.ID + "/pin")
			coretest.WantStatus(t, response.Code, http.StatusCreated)
			ids[number] = coretest.Decode[PinnedClip](t, response.Body.Bytes()).ID
		})
	}
	group.Wait()
	if r.rows() != 1 || len(slices.Compact(slices.Clone(ids))) != 1 {
		t.Fatalf("%d rows, the answers name %q", r.rows(), ids)
	}
}

func TestThereIsRoomForFiftyPins(t *testing.T) {
	t.Parallel()
	r := newRigWithPins(t)
	first := r.pins(laptop, r.copies(laptop, "text 0"))
	for number := range mostPins - 1 {
		r.pins(laptop, r.copies(laptop, fmt.Sprint("text ", number+1)))
	}
	another := r.copies(laptop, "one too many")
	full := r.as(laptop).Post("/clips/" + another.ID + "/pin")
	coretest.WantStatus(t, full.Code, http.StatusConflict)
	if problem := problemOf(t, full.Body.Bytes()); problem.Type != core.ProblemType(fullProblem) {
		t.Errorf("refused with %+v", problem)
	}
	r.pins(laptop, r.copies(laptop, "text 7"))
	r.pins(stranger, r.copies(stranger, "one too many"))
	coretest.WantStatus(t, r.as(laptop).Delete("/clips/pins/"+first.ID).Code, http.StatusNoContent)
	r.pins(laptop, another)
}

func TestPinsBelongToOnePerson(t *testing.T) {
	t.Parallel()
	r := newRigWithPins(t)
	one := r.copies(laptop, "mine")
	pin := r.pins(laptop, one)
	coretest.WantStatus(t, r.as(stranger).Post("/clips/"+one.ID+"/pin").Code, http.StatusNotFound)
	coretest.WantStatus(t, r.as(stranger).Delete("/clips/pins/"+pin.ID).Code, http.StatusNotFound)
	r.wantPins(stranger)
	tagged := r.as(server)
	for _, code := range []int{
		tagged.Get("/clips/pins").Code, tagged.Post("/clips/" + one.ID + "/pin").Code, tagged.Delete("/clips/pins/" + pin.ID).Code,
	} {
		coretest.WantStatus(t, code, http.StatusForbidden)
	}
	r.wantPins(desk, "mine")
	if r.logs.Len() != 0 || len(r.fixture.Audit.Entries()) != 0 {
		t.Errorf("the log says %s, the audit log %+v", r.logs.String(), r.fixture.Audit.Entries())
	}
}
