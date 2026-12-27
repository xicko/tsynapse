package agents

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type rooms map[core.AgentPlace]core.AgentRoom

func (r rooms) Rooms(context.Context) (map[core.AgentPlace]core.AgentRoom, error) { return r, nil }

func at(name string) core.AgentPlace {
	nodeID, provider, _ := strings.Cut(name, " ")
	return core.AgentPlace{NodeID: nodeID, Provider: provider}
}

func (b *bench) answering(names ...string) {
	b.t.Helper()
	var nodeIDs []string
	offered := map[string][]nodelink.AgentProvider{}
	for _, name := range names {
		place := at(name)
		if !slices.Contains(nodeIDs, place.NodeID) {
			nodeIDs = append(nodeIDs, place.NodeID)
		}
		offered[place.NodeID] = append(offered[place.NodeID], nodelink.AgentProvider{
			Name: place.Provider, Efforts: []string{"low", "high"}, Offers: []string{nodelink.AgentOffersQuestion},
		})
	}
	b.connected(nodeIDs...)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentList] = func(nodeID string, _ any) (any, error) {
		return nodelink.AgentProviders{Providers: offered[nodeID]}, nil
	}
}

func (b *bench) used(shares map[string]float64) rooms {
	known := rooms{}
	for name, share := range shares {
		resets := b.clock.read().Add(2 * time.Hour)
		known[at(name)] = core.AgentRoom{Used: share, ResetsAt: &resets, MeasuredAt: b.clock.read()}
	}
	b.service.UseRooms(known)
	return known
}

func (b *bench) choices(query string) AgentQuestionChoiceList {
	b.t.Helper()
	response := b.phone.Get("/agent-question-choices" + query)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentQuestionChoiceList](b.t, response.Body.Bytes())
}

func (b *bench) wantOrder(query string, names ...string) []AgentQuestionChoice {
	b.t.Helper()
	list := b.choices(query)
	var found []string
	for _, item := range list.Items {
		found = append(found, item.NodeID+" "+item.Provider)
	}
	if !slices.Equal(found, names) {
		b.t.Fatalf("the choices are %q, want %q", found, names)
	}
	return list.Items
}

func TestTheMostRoomAnswersAQuestion(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answering("n7 claude", "n7 codex", "n8 claude", "n8 codex", "n9 claude")
	known := b.used(map[string]float64{"n7 claude": 38, "n7 codex": 90, "n8 claude": 91, "n8 codex": 20})
	known[at("n9 claude")] = core.AgentRoom{Used: 5, MeasuredAt: b.clock.read().Add(-roomKnownFor - time.Second)}

	items := b.wantOrder("", "n8 codex", "n7 claude", "n7 codex", "n9 claude", "n8 claude")
	if *items[0].Left != 80 || items[0].ResetsAt == nil || items[0].Effort != "low" || items[0].Chosen || items[0].Reason != "its account has the most usage left" {
		t.Errorf("the first one is %+v", items[0])
	}
	if items[3].Left != nil || items[3].ResetsAt != nil || items[3].Reason != "its limits are not known" {
		t.Errorf("the one with old limits is %+v", items[3])
	}
	if *items[4].Left != 9 || items[4].Reason != "its account is nearly used up" {
		t.Errorf("the full one is %+v", items[4])
	}

	known[at("n8 claude")] = core.AgentRoom{Used: 95, MeasuredAt: b.clock.read().Add(-5 * time.Hour)}
	if last := b.choices("").Items[4]; last.NodeID != attic || last.Left == nil {
		t.Errorf("a full account that was read long ago is %+v", last)
	}
}

func TestWhatTheOwnerChoseAnswersWhileItCan(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answering("n7 claude", "n7 codex", "n8 codex")
	known := b.used(map[string]float64{"n7 claude": 95, "n7 codex": 10, "n8 codex": 50})
	chosen := "?nodeId=n7&provider=claude"
	if first := b.wantOrder(chosen, "n7 claude", "n7 codex", "n8 codex")[0]; !first.Chosen || first.Reason != "you chose it" {
		t.Errorf("the chosen one is %+v", first)
	}
	b.wantOrder("?nodeId=n8", "n8 codex", "n7 codex", "n7 claude")
	delete(known, at("n7 claude"))
	b.wantOrder(chosen, "n7 claude", "n7 codex", "n8 codex")
	known[at("n7 claude")] = core.AgentRoom{Used: 100, MeasuredAt: b.clock.read()}
	if last := b.wantOrder(chosen, "n7 codex", "n8 codex", "n7 claude")[2]; !last.Chosen || last.Reason != "its account is used up" {
		t.Errorf("the chosen one without room is %+v", last)
	}
	b.wantOrder("?nodeId=n9&provider=claude", "n7 codex", "n8 codex", "n7 claude")
}

func TestMainsPowerDecidesBetweenEqualRoom(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answering("n7 claude", "n8 claude")
	b.used(map[string]float64{"n7 claude": 40.2, "n8 claude": 40})
	b.fixture.Devices.Items = []core.Device{{ID: workshop, BatteryAt: time.Now(), Battery: 80}, {ID: attic}}
	if items := b.wantOrder("", "n8 claude", "n7 claude"); items[1].Reason != "it has as much usage left, but runs on battery" {
		t.Errorf("the one on battery is %+v", items[1])
	}
	b.used(map[string]float64{"n7 claude": 30, "n8 claude": 40})
	b.wantOrder("", "n7 claude", "n8 claude")
}

func TestOnlyWhoCanWorkIsAChoice(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.connected(workshop, attic, "n9", "n10")
	b.service.UsePauses(&pausedNodes{"n9"})
	b.fixture.Nodes.Handlers[nodelink.MethodAgentList] = func(nodeID string, _ any) (any, error) {
		offers := []string{nodelink.AgentOffersQuestion}
		switch nodeID {
		case attic:
			offers = nil
		case "n10":
			return nil, nodelink.ErrDisconnected
		}
		return nodelink.AgentProviders{Providers: []nodelink.AgentProvider{{Name: "claude", Offers: offers}, {Name: "codex", Offers: offers, Problem: "nobody is logged in"}}}, nil
	}
	b.wantOrder("", "n7 claude")
	why := map[string]string{}
	for _, obstacle := range b.choices("").Obstacles {
		why[obstacle.NodeID+" "+obstacle.Provider] = obstacle.Message
	}
	for place, message := range map[string]string{
		"n7 codex": "nobody is logged in", "n8 claude": errNoQuestions.Error(), "n9 ": pausedProblem, "n10 ": "the computer is not connected",
	} {
		if why[place] != message {
			t.Errorf("%q cannot answer because %q, want %q", place, why[place], message)
		}
	}
	b.connected()
	if list := b.choices(""); len(list.Items)+len(list.Obstacles) != 0 {
		t.Errorf("without a computer the choices are %+v", list)
	}
}
