package agents

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	workGathering = 5 * time.Second
	workLook      = time.Minute
	workBetween   = 2 * time.Minute
	workAtOnce    = 3
	workRepeat    = 9 * time.Minute
	workHolds     = 20 * time.Minute
)

type taskCount struct {
	done, total int64
}

type work struct {
	working   int
	waiting   int
	sessionID uuid.UUID
	title     string
	computer  string
	asks      string
	tool      string
	since     int64
	tasks     taskCount
}

func (w work) isOver() bool {
	return w.working+w.waiting == 0
}

func (w work) differsOnlyInTasks(other work) bool {
	w.tasks = other.tasks
	return w == other
}

type workNews struct {
	presences presences
	allowance *rate.Limiter
	told      work
	toldAt    time.Time
	begun     time.Time
	goesOn    bool
}

func newWorkNews() *workNews {
	return &workNews{allowance: rate.NewLimiter(rate.Every(workBetween), workAtOnce)}
}

func (n *workNews) counts(session store.AgentSession, now time.Time) bool {
	node := n.presences.of(session.NodeID)
	return !isHeld(session, now) && !isUnlaunched(session) && (node.linked || now.Sub(node.since) < awayAfter)
}

func (n *workNews) isDue(current work, now time.Time) bool {
	isFirst := n.toldAt.IsZero()
	switch {
	case current.isOver():
		n.begun, n.goesOn = time.Time{}, false
	case n.begun.IsZero():
		n.begun, n.goesOn = now, isFirst
	}
	switch passed := now.Sub(n.toldAt); {
	case isFirst:
		return true
	case current == n.told:
		return !current.isOver() && passed >= workRepeat
	case current.isOver():
		return true
	case current.differsOnlyInTasks(n.told):
		return passed >= workBetween
	default:
		return n.allowance.AllowN(now, 1)
	}
}

func (n *workNews) tell(current work, now time.Time) map[string]string {
	n.told, n.toldAt = current, now
	data := map[string]string{"atWork": strconv.Itoa(current.working + current.waiting)}
	if current.isOver() {
		return data
	}
	data["waiting"] = strconv.Itoa(current.waiting)
	data["begun"] = strconv.FormatInt(n.begun.UnixMilli(), 10)
	if n.goesOn {
		data["goesOn"] = "true"
	}
	if current.sessionID != uuid.Nil {
		data["sessionId"] = current.sessionID.String()
		data["title"], data["computer"] = current.title, current.computer
	}
	if current.waiting > 0 {
		data["asks"], data["tool"] = current.asks, current.tool
		data["since"] = strconv.FormatInt(current.since, 10)
	}
	if current.tasks.total > 0 {
		data["tasksDone"] = strconv.FormatInt(current.tasks.done, 10)
		data["tasksTotal"] = strconv.FormatInt(current.tasks.total, 10)
	}
	return data
}

func (s *Service) showWork(ctx context.Context) {
	news, isGathering := newWorkNews(), true
	timer := time.NewTimer(workGathering)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.workMoved:
			if !isGathering {
				isGathering = true
				timer.Reset(workGathering)
			}
		case <-timer.C:
			isGathering = false
			looksAgain, err := s.tellOfWork(ctx, news)
			if err != nil && !errors.Is(err, context.Canceled) {
				s.logger.Error("tell phones of the agents at work", "error", err)
			}
			if looksAgain {
				timer.Reset(workLook)
			}
		}
	}
}

func (s *Service) tellOfWork(ctx context.Context, news *workNews) (looksAgain bool, err error) {
	sessions, err := s.queries.ListAgentSessionsAtWork(ctx)
	if err != nil {
		return true, fmt.Errorf("list the agents at work: %w", err)
	}
	now := s.now().Round(0)
	open, err := s.queries.ListOpenAgentApprovals(ctx, now)
	if err != nil {
		return true, fmt.Errorf("list open agent approvals: %w", err)
	}
	nodeIDs := make([]string, 0, len(sessions))
	for _, session := range sessions {
		nodeIDs = append(nodeIDs, session.NodeID)
	}
	news.presences.look(nodeIDs, s.nodes.WithCapability(nodelink.CapabilityAgent), nil, now)
	current := s.workOf(ctx, sessions, open, func(session store.AgentSession) bool { return news.counts(session, now) })
	if news.isDue(current, now) {
		s.push.ShowWork(news.tell(current, now), now.Add(workHolds))
	}
	return len(sessions) > 0, nil
}

func (s *Service) workOf(ctx context.Context, sessions []store.AgentSession, open []store.AgentApproval, counts func(store.AgentSession) bool) work {
	var found work
	atWork := make(map[uuid.UUID]store.AgentSession, len(sessions))
	for _, session := range sessions {
		if !counts(session) {
			continue
		}
		atWork[session.ID] = session
		found.sessionID = session.ID
		if tasks := tasksOf(session, false); tasks != nil {
			found.tasks.done += tasks.Done
			found.tasks.total += tasks.Total
		}
	}
	waiting := make(map[uuid.UUID]bool, len(open))
	for _, asked := range open {
		if _, isAtWork := atWork[asked.SessionID]; !isAtWork {
			continue
		}
		if len(waiting) == 0 {
			found.sessionID = asked.SessionID
			found.asks, found.tool, found.since = asked.Kind, asked.Tool, asked.CreatedAt.UnixMilli()
		}
		waiting[asked.SessionID] = true
	}
	found.waiting, found.working = len(waiting), len(atWork)-len(waiting)
	if found.waiting == 0 && found.working != 1 {
		found.sessionID = uuid.Nil
		return found
	}
	named := atWork[found.sessionID]
	found.title, found.computer = shorten.To(s.pushTitle(ctx, named), pushLimit), s.computer(ctx, named.NodeID)
	return found
}
