package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	rewindAction = "agent.rewind"

	rewindLookTimeout = 25 * time.Second
	rewindTimeout     = 2*time.Minute + 30*time.Second

	rewindUnknown = "unknown"

	rewoundReason = "the owner went back to before this request"
)

var (
	rewindObstacles = []string{
		nodelink.ObstacleAtWork, nodelink.ObstacleNoFolder, nodelink.RewindObstacleGone, nodelink.RewindObstacleShortened,
		nodelink.RewindObstacleElsewhere, nodelink.RewindObstacleProgram, nodelink.ObstacleOnlyPart,
	}

	errNoMessageToRewind = errors.New("there is no such message of the owner in this session")

	errCannotRewind = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "take a conversation back to an earlier message"))
)

type AgentRewoundPart struct {
	From    int64 `json:"from" doc:"The message of the owner from which on the agent forgot everything"`
	Through int64 `json:"through" doc:"The last event that belongs to it"`
}

type AgentRewind struct {
	Obstacle string         `json:"obstacle,omitempty" enum:"at_work,no_folder,unknown,gone,shortened,open_elsewhere,older_program,only_part" doc:"Why the conversation cannot go back to before this message. at_work: the agent works, or something that it started still runs. no_folder: the worktree of the session was removed. unknown: nobody knows where the message is in the conversation. gone: the conversation on the computer no longer has it. shortened: the agent made its conversation shorter after it. open_elsewhere: another program has the conversation open. older_program: the agent has to be updated first. only_part: the agent went back, but not as far as this message"`
	Rewound  bool           `json:"rewound" doc:"True when the conversation went back to before this message"`
	Messages int64          `json:"messages" doc:"How many messages the agent forgets, this one among them"`
	Files    *AgentTakeBack `json:"files,omitempty" doc:"What happens to the files when they go back as well. They can have an obstacle of their own, and then the conversation can still go back alone"`
}

type RewindLookInput struct {
	PathInput
	Sequence int64 `path:"sequence" minimum:"1" doc:"The message of the owner"`
}

type RewindInput struct {
	PathInput
	Body struct {
		Sequence   int64  `json:"sequence" minimum:"1" doc:"The message of the owner to go back to. The conversation then ends just before it"`
		FilesState string `json:"filesState,omitempty" maxLength:"200" doc:"The state of the files from the look, to put them back as well. Without it the files stay as they are. When they changed since the look, nothing happens and the answer is a new look"`
	}
}

type wayBack struct {
	target   int64
	prompts  []store.ListAgentPromptsToRewindRow
	asked    nodelink.AgentRewindAsk
	obstacle string
	files    string
	isDone   bool
}

func (s *Service) registerRewind(api huma.API) {
	huma.Register(api, core.Operation("look-at-agent-rewind", http.MethodGet, "/agent-sessions/{sessionId}/rewinds/{sequence}", tag, "Look at what happens when a conversation goes back to before a message of the owner", http.StatusOK), s.lookAtRewind)
	huma.Register(api, core.Operation("rewind-agent-session", http.MethodPost, "/agent-sessions/{sessionId}/rewinds", tag, "Take a conversation back to before a message of the owner, and the files with it if that is asked for. What was said since then stays readable", http.StatusOK), s.rewindSession)
}

func (s *Service) lookAtRewind(ctx context.Context, input *RewindLookInput) (*PrivateOutput[AgentRewind], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	way, err := s.wayBackTo(ctx, session, input.Sequence)
	if err != nil {
		return rewindAnswer(way, nodelink.AgentRewound{}, err)
	}
	if err := s.withFiles(ctx, session, &way, ""); err != nil {
		return rewindAnswer(way, nodelink.AgentRewound{}, err)
	}
	found, err := s.askToRewind(ctx, rewindLookTimeout, session, way)
	return rewindAnswer(way, found, err)
}

func (s *Service) rewindSession(ctx context.Context, input *RewindInput) (*PrivateOutput[AgentRewind], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	way, found, err := s.rewindAlone(context.WithoutCancel(ctx), sessionID, input.Body.Sequence, input.Body.FilesState)
	if err != nil || found.Removed > 0 {
		s.recordOutcome(ctx, rewindAction, sessionID, err)
	}
	return rewindAnswer(way, found, err)
}

func (s *Service) rewindAlone(ctx context.Context, sessionID uuid.UUID, target int64, filesState string) (wayBack, nodelink.AgentRewound, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return wayBack{}, nodelink.AgentRewound{}, err
	}
	defer release()
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return wayBack{}, nodelink.AgentRewound{}, err
	}
	way, err := s.wayBackTo(ctx, session, target)
	if err != nil {
		return way, nodelink.AgentRewound{}, err
	}
	if filesState != "" {
		if err := s.withFiles(ctx, session, &way, filesState); err != nil {
			return way, nodelink.AgentRewound{}, err
		}
		way.obstacle = cmp.Or(way.obstacle, way.files)
	}
	way.asked.Do = true
	found, err := s.askToRewind(ctx, rewindTimeout, session, way)
	if err != nil || found.Removed <= 0 {
		return way, found, err
	}
	return way, found, s.foldAway(ctx, session, way, found)
}

func (s *Service) wayBackTo(ctx context.Context, session store.AgentSession, target int64) (wayBack, error) {
	way := wayBack{target: target}
	if isRewound(session, target) {
		way.isDone = true
		return way, nil
	}
	prompts, err := s.queries.ListAgentPromptsToRewind(ctx, store.ListAgentPromptsToRewindParams{SessionID: session.ID, Target: target, RowLimit: nodelink.MostRewoundMessages + 1})
	if err != nil {
		return way, fmt.Errorf("list the messages to forget: %w", err)
	}
	if len(prompts) == 0 {
		return way, errNoMessageToRewind
	}
	way.prompts = prompts
	last := prompts[len(prompts)-1]
	switch {
	case len(prompts) > nodelink.MostRewoundMessages:
		way.obstacle = rewindUnknown
		return way, nil
	case last.Sequence != target || last.Detail != "":
		return way, errNoMessageToRewind
	}
	way.asked = nodelink.AgentRewindAsk{SessionID: session.ID.String(), Provider: session.Provider, Conversation: session.ResumeToken, Directory: workFolder(session)}
	for _, prompt := range prompts {
		way.asked.Messages = append(way.asked.Messages, prompt.Place)
		if prompt.Place == "" {
			way.obstacle = rewindUnknown
		}
	}
	switch {
	case session.WorktreeRemoved:
		way.obstacle = nodelink.ObstacleNoFolder
	case !isResting(session.State), session.Background > 0, session.Helpers > 0:
		way.obstacle = nodelink.ObstacleAtWork
	case session.ResumeToken == "", !last.Begins:
		way.obstacle = rewindUnknown
	}
	return way, nil
}

func (s *Service) withFiles(ctx context.Context, session store.AgentSession, way *wayBack, state string) error {
	if way.obstacle != "" || way.isDone {
		return nil
	}
	asked, obstacle, err := s.filesToTakeBack(ctx, session, state)
	if err != nil {
		return err
	}
	if obstacle != "" {
		way.files = obstacle
		return nil
	}
	way.asked.Files = &asked
	return nil
}

func (s *Service) askToRewind(ctx context.Context, timeout time.Duration, session store.AgentSession, way wayBack) (nodelink.AgentRewound, error) {
	switch {
	case way.isDone:
		return nodelink.AgentRewound{Done: true}, nil
	case way.obstacle != "":
		return nodelink.AgentRewound{Obstacle: way.obstacle}, nil
	}
	var found nodelink.AgentRewound
	if err := s.call(ctx, timeout, session.NodeID, nodelink.MethodAgentRewind, way.asked, &found); err != nil {
		return nodelink.AgentRewound{}, err
	}
	found.Removed = min(max(found.Removed, 0), len(way.prompts))
	if way.files != "" {
		found.Files = &nodelink.AgentTakeBack{Obstacle: way.files}
	}
	return found, nil
}

func (s *Service) foldAway(ctx context.Context, before store.AgentSession, way wayBack, found nodelink.AgentRewound) error {
	from := way.prompts[found.Removed-1].Sequence
	session, err := s.change(ctx, before.ID, func(ctx context.Context, made *change) error {
		if err := made.closeApprovals(ctx, rewoundReason); err != nil {
			return err
		}
		if err := made.forgetWorkerAsks(ctx, rewoundReason); err != nil {
			return err
		}
		made.forgetFrom(from)
		made.leaveEndedGoal()
		if found.ForgotGoal {
			made.session.Goal = nil
		}
		return errors.Join(made.forgetLoopsFrom(from), made.expectStoppedAgain())
	})
	if err != nil {
		return fmt.Errorf("note what an agent forgot: %w", err)
	}
	s.push.Withdraw(sessionKey(session))
	return nil
}

func (c *change) forgetFrom(sequence int64) {
	part := pgtype.Range[pgtype.Int8]{
		Lower: pgtype.Int8{Int64: sequence, Valid: true}, LowerType: pgtype.Inclusive,
		Upper: pgtype.Int8{Int64: c.session.LastSequence + 1, Valid: true}, UpperType: pgtype.Exclusive, Valid: true,
	}
	c.session.Rewound = append(append(pgtype.Multirange[pgtype.Range[pgtype.Int8]]{}, c.session.Rewound...), part)
	c.session.State, c.session.AgentIdle, c.session.EndedAt = stateIdle, true, nil
	c.session.Failure, c.session.Unanswered, c.session.SuggestedMessage, c.session.LastTool = "", "", "", ""
	c.session.Tasks, c.session.RoomUsed, c.session.RoomSize = nil, 0, 0
	c.goOnNever()
	c.prompted = true
}

func isRewound(session store.AgentSession, sequence int64) bool {
	for _, part := range rewoundParts(session) {
		if part.From <= sequence && sequence <= part.Through {
			return true
		}
	}
	return false
}

func rewoundParts(session store.AgentSession) []AgentRewoundPart {
	var parts []AgentRewoundPart
	for _, part := range session.Rewound {
		parts = append(parts, AgentRewoundPart{From: part.Lower.Int64, Through: part.Upper.Int64 - 1})
	}
	return parts
}

func (s *Service) goesOnFromEarlier(ctx context.Context, session store.AgentSession) (bool, error) {
	parts := rewoundParts(session)
	if len(parts) == 0 {
		return false, nil
	}
	isNewest, err := s.queries.IsLastAgentAnswer(ctx, store.IsLastAgentAnswerParams{SessionID: session.ID, After: parts[len(parts)-1].Through})
	if err != nil {
		return false, fmt.Errorf("look whether an agent goes on from an earlier message: %w", err)
	}
	return isNewest, nil
}

func rewindAnswer(way wayBack, found nodelink.AgentRewound, err error) (*PrivateOutput[AgentRewind], error) {
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return nil, errCannotRewind
	case err != nil:
		return nil, problem(clientError(err))
	}
	answer := AgentRewind{Obstacle: known(found.Obstacle, append([]string{rewindUnknown}, rewindObstacles...), rewindUnknown), Rewound: found.Done, Messages: int64(len(way.prompts))}
	if found.Files != nil {
		files := takeBackFrom(*found.Files)
		answer.Files = &files
	}
	return &PrivateOutput[AgentRewind]{CacheControl: privateAnswer, Body: answer}, nil
}
