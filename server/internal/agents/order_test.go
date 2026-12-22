package agents

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func inPages[Item any](b *bench, path string, idOf func(Item) string) []string {
	b.t.Helper()
	var ids []string
	for next := path; next != ""; {
		response := b.phone.Get(next)
		coretest.WantStatus(b.t, response.Code, http.StatusOK)
		page := coretest.Decode[core.Page[Item]](b.t, response.Body.Bytes())
		for _, item := range page.Items {
			ids = append(ids, idOf(item))
		}
		next = ""
		if page.NextCursor != "" {
			next = path + "&cursor=" + page.NextCursor
		}
	}
	return ids
}

func idOfApproval(approval AgentApproval) string { return approval.ID }

func idOfSession(session AgentSession) string { return session.ID }

func TestApprovalsAreSortedByTheHubsClock(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	ids := []string{
		"01999999-0000-7000-8000-000000000003",
		"01999999-0000-7000-8000-000000000001",
		"01999999-0000-7000-8000-000000000002",
	}
	for _, approvalID := range ids {
		b.askAgain(id, approvalID)
		b.clock.advance(time.Minute)
	}
	slices.Reverse(ids)
	for _, filter := range []string{"", "&status=" + statusPending} {
		if got := inPages(b, "/agent-approvals?limit=1"+filter, idOfApproval); !slices.Equal(got, ids) {
			t.Errorf("listed %v, want %v", got, ids)
		}
	}
}

func TestAnOldSessionThatChangesComesFirstWhenAskedForByChange(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first := b.startOne().ID
	b.clock.advance(time.Minute)
	second := b.startOne().ID
	third := b.startOne().ID
	b.clock.advance(time.Minute)
	b.deliver(first, state(1, 1, stateWorking), state(2, 1, stateIdle))

	started := []string{third, second, first}
	updated := []string{first, third, second}
	for query, want := range map[string][]string{
		"":                             started,
		"&order=started":               started,
		"&order=updated":               updated,
		"&order=updated&state=idle":    {first},
		"&order=updated&state=stopped": nil,
	} {
		if got := inPages(b, "/agent-sessions?limit=1"+query, idOfSession); !slices.Equal(got, want) {
			t.Errorf("%q listed %v, want %v", query, got, want)
		}
	}
}
