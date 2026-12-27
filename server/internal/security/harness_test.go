package security

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

type bench struct {
	*coretest.Fixture
	t       *testing.T
	service *Service
	api     humatest.TestAPI
	now     time.Time
	told    int
}

func newBench(t *testing.T) *bench {
	t.Helper()
	made := &bench{Fixture: coretest.New(databasetest.New(t)), t: t, now: time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)}
	made.Dependencies.Now = func() time.Time { return made.now }
	made.service = New(made.Dependencies)
	made.api = coretest.Serve(t, made.service, coretest.Caller)
	return made
}

func newDevice(id, name string) core.SecurityEvent {
	return core.SecurityEvent{Kind: core.NewDevice, DeviceID: id, DeviceName: name}
}

func movedName(id, before string) core.SecurityEvent {
	return core.SecurityEvent{Kind: core.MovedName, DeviceID: id, DeviceName: "server", OtherDeviceID: before}
}

func (b *bench) note(happened ...core.SecurityEvent) {
	b.t.Helper()
	if !b.service.Note(b.t.Context(), happened...) {
		b.t.Fatal("the events were not stored")
	}
}

func (b *bench) choose(kind core.SecurityKind, choice string) {
	b.t.Helper()
	response := b.api.Patch("/security-kinds/"+string(kind), map[string]any{"choice": choice})
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	if got := coretest.Decode[SecurityKind](b.t, response.Body.Bytes()); got.Choice != choice {
		b.t.Fatalf("the choice is %q, want %q", got.Choice, choice)
	}
}

func (b *bench) page(query string) core.Page[SecurityEvent] {
	b.t.Helper()
	response := b.api.Get("/security-events" + query)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[SecurityEvent]](b.t, response.Body.Bytes())
}

func (b *bench) wantListed(want ...string) []SecurityEvent {
	b.t.Helper()
	items := b.page("").Items
	if got := titlesOf(items); !slices.Equal(got, want) {
		b.t.Fatalf("listed %q, want %q", got, want)
	}
	return items
}

func titlesOf(items []SecurityEvent) []string {
	var titles []string
	for _, item := range items {
		titles = append(titles, item.Title)
	}
	return titles
}

func (b *bench) wantTold(want ...string) {
	b.t.Helper()
	sent := b.Push.Sent()
	var got []string
	for _, message := range sent[b.told:] {
		got = append(got, message.Title.String())
	}
	b.told = len(sent)
	if !slices.Equal(got, want) {
		b.t.Fatalf("told %q, want %q", got, want)
	}
}
