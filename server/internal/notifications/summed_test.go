package notifications

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/until"
)

type scriptedSummaries struct {
	takes  time.Duration
	err    error
	asked  [][]uuid.UUID
	ending chan error
}

func (s *scriptedSummaries) sumUp(ctx context.Context, ids []uuid.UUID) (summed, error) {
	s.asked = append(s.asked, ids)
	select {
	case <-ctx.Done():
		if s.ending != nil {
			s.ending <- ctx.Err()
		}
		return summed{}, ctx.Err()
	case <-time.After(s.takes):
		return summed{text: "Ann waits for an answer.", agent: "Claude Code", texts: 9}, s.err
	}
}

func TestASummaryReplacesTheTextQuietly(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		agent := &scriptedSummaries{takes: 20 * time.Second}
		a.summaries = agent
		a.arrive(t, 5, arrivedOften("Chat", 12, time.Hour)...)
		plain := a.after(t, settleBetween, 1)[0]
		if len(agent.asked) > 0 || plain.OnlyIfUnread {
			t.Fatal("an agent was asked while the rest was still on its way")
		}
		a.arrive(t, 0, arrivedOften("Chat", 2, time.Hour)...)
		plain = a.after(t, settleAfterLast, 2)[1]
		if len(agent.asked) != 1 || len(agent.asked[0]) != 14 || plain.Body.String() != "Chat 14\nChat: Ann" || plain.OnlyIfUnread {
			t.Fatalf("asked for %d after the message %+v", len(agent.asked), plain)
		}
		made := a.after(t, agent.takes, 3)[2]
		if made.Key != plain.Key || made.Title != plain.Title || made.Body.String() != "Ann waits for an answer.\nClaude Code read 9 of 14." || !made.Quiet || made.Urgent || !made.OnlyIfUnread {
			t.Fatalf("the summary came as %+v", made)
		}
		a.arrive(t, 0, append(arrivedOften("Mail", 11, time.Hour), arrived("Chat", time.Hour))...)
		later := a.after(t, settleAfterLast, 4)[3]
		if later.Body.String() != "Ann waits for an answer.\nClaude Code read 9 of 14.\nSince then: Chat 1 and Mail 11" || later.OnlyIfUnread || len(agent.asked) != 1 {
			t.Fatalf("what came later is told as %+v", later)
		}
	})
}

func TestNoAgentIsAskedAboutAFewOrAboutNewOnes(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		agent := &scriptedSummaries{}
		a.summaries = agent
		a.arrive(t, 0, arrivedOften("Chat", fewestToSumUp-1, time.Hour)...)
		a.after(t, settleAfterLast, 1)
		until.StillAfter(catchUpPace.Keep + time.Second)
		a.arrive(t, 0, arrivedOften("Chat", 40, time.Minute)...)
		a.after(t, settleAfterLast, 2)
		if len(agent.asked) != 0 {
			t.Fatalf("an agent was asked %d times", len(agent.asked))
		}
	})
}

func TestAnAnswerAfterAMinuteIsTooLate(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.summaries = &scriptedSummaries{takes: summaryPatience + time.Second}
		a.arrive(t, 0, arrivedOften("Chat", 40, time.Hour)...)
		a.after(t, settleAfterLast, 1)
		a.after(t, 5*time.Minute, 1)
	})
}

func TestTheEndOfTheHubEndsAQuestion(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		agent := &scriptedSummaries{takes: summaryPatience, ending: make(chan error, 1)}
		a.summaries = agent
		a.arrive(t, 0, arrivedOften("Chat", 40, time.Hour)...)
		a.after(t, settleAfterLast, 1)
		a.end()
		if err := until.Received(t, agent.ending); err == nil {
			t.Fatal("the question went on")
		}
		a.arrive(t, 0, arrivedOften("Chat", 40, time.Hour)...)
		synctest.Wait()
		if len(agent.asked) != 1 {
			t.Fatal("an agent was asked after the end")
		}
	})
}
