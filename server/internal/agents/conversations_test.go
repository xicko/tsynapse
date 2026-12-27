package agents

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const searchTerminal = "/agent-conversations?nodeId=" + workshop + "&query=cart%20total"

func TestAComputerIsAskedForConversationsThatNoSessionHas(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	own := b.startOne()
	b.deliver(own.ID, state(1, 1, stateWorking))
	began := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	var asked nodelink.AgentConversationSearch
	b.fixture.Nodes.Handlers[nodelink.MethodAgentConversations] = func(_ string, parameters any) (any, error) {
		asked, _ = parameters.(nodelink.AgentConversationSearch)
		return nodelink.AgentFoundConversations{Elsewhere: 2, Conversations: []nodelink.AgentFoundConversation{
			{AgentKeptConversation: nodelink.AgentKeptConversation{Provider: "codex", Conversation: "c1", Title: "Cart total", Directory: "/work/shop", StartedAt: began, ChangedAt: began.Add(time.Hour)}},
			{
				AgentKeptConversation: nodelink.AgentKeptConversation{Provider: "claude", Conversation: "c2", Title: "Sums", Directory: "/work/shop", ChangedAt: began},
				Hit:                   &nodelink.AgentSaid{Position: 812, Kind: nodelink.SaidByAgent, Text: "The Cart total is right now"},
			},
		}}, nil
	}
	before := len(b.fixture.Audit.Entries())
	response := b.phone.Get(searchTerminal)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	answer := coretest.Decode[AgentConversationSearch](t, response.Body.Bytes())
	if asked.Query != "cart total" || !slices.Contains(asked.Except, own.ID) || !slices.Contains(asked.Except, "token") || slices.Contains(asked.Except, "") {
		t.Errorf("the computer was asked for %+v", asked)
	}
	if len(answer.Items) != 2 || answer.Complete || answer.Elsewhere != 2 || answer.Outdated {
		t.Fatalf("the answer is %s", response.Body)
	}
	if byTitle := answer.Items[0]; byTitle.Excerpt != nil || byTitle.Conversation.ID != "c1" || !byTitle.Conversation.StartedAt.Equal(began) {
		t.Errorf("the first is %+v", byTitle)
	}
	want := AgentConversationExcerpt{Position: 812, Kind: "message", Before: "The ", Match: "Cart total", After: " is right now"}
	if byText := answer.Items[1]; byText.Excerpt == nil || *byText.Excerpt != want || byText.Conversation.StartedAt != nil {
		t.Errorf("the second is %+v with %+v", byText, byText.Excerpt)
	}
	if cache := response.Header().Get("Cache-Control"); cache != privateAnswer {
		t.Errorf("the answer may be kept: %q", cache)
	}
	if after := len(b.fixture.Audit.Entries()); after != before {
		t.Errorf("a search left %d lines in the audit log", after-before)
	}
}

func TestAConversationIsReadFromAPlaceOrFromItsEnd(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var asked nodelink.AgentConversationWanted
	earlier, later := int64(40), int64(90)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentReadConversation] = func(_ string, parameters any) (any, error) {
		asked, _ = parameters.(nodelink.AgentConversationWanted)
		return nodelink.AgentConversationPart{
			AgentKeptConversation: nodelink.AgentKeptConversation{Provider: "claude", Conversation: "c1", Title: "Sums", Directory: "/work/shop"},
			Said:                  []nodelink.AgentSaid{{Position: 40, Kind: nodelink.SaidByPerson, Text: "add it"}, {Position: 70, Kind: nodelink.SaidByAgent, Text: "done", Steps: 3, Cut: true}},
			Before:                &earlier, From: &later,
		}, nil
	}
	path := "/agent-conversations/c1?nodeId=" + workshop + "&provider=claude"
	response := b.phone.Get(path)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	part := coretest.Decode[AgentConversationPart](t, response.Body.Bytes())
	if asked.From != nil || asked.Before != 0 || asked.Limit != 50 || asked.Conversation != "c1" || asked.Provider != "claude" {
		t.Errorf("the end was asked for with %+v", asked)
	}
	if len(part.Items) != 2 || part.Items[0].Kind != "prompt" || part.Items[1].Steps != 3 || !part.Items[1].Cut || *part.Before != 40 || *part.From != 90 || part.Conversation.Title != "Sums" {
		t.Errorf("the part is %s", response.Body)
	}
	coretest.WantStatus(t, b.phone.Get(path+"&from=0&limit=5").Code, http.StatusOK)
	if asked.From == nil || *asked.From != 0 || asked.Limit != 5 {
		t.Errorf("the beginning was asked for with %+v", asked)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-conversations/..%2Fkey?nodeId="+workshop+"&provider=claude").Code, http.StatusUnprocessableEntity)
}

func TestConversationsOfAComputerSayWhyTheyCannotBeRead(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	refusal := nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")
	refuse := func(string, any) (any, error) { return nil, refusal }
	b.fixture.Nodes.Handlers[nodelink.MethodAgentConversations], b.fixture.Nodes.Handlers[nodelink.MethodAgentReadConversation] = refuse, refuse
	response := b.phone.Get(searchTerminal)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if answer := coretest.Decode[AgentConversationSearch](t, response.Body.Bytes()); !answer.Outdated || answer.Items == nil {
		t.Errorf("an older computer answers %s", response.Body)
	}
	refusal = nodelink.Errorf(nodelink.CodeNotFound, "gone")
	coretest.WantStatus(t, b.phone.Get("/agent-conversations/c1?nodeId="+workshop+"&provider=claude").Code, http.StatusNotFound)

	nobody := coretest.Serve(t, b.service, identity.Caller{DeviceID: "tagged"})
	coretest.WantStatus(t, nobody.Get(searchTerminal).Code, http.StatusForbidden)
	coretest.WantStatus(t, nobody.Get("/agent-conversations/c1?nodeId="+workshop+"&provider=claude").Code, http.StatusForbidden)
}
