package accounts

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	workshop = "n7"
	attic    = "n8"
	cellar   = "n9"
	ada      = "ada@example.com"
	grace    = "grace@example.com"
)

type bench struct {
	t       *testing.T
	fixture *coretest.Fixture
	service *Service
	api     humatest.TestAPI
	now     time.Time
	told    map[string][]nodelink.AgentAccount
	refuse  map[string]error
}

func newBench(t *testing.T, nodes ...string) *bench {
	t.Helper()
	b := &bench{
		t: t, fixture: coretest.New(databasetest.New(t)), now: time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC),
		told: map[string][]nodelink.AgentAccount{}, refuse: map[string]error{},
	}
	b.fixture.Dependencies.Now = func() time.Time { return b.now }
	b.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityAgent: nodes}
	b.fixture.Nodes.Handlers = map[string]coretest.NodeHandler{
		nodelink.MethodAgentAccounts: func(nodeID string, _ any) (any, error) {
			return nodelink.AgentAccounts{Accounts: b.told[nodeID]}, b.refuse[nodeID]
		},
	}
	b.service = New(b.fixture.Dependencies)
	b.api = coretest.Serve(t, b.service, coretest.Caller)
	return b
}

func (b *bench) check() AgentAccountList {
	b.t.Helper()
	response := b.api.Post("/agent-account-checks")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentAccountList](b.t, response.Body.Bytes())
}

func (b *bench) list() AgentAccountList {
	b.t.Helper()
	response := b.api.Get("/agent-accounts")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentAccountList](b.t, response.Body.Bytes())
}

func weekly(provider, name string, used float64) nodelink.AgentAccount {
	return nodelink.AgentAccount{
		Provider: provider, State: nodelink.AgentAccountRead, Name: name, Organization: "Example Engines", Plan: "max",
		Limits: []nodelink.AgentLimit{{Name: "7 days", Used: used, WindowMinutes: 10_080}},
	}
}

func placesOf(account AgentAccount) []string {
	nodes := make([]string, 0, len(account.Places))
	for _, place := range account.Places {
		nodes = append(nodes, place.NodeID)
	}
	return nodes
}

func TestTheSameAccountIsOneRowWithTheNewestValue(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop, attic, cellar)
	older, other := weekly("claude", strings.ToUpper(ada), 30), weekly("claude", grace, 5)
	older.AgeMillis = 40_000
	newer := weekly("claude", ada, 31)
	newer.AgeMillis = 10_000
	b.told = map[string][]nodelink.AgentAccount{workshop: {newer}, attic: {older}, cellar: {other}}
	for range 5 {
		list := b.check()
		if len(list.Items) != 2 {
			t.Fatalf("two accounts are listed as %+v", list.Items)
		}
		shared := list.Items[slices.IndexFunc(list.Items, func(account AgentAccount) bool { return strings.EqualFold(account.Name, ada) })]
		if shared.Limits[0].Used != 31 || !slices.Equal(placesOf(shared), []string{workshop, attic}) || !shared.MeasuredAt.Equal(b.now.Add(-10*time.Second)) {
			t.Fatalf("the shared account is %+v", shared)
		}
	}
}

func TestAKeptAnswerDoesNotLookNew(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop)
	b.told[workshop] = []nodelink.AgentAccount{weekly("claude", ada, 30)}
	b.check()
	measured := b.now
	b.now = b.now.Add(3 * time.Hour)
	b.told[workshop] = []nodelink.AgentAccount{{Provider: "claude", State: nodelink.AgentAccountUnreadable, Problem: "it did not answer"}}
	list := b.check()
	if len(list.Items) != 1 || len(list.Without) != 0 {
		t.Fatalf("the list is %+v", list)
	}
	account := list.Items[0]
	place := account.Places[0]
	if !account.MeasuredAt.Equal(measured) || place.State != nodelink.AgentAccountUnreadable || place.Problem == "" || !place.CheckedAt.Equal(b.now) {
		t.Fatalf("a value of three hours ago is told as %+v", account)
	}
}

func TestAnAccountThatNoComputerUsesIsGone(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop)
	b.told[workshop] = []nodelink.AgentAccount{weekly("claude", ada, 30), weekly("codex", ada, 8)}
	if list := b.check(); len(list.Items) != 2 {
		t.Fatalf("the accounts are %+v", list.Items)
	}
	b.now = b.now.Add(time.Minute)
	b.told[workshop] = []nodelink.AgentAccount{{Provider: "claude", State: nodelink.AgentAccountLoggedOut}}
	list := b.check()
	if len(list.Items) != 0 || len(list.Without) != 1 || list.Without[0].State != nodelink.AgentAccountLoggedOut {
		t.Fatalf("after the logout the list is %+v", list)
	}
}

func TestAComputerThatDoesNotAnswerHidesNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop, attic, cellar)
	b.told = map[string][]nodelink.AgentAccount{workshop: {weekly("claude", ada, 30)}, cellar: {weekly("claude", grace, 5)}}
	b.check()
	b.refuse = map[string]error{
		attic:  nodelink.Errorf(nodelink.CodeUnknownMethod, "agent.accounts is not supported here"),
		cellar: context.DeadlineExceeded,
	}
	list := b.check()
	if len(list.Items) != 2 || len(list.Problems) != 2 {
		t.Fatalf("the list is %+v", list)
	}
	if old, slow := list.Problems[0], list.Problems[1]; old.NodeID != attic || !old.Outdated || slow.NodeID != cellar || slow.Outdated {
		t.Fatalf("the problems are %+v", list.Problems)
	}
	if known := b.list(); len(known.Items) != 2 || len(known.Problems) != 0 {
		t.Fatalf("without a check the list is %+v", known)
	}
}

func TestAComputerTellsAChangeByItself(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	body, err := json.Marshal(nodelink.AgentAccounts{Accounts: []nodelink.AgentAccount{weekly("codex", ada, 55)}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.service.LinkHandlers(attic)[nodelink.MethodAgentAccountsTold](t.Context(), body, nil); err != nil {
		t.Fatal(err)
	}
	if list := b.list(); len(list.Items) != 1 || list.Items[0].Limits[0].Used != 55 || list.Items[0].Limits[0].WindowMinutes != 10_080 || !slices.Contains(b.fixture.Events.Published(), events.AgentAccountsUpdated) {
		t.Fatalf("the list is %+v, the events are %v", list, b.fixture.Events.Published())
	}
}

func TestWhatAComputerTellsIsChecked(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop)
	odd := weekly("claude", "ada\x00\n"+strings.Repeat("a", 500), 250)
	odd.AgeMillis = 1 << 62
	odd.Limits[0].WindowMinutes = -1
	odd.Limits = append(odd.Limits, nodelink.AgentLimit{Name: "\x00", Used: 1})
	b.told[workshop] = []nodelink.AgentAccount{odd, weekly("claude", grace, 1), weekly("../etc", grace, 1), {Provider: "codex", State: "wonderful"}}
	list := b.check()
	if len(list.Items) != 1 || len(list.Without) != 0 {
		t.Fatalf("the list is %+v", list)
	}
	account := list.Items[0]
	if len(account.Name) != nameLimit || len(account.Limits) != 1 || account.Limits[0].Used != 100 || account.Limits[0].WindowMinutes != 0 || !account.MeasuredAt.Before(b.now) {
		t.Fatalf("the account is %+v", account)
	}
}

func TestAccountsWithoutANameAreNotMixedUp(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop, attic)
	b.told = map[string][]nodelink.AgentAccount{workshop: {weekly("claude", "", 1)}, attic: {weekly("claude", "", 2)}}
	if list := b.check(); len(list.Items) != 2 {
		t.Fatalf("two unknown accounts are listed as %+v", list.Items)
	}
}

func TestWhatWasUsedOfALimitIsKnownForEachDay(t *testing.T) {
	t.Parallel()
	b := newBench(t, workshop, attic)
	resets := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	bothTell := func(used float64, resetsAt time.Time) {
		account := weekly("claude", ada, used)
		account.Limits[0].ResetsAt = &resetsAt
		b.told[workshop], b.told[attic] = []nodelink.AgentAccount{account}, []nodelink.AgentAccount{account}
		b.check()
		b.now = b.now.Add(2 * time.Minute)
	}
	bothTell(30, resets)
	bothTell(42, resets)
	bothTell(44, resets)
	b.now = time.Date(2026, 12, 26, 11, 0, 0, 0, time.UTC)
	bothTell(50, resets)
	b.now = time.Date(2026, 12, 26, 13, 0, 0, 0, time.UTC)
	bothTell(3, resets.Add(week))

	response := b.api.Get("/agent-limit-days?days=2&timeZone=Asia/Tokyo")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	known := coretest.Decode[AgentLimitDays](t, response.Body.Bytes())
	points := map[string]float64{}
	for _, item := range known.Items {
		points[item.Day.Format(time.RFC3339)+" "+item.Name] = item.Points
	}
	want := map[string]float64{"2026-12-24T15:00:00Z 7 days": 14, "2026-12-25T15:00:00Z 7 days": 9}
	if len(known.Days) != 2 || !maps.Equal(points, want) {
		t.Errorf("the days have %v, want %v", points, want)
	}
	coretest.WantStatus(t, b.api.Get("/agent-limit-days?timeZone=Nowhere/Town").Code, http.StatusUnprocessableEntity)
}
