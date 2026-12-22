package agents

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (b *bench) pagedApprovals(status string) []string {
	b.t.Helper()
	path := "/agent-approvals?limit=1"
	if status != "" {
		path += "&status=" + status
	}
	var ids []string
	for next := path; next != ""; {
		response := b.phone.Get(next)
		coretest.WantStatus(b.t, response.Code, http.StatusOK)
		page := coretest.Decode[core.Page[AgentApproval]](b.t, response.Body.Bytes())
		for _, approval := range page.Items {
			ids = append(ids, approval.ID)
		}
		next = ""
		if page.NextCursor != "" {
			next = path + "&cursor=" + page.NextCursor
		}
	}
	return ids
}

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
	for _, status := range []string{"", statusPending} {
		if got := b.pagedApprovals(status); !slices.Equal(got, ids) {
			t.Errorf("listed %v, want %v", got, ids)
		}
	}
}
