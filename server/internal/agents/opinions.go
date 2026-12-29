package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	begunByOpinion = "opinion"
	opinionAction  = "agent.opinion"

	opinionWorking = "working"
	opinionDone    = "done"

	opinionsListed   = 50
	opinionsCounted  = 5
	noAnswerGiven    = "it gave no answer"
	restsAfterAnswer = "ended after its answer"
	endedWithSession = "the session that it is about was deleted"
)

var (
	errOpinionAtWork   = errors.New("another opinion on this session is still being written")
	errNoSuchAgent     = errors.New("this agent is not on the computer of the session")
	errNothingToJudge  = errors.New("the plan or the answer is no longer there to look at")
	errJudgesAnOpinion = errors.New("an opinion gets no opinion of its own")
	errNothingChanged  = errors.New("no changes of this session are there to review")
)

type cannotJudgeError struct {
	provider string
	reason   string
}

func (c cannotJudgeError) Error() string {
	return fmt.Sprintf("%s cannot be asked now: %s", nameOf(c.provider), c.reason)
}

func (s *Service) judgesOn(ctx context.Context, judged store.AgentSession) ([]AgentOpinionChoice, error) {
	var told nodelink.AgentProviders
	if err := s.call(ctx, listTimeout, judged.NodeID, nodelink.MethodAgentList, struct{}{}, &told); err != nil {
		return nil, err
	}
	rooms, err := s.knownRooms(ctx)
	if err != nil {
		return nil, err
	}
	choices := make([]AgentOpinionChoice, 0, len(told.Providers))
	for _, provider := range told.Providers {
		choice := AgentOpinionChoice{Provider: provider.Name, Same: provider.Name == judged.Provider, Obstacle: shorten.Line(provider.Problem, detailLimit)}
		room, isKnown := rooms[core.AgentPlace{NodeID: judged.NodeID, Provider: provider.Name}]
		if isKnown && s.stillHolds(room) {
			left := candidate{room: room}.left()
			choice.Left, choice.ResetsAt = &left, room.ResetsAt
		}
		if choice.Obstacle == "" && (s.isUsedUp(provider) || choice.Left != nil && room.Used > tightFrom) {
			choice.Obstacle = fmt.Sprintf("less than %d %% of its limit is left", fullyUsed-tightFrom)
		}
		choices = append(choices, choice)
	}
	slices.SortStableFunc(choices, func(one, other AgentOpinionChoice) int {
		return cmp.Or(compareTruths(one.Obstacle != "", other.Obstacle != ""), compareTruths(one.Same, other.Same), cmp.Compare(one.Provider, other.Provider))
	})
	return choices, nil
}

func (s *Service) opinionChoices(ctx context.Context, sessionID uuid.UUID, about subject) (AgentOpinionChoices, error) {
	judged, err := s.judged(ctx, sessionID)
	if err != nil {
		return AgentOpinionChoices{}, err
	}
	text, err := s.opinionText(ctx, judged, about)
	if err != nil {
		return AgentOpinionChoices{}, err
	}
	choices, err := s.judgesOn(ctx, judged)
	if err != nil {
		return AgentOpinionChoices{}, err
	}
	usual, err := s.queries.AverageTokensOfAgentOpinions(ctx, opinionsCounted)
	if err != nil {
		return AgentOpinionChoices{}, fmt.Errorf("read what opinions took: %w", err)
	}
	for _, used := range usual {
		if index := slices.IndexFunc(choices, func(choice AgentOpinionChoice) bool { return choice.Provider == used.Provider }); index >= 0 {
			choices[index].Usual = &AgentTokens{Input: used.Input, CacheWrite: used.CacheWrite, CacheRead: used.CacheRead, Output: used.Output}
		}
	}
	return AgentOpinionChoices{Items: choices, TextTokens: int64(len(text)/bytesOfOneToken) + 1}, nil
}

func (s *Service) judged(ctx context.Context, sessionID uuid.UUID) (store.AgentSession, error) {
	session, err := s.find(ctx, sessionID)
	switch {
	case err != nil:
		return store.AgentSession{}, err
	case session.OpinionOf != nil:
		return store.AgentSession{}, errJudgesAnOpinion
	case session.WorktreeRemoved:
		return store.AgentSession{}, errWorktreeRemoved
	}
	return session, nil
}

func (s *Service) beginOpinion(ctx context.Context, sessionID uuid.UUID, about subject, asked order, provider string) (store.AgentSession, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return store.AgentSession{}, err
	}
	defer release()
	judged, err := s.judged(ctx, sessionID)
	if err != nil {
		return store.AgentSession{}, err
	}
	if about.changes {
		if about.sequence, err = s.queries.NewestAgentAnswer(ctx, sessionID); err != nil {
			return store.AgentSession{}, fmt.Errorf("find the newest answer of an agent: %w", err)
		}
	}
	asked = asked.judging(judged, about, provider)
	if asked.key != "" {
		made, err := s.earlier(ctx, asked)
		if err != nil {
			return store.AgentSession{}, err
		}
		if len(made) > 0 {
			return made[0], asked.compare(made)
		}
	}
	if err := s.mayJudge(ctx, judged, about, provider); err != nil {
		return store.AgentSession{}, err
	}
	ctx = context.WithoutCancel(ctx)
	made, err := s.create(ctx, asked, []string{readOnlyPolicy})
	if err != nil {
		return store.AgentSession{}, err
	}
	s.announceJudged(made[0])
	if err := s.openLate(ctx, made[0].ID); err != nil {
		return store.AgentSession{}, err
	}
	return s.find(ctx, made[0].ID)
}

func (s *Service) mayJudge(ctx context.Context, judged store.AgentSession, about subject, provider string) error {
	if about.changes {
		if found, isKnown := s.changesOf(ctx, judged); !isKnown || len(found.Files) == 0 {
			return errNothingChanged
		}
	} else if _, err := s.resultOf(ctx, judged, about); err != nil {
		return err
	}
	opinions, err := s.opinionsOf(ctx, judged.ID)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(opinions, func(opinion AgentOpinion) bool { return opinion.State == opinionWorking }) {
		return errOpinionAtWork
	}
	choices, err := s.judgesOn(ctx, judged)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(choices, func(choice AgentOpinionChoice) bool { return choice.Provider == provider })
	if index < 0 {
		return errNoSuchAgent
	}
	if reason := choices[index].Obstacle; reason != "" {
		return cannotJudgeError{provider: provider, reason: reason}
	}
	return nil
}

func (o order) judging(judged store.AgentSession, about subject, provider string) order {
	o.prompt, o.title = shortOpinion(judged.Provider, about), "Second opinion on "+judged.Title
	if about.changes {
		o.title = "Review of " + judged.Title
	}
	o.policy, o.begunBy, o.attachments = readOnlyPolicy, begunByOpinion, []uuid.UUID{}
	o.judges, o.about = &judged.ID, about
	target := AgentTarget{NodeID: judged.NodeID, Provider: provider, Question: judged.IsQuestion}
	if !judged.IsQuestion {
		target.Directory = workFolder(judged)
	}
	if provider == judged.Provider {
		target.Model, target.Effort = judged.Model, judged.Effort
	}
	o.targets = []AgentTarget{target}
	if judged.ProjectChosen {
		o.fork.project = judged.ProjectID
	}
	return o
}

func (s *Service) opinionsOf(ctx context.Context, judgedID uuid.UUID) ([]AgentOpinion, error) {
	rows, err := s.queries.ListAgentOpinions(ctx, store.ListAgentOpinionsParams{Judged: judgedID, RowLimit: opinionsListed})
	if err != nil {
		return nil, fmt.Errorf("list second opinions: %w", err)
	}
	sessions := make([]store.AgentSession, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, row.AgentSession)
	}
	used, err := s.tokensOf(ctx, sessions)
	if err != nil {
		return nil, err
	}
	opinions := make([]AgentOpinion, 0, len(rows))
	for _, row := range rows {
		opinion := toOpinion(row.AgentSession, row.SaidKind, row.Said)
		if tokens, isCounted := used[row.AgentSession.ID]; isCounted {
			opinion.Tokens = &tokens
		}
		opinions = append(opinions, opinion)
	}
	return opinions, nil
}

func toOpinion(session store.AgentSession, saidKind, said string) AgentOpinion {
	opinion := AgentOpinion{
		SessionID: session.ID.String(), Provider: session.Provider, Model: cmp.Or(session.RunningModel, session.Model),
		State: opinionWorking, CreatedAt: session.CreatedAt, AgentOpinionSubject: AgentOpinionSubject{Sequence: session.OpinionAt, Changes: session.OpinionChanges},
	}
	if session.OpinionOn != nil {
		opinion.ApprovalID = session.OpinionOn.String()
	}
	switch {
	case !isResting(session.State):
	case session.AgentIdle && saidKind == kindMessage:
		opinion.State, opinion.Text = opinionDone, said
	case session.State == stateStopped && !session.AgentIdle:
		opinion.State = stateStopped
	default:
		opinion.State, opinion.Failure = stateFailed, cmp.Or(session.Failure, noAnswerGiven)
		if saidKind == kindError {
			opinion.Failure = shorten.Line(said, detailLimit)
		}
	}
	return opinion
}

func (s *Service) announceJudged(opinion store.AgentSession) {
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: opinion.OpinionOf.String()})
}

func (s *Service) restOpinions(ctx context.Context) error {
	answered, err := s.queries.ListAgentOpinionsToRest(ctx)
	if err != nil {
		return fmt.Errorf("list the opinions that are written: %w", err)
	}
	for _, sessionID := range answered {
		if err := s.endSession(ctx, sessionID, halt{detail: restsAfterAnswer, rests: true}); err != nil && !errors.Is(err, errUnknownSession) {
			return fmt.Errorf("end opinion %s: %w", sessionID, err)
		}
	}
	return nil
}

func (s *Service) endOpinionsOn(ctx context.Context, judgedID uuid.UUID) error {
	opinions, err := s.opinionsOf(ctx, judgedID)
	if err != nil {
		return err
	}
	for _, opinion := range opinions {
		sessionID, err := uuid.Parse(opinion.SessionID)
		if err != nil {
			return fmt.Errorf("read the id of an opinion: %w", err)
		}
		if err := s.endSession(ctx, sessionID, halt{detail: endedWithSession, rests: true}); err != nil && !errors.Is(err, errUnknownSession) {
			return fmt.Errorf("end opinion %s: %w", sessionID, err)
		}
	}
	return nil
}
