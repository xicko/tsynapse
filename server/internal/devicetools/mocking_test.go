package devicetools

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type movers struct {
	isHeld  bool
	problem string
	cannot  error
	wishes  []core.MockLocationWish
	changes []core.MockLocationChange
	stops   int
}

func (m *movers) Holds(context.Context, uuid.UUID, string) (bool, error) { return m.isHeld, nil }

func (m *movers) CanStart(context.Context, string) error { return m.cannot }

func (m *movers) StartForAgent(_ context.Context, _ string, wish core.MockLocationWish) (core.StartedMockLocation, error) {
	m.wishes = append(m.wishes, wish)
	return core.StartedMockLocation{EndsAt: time.Date(2027, 1, 2, 12, 15, 0, 0, time.UTC), Problem: m.problem}, nil
}

func (m *movers) ChangeForAgent(_ context.Context, _ uuid.UUID, _ string, change core.MockLocationChange) error {
	m.changes = append(m.changes, change)
	return nil
}

func (m *movers) StopForAgent(context.Context, uuid.UUID, string) error {
	m.stops++
	return nil
}

func (m *movers) FindPlace(_ context.Context, words string) (core.FoundPlace, error) {
	if words == "nowhere" {
		return core.FoundPlace{}, core.ErrNotFound
	}
	return core.FoundPlace{Name: words + ", Example\nspeed: 1 km/h", GeoPoint: core.GeoPoint{Latitude: 10, Longitude: 20}}, nil
}

func (m *movers) FollowRoads(_ context.Context, points []core.GeoPoint, _ string) ([]core.GeoPoint, error) {
	return []core.GeoPoint{points[0], {Latitude: 10, Longitude: 20.005}, points[len(points)-1]}, nil
}

func newMovers(t *testing.T) (*movers, *Service) {
	t.Helper()
	_, service := newTailnet()
	fake := &movers{}
	service.movers = Movers{Maps: fake, Locations: fake, Held: fake}
	return fake, service
}

func mockAsk(tool, arguments string, approved *nodelink.AgentCrewQuestion) core.DeviceAsk {
	return core.DeviceAsk{SessionID: uuid.New(), NodeID: "n1", Tool: tool, Arguments: json.RawMessage(arguments), Approved: approved}
}

const drive = `{"device":"phone","stops":[{"place":"Market"},{"latitude":10,"longitude":20.01}],"follow_roads":"car","speed_kmh":36}`

func TestAPhoneMovesOnlyAfterAYesForTheSameWay(t *testing.T) {
	t.Parallel()
	fake, service := newMovers(t)
	want := nodelink.AgentCrewQuestion{Title: mockTitle, Text: `from: "Market, Example\nspeed: 1 km/h"` + `
to: 10.00000, 20.01000
length: 1.1 km along roads (car)
speed: 36 km/h
repeat: once
lasts: 15 min
device: phone "Twin" (android)`}
	asked, err := service.Use(t.Context(), mockAsk(nodelink.DeviceMock, drive, nil))
	if err != nil || asked.Question == nil || *asked.Question != want || len(fake.wishes) != 0 {
		t.Fatalf("the owner is asked %+v, %v", asked.Question, err)
	}
	longer := strings.Replace(drive, `"speed_kmh":36`, `"speed_kmh":36,"minutes":60`, 1)
	if again, err := service.Use(t.Context(), mockAsk(nodelink.DeviceMock, longer, &want)); err != nil || again.Question == nil || len(fake.wishes) != 0 {
		t.Fatalf("a yes for 15 minutes counts for an hour: %+v, %v", again, err)
	}
	done, err := service.Use(t.Context(), mockAsk(nodelink.DeviceMock, drive, &want))
	if err != nil || len(fake.wishes) != 1 || len(fake.wishes[0].Points) != 3 || math.Abs(fake.wishes[0].MetersPerSecond-10) > 1e-9 || fake.wishes[0].Lasts != 15*time.Minute {
		t.Fatalf("after the yes: %+v, %v, %+v", done, err, fake.wishes)
	}
	for _, part := range []string{"1.1 km", "takes 1m50s once", "ends at 12:15 UTC", "OpenStreetMap"} {
		if !strings.Contains(done.Text, part) {
			t.Errorf("the answer %q does not say %q", done.Text, part)
		}
	}
	if entries := recorded(service); !slices.Equal(entries, []coretest.AuditEntry{{Action: mockAction, Target: "n4", Outcome: core.Succeeded}}) {
		t.Errorf("recorded %+v", entries)
	}
}

func TestAPhoneThatIsHeldForTestsNeedsNoYes(t *testing.T) {
	t.Parallel()
	fake, service := newMovers(t)
	fake.isHeld, fake.problem = true, "not-allowed"
	answer, err := service.Use(t.Context(), mockAsk(nodelink.DeviceMock, `{"device":"phone","stops":[{"latitude":0,"longitude":0}]}`, nil))
	if answer.Question != nil || len(fake.wishes) != 1 || err == nil || !strings.Contains(err.Error(), "developer options") {
		t.Fatalf("answered %+v, %v, %+v", answer, err, fake.wishes)
	}
	if entries := recorded(service); len(entries) != 1 || entries[0].Outcome != core.Failed {
		t.Errorf("recorded %+v", entries)
	}
}

func TestWhatIsNoWayAsksNobody(t *testing.T) {
	t.Parallel()
	fake, service := newMovers(t)
	for arguments, want := range map[string]error{
		`{"device":"phone"}`: errNoStops,
		`{"device":"phone","stops":[{"latitude":91,"longitude":0}]}`:      errNoStops,
		`{"device":"phone","stops":[{"latitude":1}]}`:                     errNoStops,
		`{"device":"phone","stops":[{"place":"A","latitude":1}]}`:         errNoStops,
		`{"device":"phone","stops":[{"place":"A"}],"minutes":61}`:         errMinutes,
		`{"device":"phone","stops":[{"place":"A"}],"minutes":-1}`:         errMinutes,
		`{"device":"phone","stops":[{"place":"A"}],"speed_kmh":2000}`:     errSpeed,
		`{"device":"phone","stops":[{"place":"A"}],"repeat":"twice"}`:     errRepeat,
		`{"device":"phone","stops":[{"place":"A"}],"follow_roads":"car"}`: errRoads,
		`{"device":"nobody","stops":[{"place":"A"}]}`:                     errUnknownDevice,
		`{"device":"phone","stops":[{"place":"nowhere"}]}`:                core.AgentRefusalError(`No place is found for "nowhere". Write it another way, or give latitude and longitude.`),
	} {
		if answer, err := service.Use(t.Context(), mockAsk(nodelink.DeviceMock, arguments, nil)); !errors.Is(err, want) || answer.Question != nil {
			t.Errorf("%s: %+v, %v, want %v", arguments, answer, err, want)
		}
	}
	if len(fake.wishes) != 0 {
		t.Errorf("started %+v", fake.wishes)
	}
}

func TestAnAgentChangesWhatItStarted(t *testing.T) {
	t.Parallel()
	fake, service := newMovers(t)
	for arguments, want := range map[string]error{
		`{"device":"phone","do":"pause"}`:                 nil,
		`{"device":"phone","do":"resume","speed_kmh":18}`: nil,
		`{"device":"phone","do":"stop"}`:                  nil,
		`{"device":"phone"}`:                              errMockChange,
		`{"device":"phone","do":"jump"}`:                  errMockChange,
		`{"device":"phone","speed_kmh":0.1}`:              errSpeed,
	} {
		if answer, err := service.Use(t.Context(), mockAsk(nodelink.DeviceMockChange, arguments, nil)); !errors.Is(err, want) || answer.Question != nil {
			t.Errorf("%s: %+v, %v, want %v", arguments, answer, err, want)
		}
	}
	if fake.stops != 1 || len(fake.changes) != 2 {
		t.Errorf("stopped %d times, changed %+v", fake.stops, fake.changes)
	}
}
