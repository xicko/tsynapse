package accounts

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheAccountWithTheMostRoomComesFirst(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop, attic, cellar)
	past, soon := b.now.Add(-time.Minute), b.now.Add(time.Hour)
	limited := func(provider, name string, limits ...nodelink.AgentLimit) nodelink.AgentAccount {
		account := weekly(provider, name, 0)
		account.Limits = limits
		return account
	}
	b.told[workshop] = []nodelink.AgentAccount{
		limited("claude", ada, nodelink.AgentLimit{Name: "5 hours", Used: 60, ResetsAt: &soon}, nodelink.AgentLimit{Name: "7 days", Used: 10, ResetsAt: &soon}),
		limited("codex", ada, nodelink.AgentLimit{Name: "5 hours", Used: 100, ResetsAt: &past}, nodelink.AgentLimit{Name: "7 days", Used: 30, ResetsAt: &soon}, nodelink.AgentLimit{Name: "7 days, Small", Used: 99}),
	}
	b.told[attic] = []nodelink.AgentAccount{
		limited("claude", grace, nodelink.AgentLimit{Name: "7 days", Used: mostUsed + 1}),
		limited("codex", grace, nodelink.AgentLimit{Name: "7 days, Small", Used: 0}),
	}
	b.told[cellar] = []nodelink.AgentAccount{
		{Provider: "claude", State: nodelink.AgentAccountHasNoLimit},
		weekly("codex", "alan@example.com", 1),
	}
	b.check()
	b.refuse[cellar] = errors.New("asleep")
	places, err := b.service.WithRoom(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(places); got != "[{n7 codex} {n7 claude}]" {
		t.Fatalf("the places are %s", got)
	}
}

func TestTheFullestLimitTellsHowMuchRoomAnAccountHas(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop)
	past, soon := b.now.Add(-time.Minute), b.now.Add(time.Hour).UTC()
	account := weekly("claude", ada, 0)
	account.Limits = []nodelink.AgentLimit{
		{Name: "5 hours", Used: 100, ResetsAt: &past}, {Name: "7 days", Used: 40, ResetsAt: &soon}, {Name: "30 days", Used: 12}, {Name: "7 days, Small", Used: 99},
	}
	b.told[workshop] = []nodelink.AgentAccount{account, {Provider: "codex", State: nodelink.AgentAccountHasNoLimit}}
	b.check()
	rooms, err := b.service.Rooms(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	room, isKnown := rooms[core.AgentPlace{NodeID: workshop, Provider: "claude"}]
	if !isKnown || len(rooms) != 1 || room.Used != 40 || !room.ResetsAt.Equal(soon) || b.now.Sub(room.MeasuredAt) > time.Minute {
		t.Fatalf("the rooms are %+v", rooms)
	}
}
