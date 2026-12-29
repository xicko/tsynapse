package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	checkForkTimeout = 25 * time.Second
	entriesAfterward = 50

	cannotFork  = "agents:cannot-fork"
	forkUnknown = "unknown"
	forkWorking = "working"
)

var (
	errNoForks  = errors.New(core.TooOld(core.ThisComputer, "continue from an answer"))
	errNoAnswer = errors.New("there is no such answer in this session")

	forkRefusals = map[string]error{
		forkUnknown:                  core.Problem(http.StatusConflict, cannotFork, "Nobody knows where this answer is in the conversation."),
		forkWorking:                  core.Problem(http.StatusConflict, cannotFork, "The agent still works on this answer."),
		nodelink.ForkObstacleGone:    core.Problem(http.StatusConflict, cannotFork, "The conversation of this session is no longer on its computer."),
		nodelink.ForkObstacleNewest:  core.Problem(http.StatusConflict, cannotFork, "This agent can only continue from its newest answer."),
		nodelink.ForkObstacleProgram: core.Problem(http.StatusConflict, cannotFork, "The agent on this computer is too old to continue from an answer. Update it."),
		nodelink.ForkObstacleRemoved: core.Problem(http.StatusConflict, cannotFork, "The worktree of this session was removed, so there are no files to continue with."),
	}
)

func (s *Service) forkPoint(ctx context.Context, session store.AgentSession, sequence int64) (point nodelink.AgentFork, obstacle string, err error) {
	entries, err := s.queries.ListAgentEvents(ctx, store.ListAgentEventsParams{SessionID: session.ID, After: sequence - 1, RowLimit: entriesAfterward})
	if err != nil {
		return nodelink.AgentFork{}, "", fmt.Errorf("read an answer: %w", err)
	}
	if len(entries) == 0 || entries[0].Sequence != sequence || entries[0].Kind != kindMessage {
		return nodelink.AgentFork{}, "", errNoAnswer
	}
	if session.WorktreeRemoved {
		return nodelink.AgentFork{}, nodelink.ForkObstacleRemoved, nil
	}
	if isRewound(session, sequence) {
		return nodelink.AgentFork{}, forkUnknown, nil
	}
	end, hasEnded := endOfAnswer(entries[1:])
	switch {
	case !hasEnded && len(entries) == entriesAfterward, !hasEnded && isResting(session.State):
		return nodelink.AgentFork{}, forkUnknown, nil
	case !hasEnded:
		return nodelink.AgentFork{}, forkWorking, nil
	}
	isLast, err := s.queries.IsLastAgentAnswer(ctx, store.IsLastAgentAnswerParams{SessionID: session.ID, After: end.Sequence})
	if err != nil {
		return nodelink.AgentFork{}, "", fmt.Errorf("look for a newer answer: %w", err)
	}
	point = nodelink.AgentFork{SessionID: session.ID.String(), Conversation: end.Conversation, At: end.Place, Newest: isLast && isResting(session.State)}
	if point.Newest {
		point.Conversation = cmp.Or(point.Conversation, session.ResumeToken)
	}
	if point.Conversation == "" || point.At == "" && !point.Newest {
		return nodelink.AgentFork{}, forkUnknown, nil
	}
	return point, "", nil
}

func endOfAnswer(later []store.AgentEvent) (store.AgentEvent, bool) {
	for _, entry := range later {
		switch entry.Kind {
		case kindState:
			if entry.Body == stateIdle {
				return entry, entry.Tool == "" && entry.Detail == ""
			}
		case kindError:
		default:
			return store.AgentEvent{}, false
		}
	}
	return store.AgentEvent{}, false
}

func (s *Service) checkedForkPoint(ctx context.Context, session store.AgentSession, sequence int64) (nodelink.AgentFork, string, error) {
	point, obstacle, err := s.forkPoint(ctx, session, sequence)
	if err != nil || obstacle != "" {
		return point, obstacle, err
	}
	obstacle, err = s.forkObstacle(ctx, session.NodeID, nodelink.AgentForkCheck{Provider: session.Provider, Fork: point, Worktree: session.WorktreeFrom != ""})
	return point, obstacle, err
}

func (s *Service) forkObstacle(ctx context.Context, nodeID string, asked nodelink.AgentForkCheck) (string, error) {
	var told nodelink.AgentForkChecked
	err := s.call(ctx, checkForkTimeout, nodeID, nodelink.MethodAgentCheckFork, asked, &told)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return "", errNoForks
	}
	if err != nil {
		return "", err
	}
	if _, isKnown := forkRefusals[told.Obstacle]; told.Obstacle != "" && !isKnown {
		return forkUnknown, nil
	}
	return told.Obstacle, nil
}

func (s *Service) fork(ctx context.Context, sourceID uuid.UUID, sequence int64, asked order) (store.AgentSession, error) {
	release, err := s.locks.acquire(ctx, sourceID)
	if err != nil {
		return store.AgentSession{}, err
	}
	defer release()
	source, err := s.find(ctx, sourceID)
	if err != nil {
		return store.AgentSession{}, err
	}
	asked = asked.from(source, sequence)
	if asked.key != "" {
		made, err := s.earlier(ctx, asked)
		if err != nil {
			return store.AgentSession{}, err
		}
		if len(made) > 0 {
			return made[0], asked.compare(made)
		}
	}
	point, obstacle, err := s.checkedForkPoint(ctx, source, sequence)
	if err != nil {
		return store.AgentSession{}, err
	}
	if obstacle != "" {
		return store.AgentSession{}, forkRefusals[obstacle]
	}
	asked.fork.wish = &point
	made, err := s.start(ctx, asked)
	if err != nil {
		return store.AgentSession{}, err
	}
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sourceID.String()})
	return made[0], nil
}

func (o order) from(source store.AgentSession, sequence int64) order {
	o.policy, o.planFirst = source.ApprovalPolicy, source.Plan == planWanted
	if source.Title != usualTitle(source) {
		o.title, o.titleBy = source.Title, source.TitleBy
	}
	o.targets = []AgentTarget{{
		NodeID: source.NodeID, Provider: source.Provider, Directory: shownDirectory(source), Model: source.Model, Effort: source.Effort, Question: source.IsQuestion,
	}}
	if source.WorktreeFrom != "" {
		o.targets[0].WorktreeFrom = cmp.Or(source.WorktreeBranch, source.WorktreeFrom)
	}
	o.fork = forkOrder{source: &source.ID, sequence: sequence}
	if source.ProjectChosen {
		o.fork.project = source.ProjectID
	}
	return o
}

func (c *change) placeAnswer(event nodelink.AgentEvent, before int) {
	place := event.Place
	if place == nil || event.State != stateIdle || len(c.entries) == before || len(place.Conversation) > tokenLimit || len(place.At) > tokenLimit {
		return
	}
	last := &c.entries[len(c.entries)-1]
	if last.Kind == kindState && last.Body == stateIdle {
		last.Conversation, last.Place = storable(place.Conversation), storable(place.At)
	}
}
