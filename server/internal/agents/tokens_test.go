package agents

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type tokenDisk struct {
	asked []nodelink.AgentConversation
	spans map[string][]nodelink.AgentTokensInSpan
}

type knownWeeks map[core.AgentPlace]time.Time

func (k knownWeeks) WeeksBegan(context.Context) (map[core.AgentPlace]time.Time, error) {
	return k, nil
}

func (b *bench) countsTokens() *tokenDisk {
	disk := &tokenDisk{spans: map[string][]nodelink.AgentTokensInSpan{}}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentTokens] = func(_ string, parameters any) (any, error) {
		wanted, _ := parameters.(nodelink.AgentTokensWanted)
		answer := nodelink.AgentTokensUsed{}
		for _, conversation := range wanted.Conversations {
			disk.asked = append(disk.asked, conversation)
			if spans, isKept := disk.spans[conversation.SessionID]; isKept {
				answer.Conversations = append(answer.Conversations, nodelink.AgentConversationTokens{SessionID: conversation.SessionID, Spans: spans})
			}
		}
		return answer, nil
	}
	return disk
}

func (b *bench) countTokens(disk *tokenDisk, nodeID string) []string {
	b.t.Helper()
	disk.asked = nil
	if err := b.service.countTokensOn(b.t.Context(), nodeID); err != nil {
		b.t.Fatal(err)
	}
	var asked []string
	for _, conversation := range disk.asked {
		asked = append(asked, conversation.SessionID)
	}
	return asked
}

func (b *bench) tokenUse(today time.Time) []ProjectTokenUse {
	b.t.Helper()
	response := b.phone.Get("/agent-token-use?today=" + url.QueryEscape(today.Format(time.RFC3339)))
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentTokenUse](b.t, response.Body.Bytes()).Items
}

func spent(at time.Time, output int64) nodelink.AgentTokensInSpan {
	return nodelink.AgentTokensInSpan{At: at, AgentTokens: nodelink.AgentTokens{Input: 1, CacheWrite: 10, CacheRead: 100, Output: output}}
}

func TestTokensOfASessionAreAskedOnceForEachChangeAndNeverCountedTwice(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.connected(workshop)
	disk := b.countsTokens()
	session := b.startOne()
	if asked := b.countTokens(disk, workshop); asked != nil {
		t.Fatalf("a session without a conversation is asked for: %v", asked)
	}
	b.deliver(session.ID, state(1, 1, stateWorking))
	earlier := b.clock.read().Add(-time.Hour)
	disk.spans[session.ID] = []nodelink.AgentTokensInSpan{spent(earlier, 5), spent(earlier.Add(-time.Hour), 7), {At: earlier.Add(-9 * time.Hour), AgentTokens: nodelink.AgentTokens{Output: -1}}}
	if b.countTokens(disk, workshop); b.session(session.ID).Tokens == nil || *b.session(session.ID).Tokens != (AgentTokens{Input: 2, CacheWrite: 20, CacheRead: 200, Output: 12}) {
		t.Fatalf("the session used %+v", b.session(session.ID).Tokens)
	}
	if asked := disk.asked[0]; asked.Conversation != "token" || asked.Provider != "claude" || asked.Since != nil {
		t.Fatalf("the computer is asked for %+v", asked)
	}
	if asked := b.countTokens(disk, workshop); len(asked) != 1 {
		t.Fatalf("what may still be written is asked for %d times", len(asked))
	}
	b.clock.advance(time.Minute)
	b.countTokens(disk, workshop)
	if asked := b.countTokens(disk, workshop); asked != nil {
		t.Fatalf("a session that did not change is asked for again: %v", asked)
	}
	b.serve()
	b.deliver(session.ID, said(2, "more"))
	disk.spans[session.ID] = append(disk.spans[session.ID][:2:2], spent(earlier, 6))
	disk.spans[session.ID][0] = spent(earlier, 6)
	b.countTokens(disk, workshop)
	if used := b.session(session.ID).Tokens; used.Output != 13 || used.CacheWrite != 20 {
		t.Fatalf("after a restart of the hub the session used %+v", used)
	}
	delete(disk.spans, session.ID)
	b.deliver(session.ID, said(3, "gone"))
	b.countTokens(disk, workshop)
	if used := b.session(session.ID).Tokens; used == nil || used.Output != 13 {
		t.Fatalf("without its conversation the session used %+v", used)
	}
}

func TestEveryOlderSessionIsCountedAndAForkOnlySinceItBegan(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.connected(workshop)
	disk := b.countsTokens()
	var ids []string
	for range mostCounted + 1 {
		session := b.startOne()
		b.deliver(session.ID, state(1, 1, stateWorking))
		ids = append(ids, session.ID)
	}
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE agent_sessions SET forked_from = $1 WHERE id = $2", ids[0], ids[1]); err != nil {
		t.Fatal(err)
	}
	asked := b.countTokens(disk, workshop)
	slices.Sort(asked)
	if slices.Sort(ids); !slices.Equal(asked, ids) {
		t.Fatalf("%d of %d sessions are asked for", len(asked), len(ids))
	}
	since := 0
	for _, conversation := range disk.asked {
		if conversation.Since != nil {
			since++
		}
	}
	if since != 1 {
		t.Fatalf("%d sessions are counted only since they began", since)
	}
}

func TestAProjectSumsTodayAndTheWeekOfEachAccount(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	tokens := b.countsTokens()
	b.disks(map[string]disk{workshop: {"/work/app": repository("/work/app", sharedAddress)}, attic: {"/work/app": repository("/work/app", sharedAddress)}})
	today := b.clock.read().Truncate(nodelink.TokenSpan).Add(-2 * time.Hour)
	weeks := knownWeeks{{NodeID: workshop, Provider: "claude"}: today.Add(-48 * time.Hour)}
	b.service.UseWeeks(weeks)
	here, there := b.startAt(workshop, "/work/app"), b.startAt(attic, "/work/app")
	b.places()
	for index, session := range []AgentSession{here, there} {
		nodeID := []string{workshop, attic}[index]
		if err := b.link(t.Context(), nodeID, nodelink.MethodAgentEvents, nodelink.AgentEvents{SessionID: session.ID, Events: []nodelink.AgentEvent{state(1, 1, stateWorking)}}, nil); err != nil {
			t.Fatal(err)
		}
		tokens.spans[session.ID] = []nodelink.AgentTokensInSpan{
			spent(today, 1), spent(today.Add(-nodelink.TokenSpan), 10), spent(today.Add(-72*time.Hour), 100), spent(today.Add(-30*24*time.Hour), 1000),
		}
	}
	if b.countTokens(tokens, workshop); len(b.tokenUse(today)) != 1 {
		t.Fatalf("the projects used %+v", b.tokenUse(today))
	}
	alone := b.tokenUse(today)[0]
	if alone.Today.Output != 1 || alone.Week == nil || alone.Week.Output != 11 || alone.WeekBegan == nil || !slices.Equal(alone.Uncounted, []string{attic}) {
		t.Fatalf("with one computer the project used %+v", alone)
	}
	b.countTokens(tokens, attic)
	if both := b.tokenUse(today)[0]; both.Today.Output != 2 || both.Week != nil || len(both.Uncounted) != 0 {
		t.Fatalf("without the week of an account the project used %+v", both)
	}
	weeks[core.AgentPlace{NodeID: attic, Provider: "claude"}] = today.Add(-96 * time.Hour)
	if both := b.tokenUse(today)[0]; both.Week == nil || both.Week.Output != 122 || both.WeekBegan != nil {
		t.Fatalf("with two accounts the project used %+v", both)
	}
	if response := b.phone.Get("/agent-token-use?today=2020-01-01T00:00:00Z"); response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("a day long ago is answered with %d", response.Code)
	}
}

func TestTokensOfEachDayBelongToTheDayWhereSomebodyIs(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.connected(workshop)
	disk := b.countsTokens()
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking))
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	now := b.clock.read().In(tokyo)
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, tokyo)
	disk.spans[session.ID] = []nodelink.AgentTokensInSpan{
		spent(midnight.AddDate(0, 0, -7), 9), spent(midnight.Add(-nodelink.TokenSpan), 5), spent(midnight, 7),
	}
	b.countTokens(disk, workshop)

	response := b.phone.Get("/agent-token-days?days=3&timeZone=Asia/Tokyo")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	known := coretest.Decode[AgentTokenDays](t, response.Body.Bytes())
	outputs := []int64{}
	for _, item := range known.Items {
		outputs = append(outputs, item.Tokens.Output)
	}
	if len(known.Days) != 3 || !known.Days[2].Equal(midnight) || !slices.Equal(outputs, []int64{5, 7}) {
		t.Errorf("the days %v have %+v", known.Days, known.Items)
	}
}
