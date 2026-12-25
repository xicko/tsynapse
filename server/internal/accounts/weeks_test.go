package accounts

import (
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheWeekBeganSevenDaysBeforeItsNextReset(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop, attic)
	next, past := b.now.Add(24*time.Hour), b.now.Add(-9*24*time.Hour)
	reset := func(provider string, limits ...nodelink.AgentLimit) nodelink.AgentAccount {
		account := weekly(provider, ada, 0)
		account.Limits = limits
		return account
	}
	b.told[workshop] = []nodelink.AgentAccount{
		reset("claude", nodelink.AgentLimit{Name: "5 hours", ResetsAt: &next}, nodelink.AgentLimit{Name: "7 days, Opus", ResetsAt: &past}, nodelink.AgentLimit{Name: "7 days", ResetsAt: &next}),
		reset("codex", nodelink.AgentLimit{Name: "7 days", ResetsAt: &past}),
	}
	b.told[attic] = []nodelink.AgentAccount{reset("codex", nodelink.AgentLimit{Name: "5 hours", ResetsAt: &next})}
	b.told[attic][0].Name = grace
	b.check()
	began, err := b.service.WeeksBegan(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	claude, codex := began[core.AgentPlace{NodeID: workshop, Provider: "claude"}], began[core.AgentPlace{NodeID: workshop, Provider: "codex"}]
	if len(began) != 2 || !claude.Equal(b.now.Add(-6*24*time.Hour)) || !codex.Equal(b.now.Add(-2*24*time.Hour)) {
		t.Fatalf("the weeks began at %v", began)
	}
}
