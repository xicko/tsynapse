package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	takeBackAction    = "agent.turn.take_back"
	takeAllBackAction = "agent.session.take_back"

	takeBackTimeout = 50 * time.Second
	staysMax        = 50
	obstacleShared  = "shared"
)

var (
	takeBackObstacles = append([]string{
		nodelink.ObstacleNoWorktree, nodelink.ObstacleAtWork, obstacleShared, nodelink.ObstacleNotAlone, nodelink.ObstacleNoTurn, nodelink.ObstacleNothing, nodelink.ObstacleStateGone,
		nodelink.ObstacleMoving, nodelink.ObstacleOnlyPart, nodelink.ObstacleNotLooked,
	}, obstacles...)
	stayReasons = []string{nodelink.StaysLarge, nodelink.StaysNested, nodelink.StaysChangedLater, nodelink.StaysInTheWay}

	errOnlyOwnWorktrees = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "take back a turn in a worktree that somebody made by hand"))

	oneTurn = extent{action: takeBackAction, method: nodelink.MethodAgentTakeBack, tooOld: core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "take back a turn"))}
	allOfIt = extent{action: takeAllBackAction, method: nodelink.MethodAgentTakeAllBack, tooOld: core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "take back a whole session"))}
)

type extent struct {
	action string
	method string
	tooOld error
}

type AgentTakeBack struct {
	Obstacle  string     `json:"obstacle,omitempty" enum:"no_worktree,at_work,shared,not_alone,no_turn,nothing,state_gone,moving,only_part,not_looked,no_git,no_repository,ignored,slow,not_begun,no_folder,unreadable" doc:"Why the last turn cannot be taken back. no_worktree: the session works in the main folder of a repository. shared: another agent works in its worktree now. not_alone: another session that is not in the archive belongs to the same worktree, which somebody made by hand. not_looked: the computer did not look at the folder when a turn began or ended, because that takes long there, so nobody knows which changes are the agent's. moving and only_part come only with a rewind: the files changed all the time and stay, or only a part of them was put back"`
	TakenBack bool       `json:"takenBack" doc:"False when nothing was written, because this was only a look or because the files changed since the look"`
	State     string     `json:"state,omitempty" doc:"Names what this answer shows. Send it to say yes to exactly that"`
	Turn      int64      `json:"turn" doc:"The number of the turn that is taken back, or of the first one of several"`
	TakesBack int64      `json:"takesBack,omitempty" doc:"The turn that the last turn took back, so that this brings its changes again. Missing for a turn of the agent"`
	Prompt    string     `json:"prompt" doc:"The beginning of the message that started the turn"`
	BeganAt   *time.Time `json:"beganAt,omitempty"`

	Files         []AgentChangedFile `json:"files" nullable:"false" doc:"What happens to the files when the turn is taken back"`
	Unlisted      int64              `json:"unlisted" doc:"How many more files there are"`
	Added         int64              `json:"added"`
	Removed       int64              `json:"removed"`
	Stays         []AgentStayingFile `json:"stays" nullable:"false" doc:"Files of the turn that stay as they are"`
	StaysUnlisted int64              `json:"staysUnlisted" doc:"How many more files stay"`
	Arrived       int64              `json:"arrived,omitempty" doc:"How many files stay because commits from elsewhere changed them during the turn, for example when the agent took over the main branch"`
	Commits       int64              `json:"commits" doc:"Commits that were made in the worktree since the turn began. They stay"`
	Pushed        int64              `json:"pushed" doc:"How many of them a remote has"`
}

type AgentStayingFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason" enum:"large,nested,changed_later,in_the_way" doc:"Too large to be kept, in a repository of its own, changed again after the turn, or something else is at its place now"`
}

type TakeBackInput struct {
	PathInput
	Body struct {
		State string `json:"state" minLength:"1" maxLength:"200" doc:"The state from the look"`
	}
}

func (s *Service) registerTakeBack(api huma.API) {
	huma.Register(api, core.Operation("look-at-agent-take-back", http.MethodGet, "/agent-sessions/{sessionId}/take-back", tag, "Look at what would change when the last turn of an agent is taken back", http.StatusOK), s.looksAtTakeBack(oneTurn))
	huma.Register(api, core.Operation("take-back-agent-turn", http.MethodPost, "/agent-sessions/{sessionId}/take-back", tag, "Put the files in the worktree of an agent back as they were before its last turn. Commits stay", http.StatusOK), s.takesBack(oneTurn))
	huma.Register(api, core.Operation("look-at-agent-take-all-back", http.MethodGet, "/agent-sessions/{sessionId}/take-all-back", tag, "Look at what would change when all turns of an agent are taken back", http.StatusOK), s.looksAtTakeBack(allOfIt))
	huma.Register(api, core.Operation("take-back-agent-session", http.MethodPost, "/agent-sessions/{sessionId}/take-all-back", tag, "Put the files in the worktree of an agent back as they were before its first turn. Commits stay, and what somebody else changed between the turns", http.StatusOK), s.takesBack(allOfIt))
}

func (s *Service) looksAtTakeBack(wanted extent) func(ctx context.Context, input *PathInput) (*PrivateOutput[AgentTakeBack], error) {
	return func(ctx context.Context, input *PathInput) (*PrivateOutput[AgentTakeBack], error) {
		if _, err := callerOf(ctx); err != nil {
			return nil, err
		}
		sessionID, err := sessionIDFrom(input)
		if err != nil {
			return nil, err
		}
		session, err := s.find(ctx, sessionID)
		if err != nil {
			return nil, problem(err)
		}
		found, err := s.askToTakeBack(ctx, changesTimeout, session, wanted, "")
		return wanted.answer(found, err)
	}
}

func (s *Service) takesBack(wanted extent) func(ctx context.Context, input *TakeBackInput) (*PrivateOutput[AgentTakeBack], error) {
	return func(ctx context.Context, input *TakeBackInput) (*PrivateOutput[AgentTakeBack], error) {
		if _, err := callerOf(ctx); err != nil {
			return nil, err
		}
		sessionID, err := sessionIDFrom(&input.PathInput)
		if err != nil {
			return nil, err
		}
		found, err := s.takeBackAlone(context.WithoutCancel(ctx), sessionID, wanted, input.Body.State)
		if err != nil || found.Done {
			s.recordOutcome(ctx, wanted.action, sessionID, err)
		}
		return wanted.answer(found, err)
	}
}

func (s *Service) takeBackAlone(ctx context.Context, sessionID uuid.UUID, wanted extent, state string) (nodelink.AgentTakeBack, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return nodelink.AgentTakeBack{}, err
	}
	defer release()
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nodelink.AgentTakeBack{}, err
	}
	found, err := s.askToTakeBack(ctx, takeBackTimeout, session, wanted, state)
	if err == nil && found.Done {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
	}
	return found, err
}

func (s *Service) filesToTakeBack(ctx context.Context, session store.AgentSession, state string) (asked nodelink.AgentTakeBackAsk, obstacle string, err error) {
	switch {
	case session.WorktreeFrom != "" && session.WorktreeDirectory == "":
		return asked, nodelink.ObstacleNoTurn, nil
	case session.WorktreeRemoved:
		return asked, nodelink.ObstacleNoFolder, nil
	case !isResting(session.State):
		return asked, nodelink.ObstacleAtWork, nil
	}
	switch err := s.keepsNoWriter(ctx, session); {
	case errors.Is(err, errWorktreeShared):
		return asked, obstacleShared, nil
	case err != nil:
		return asked, "", err
	}
	asked = nodelink.AgentTakeBackAsk{SessionID: session.ID.String(), State: state}
	if session.WorktreeFrom == "" {
		others, err := s.queries.ListOpenAgentFolders(ctx, store.ListOpenAgentFoldersParams{NodeID: session.NodeID, Except: session.ID, ReadsOnly: readOnlyPolicy})
		if err != nil {
			return asked, "", fmt.Errorf("list where other agents work: %w", err)
		}
		asked.AnyWorktree, asked.Others = true, others
	}
	return asked, "", nil
}

func (s *Service) askToTakeBack(ctx context.Context, timeout time.Duration, session store.AgentSession, wanted extent, state string) (nodelink.AgentTakeBack, error) {
	var found nodelink.AgentTakeBack
	asked, obstacle, err := s.filesToTakeBack(ctx, session, state)
	if err != nil || obstacle != "" {
		found.Obstacle = obstacle
		return found, err
	}
	err = s.call(ctx, timeout, session.NodeID, wanted.method, asked, &found)
	switch {
	case err != nil:
		return found, err
	case found.Obstacle == nodelink.ObstacleNoWorktree && asked.AnyWorktree:
		return found, errOnlyOwnWorktrees
	}
	return found, nil
}

func (e extent) answer(found nodelink.AgentTakeBack, err error) (*PrivateOutput[AgentTakeBack], error) {
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return nil, e.tooOld
	case errors.Is(err, errOnlyOwnWorktrees):
		return nil, errOnlyOwnWorktrees
	case err != nil:
		return nil, problem(clientError(err))
	}
	return &PrivateOutput[AgentTakeBack]{CacheControl: privateAnswer, Body: takeBackFrom(found)}, nil
}

func takeBackFrom(found nodelink.AgentTakeBack) AgentTakeBack {
	if found.Obstacle == nodelink.ObstacleMainFolder {
		found.Obstacle = nodelink.ObstacleNoWorktree
	}
	changes := toFolderChanges(found.Changes)
	answer := AgentTakeBack{
		Obstacle: known(found.Obstacle, takeBackObstacles, nodelink.ObstacleUnreadable), TakenBack: found.Done, State: found.State,
		Turn: max(found.Turn, 0), TakesBack: max(found.TakesBack, 0), Prompt: shorten.To(found.Prompt, turnPromptMax),
		Files: changes.Files, Unlisted: changes.Unlisted, Added: changes.Added, Removed: changes.Removed,
		Stays: []AgentStayingFile{}, StaysUnlisted: max(found.StaysUnlisted, 0),
		Arrived: max(found.Arrived, 0), Commits: max(found.Commits, 0), Pushed: max(found.Pushed, 0),
	}
	if !found.Began.IsZero() {
		answer.BeganAt = &found.Began
	}
	for _, staying := range found.Stays {
		if len(answer.Stays) >= staysMax || len(staying.Path) > changedPathMax {
			answer.StaysUnlisted++
			continue
		}
		answer.Stays = append(answer.Stays, AgentStayingFile{Path: staying.Path, Reason: known(staying.Reason, stayReasons, nodelink.StaysInTheWay)})
	}
	return answer
}
