package care

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestAProblemEndsByHandOnlyWhenAPersonSaysSo(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	isOpen, failure := true, error(nil)
	b.service = New(b.Dependencies, []core.Check{
		{Kind: "disk", Look: b.answer("disk")},
		{Kind: "restored", Look: func(context.Context) ([]core.Finding, error) {
			if !isOpen {
				return nil, nil
			}
			return []core.Finding{{Subject: "hub", Level: 1, Sure: true, Title: wording.AsIs("restored")}}, nil
		}, Settle: func(context.Context) error {
			isOpen = failure != nil
			return failure
		}},
	})
	b.api = coretest.Serve(t, b.service, coretest.Caller)
	b.look(3)
	open := func() []Problem {
		t.Helper()
		response := b.api.Get("/problems")
		coretest.WantStatus(t, response.Code, http.StatusOK)
		return coretest.Decode[ProblemList](t, response.Body.Bytes()).Items
	}
	if got := open(); len(got) != 1 || !got[0].EndsByHand {
		t.Fatalf("the open problems are %+v", got)
	}

	const settled = "/problem-kinds/restored/settled"
	machine := coretest.Serve(t, b.service, identity.Caller{DeviceID: "n9", Tags: []string{"tag:server"}})
	coretest.WantStatus(t, machine.Put(settled).Code, http.StatusForbidden)
	coretest.WantStatus(t, b.api.Put("/problem-kinds/disk/settled").Code, http.StatusNotFound)
	failure = errors.New("the database is away")
	coretest.WantStatus(t, b.api.Put(settled).Code, http.StatusInternalServerError)
	if got := open(); len(got) != 1 {
		t.Fatalf("a failure closed the problem, left are %+v", got)
	}

	failure = nil
	coretest.WantStatus(t, b.api.Put(settled).Code, http.StatusNoContent)
	b.look(3)
	if got := open(); len(got) > 0 {
		t.Fatalf("it is open again: %+v", got)
	}
}
