package care

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type bench struct {
	*coretest.Fixture
	t        *testing.T
	service  *Service
	api      humatest.TestAPI
	now      time.Time
	findings map[string][]core.Finding
	err      error
	told     int
}

func newBench(t *testing.T) *bench {
	t.Helper()
	made := &bench{
		Fixture:  coretest.New(databasetest.New(t)),
		t:        t,
		now:      time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC),
		findings: map[string][]core.Finding{},
	}
	made.Dependencies.Now = func() time.Time { return made.now }
	made.start()
	return made
}

func (b *bench) start() {
	b.service = New(b.Dependencies, []core.Check{
		{Kind: "disk", Label: wording.AsIs("The disk is full"), Look: b.answer("disk")},
		{Kind: "key", Label: wording.AsIs("A key expires"), Once: true, Look: b.answer("key")},
	})
	b.api = coretest.Serve(b.t, b.service, coretest.Caller)
}

func (b *bench) answer(kind string) func(context.Context) ([]core.Finding, error) {
	return func(context.Context) ([]core.Finding, error) { return b.findings[kind], b.err }
}

func (b *bench) find(kind string, findings ...core.Finding) {
	b.findings[kind] = findings
}

func (b *bench) look(times int) {
	b.t.Helper()
	for range times {
		if err := b.service.Look(b.t.Context()); err != nil {
			b.t.Fatal(err)
		}
		b.now = b.now.Add(lookEvery)
	}
}

func (b *bench) wantTold(want ...string) {
	b.t.Helper()
	sent := b.Push.Sent()
	var got []string
	for _, message := range sent[b.told:] {
		got = append(got, message.Title.String()+": "+message.Body.String())
	}
	b.told = len(sent)
	if !slices.Equal(got, want) {
		b.t.Fatalf("told %q, want %q", got, want)
	}
}

func (b *bench) list() ProblemList {
	b.t.Helper()
	response := b.api.Get("/problems")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[ProblemList](b.t, response.Body.Bytes())
}

func (b *bench) wantListed(want ...string) {
	b.t.Helper()
	var got []string
	for _, problem := range b.list().Items {
		got = append(got, problem.Title)
	}
	if !slices.Equal(got, want) {
		b.t.Fatalf("listed %q, want %q", got, want)
	}
}

func (b *bench) muteDisk(muted bool) {
	b.t.Helper()
	response := b.api.Patch("/problem-kinds/disk", map[string]any{"muted": muted})
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
}

func problemOf(subject string, level int32) core.Finding {
	return core.Finding{
		Subject: subject,
		Level:   level,
		Keeps:   level,
		Title:   wording.AsIs(subject + " is wrong"),
		Detail:  wording.AsIs("It broke."),
		Action:  wording.AsIs("Mend it."),
		Over:    wording.AsIs(subject + " works again."),
	}
}

func fine(subject string) core.Finding {
	return core.Finding{Subject: subject, Over: wording.AsIs(subject + " works again.")}
}

var errAway = errors.New("the check does not work")
