package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	returnPatience = 2 * time.Minute
	staysListed    = 50
)

var (
	errNotApart     = errors.New("the session does not work in a worktree of its own")
	errNoTurnYet    = errors.New("the session has no turn yet")
	errKeepsMoving  = nodelink.Errorf(nodelink.CodeUnavailable, "the files change right now, look again in a moment")
	errHalfReturned = nodelink.Errorf(nodelink.CodeInternal, "Git put back only a part of the files. The changes show what is different")

	stayReasons = map[git.Reason]string{
		git.StaysLarge:        nodelink.StaysLarge,
		git.StaysNested:       nodelink.StaysNested,
		git.StaysChangedLater: nodelink.StaysChangedLater,
		git.StaysInTheWay:     nodelink.StaysInTheWay,
	}
)

func (e *Executor) takeBack(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentTakeBackAsk
	if err := json.Unmarshal(body, &asked); err != nil || !isPlainID(asked.SessionID) {
		return nil, errNoSession
	}
	if running := e.find(asked.SessionID); running != nil && running.isBusy() {
		return nodelink.AgentTakeBack{Obstacle: nodelink.ObstacleAtWork}, nil
	}
	patience := comparePatience
	if asked.State != "" {
		ctx, patience = context.WithoutCancel(ctx), returnPatience
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	var answer nodelink.AgentTakeBack
	known, err := e.compareFolder(ctx, asked.SessionID, func(program git.Program, baseline git.Baseline) error {
		noted, err := e.notesApart(asked.SessionID, program, baseline)
		if err != nil {
			return err
		}
		answer, err = noted.takeBack(ctx, asked.State)
		return err
	})
	var refused *nodelink.Error
	switch {
	case errors.As(err, &refused):
		return nil, refused
	case errors.Is(err, errNotApart):
		answer.Obstacle = nodelink.ObstacleNoWorktree
	case errors.Is(err, errNoTurnYet):
		answer.Obstacle = nodelink.ObstacleNoTurn
	case errors.Is(err, git.ErrStateGone):
		answer.Obstacle = nodelink.ObstacleStateGone
	case err != nil:
		answer.Obstacle = e.obstacle(asked.SessionID, err)
	case known.Obstacle != "":
		answer.Obstacle = known.Obstacle
	}
	return answer, nil
}

func (e *Executor) notesApart(sessionID string, program git.Program, baseline git.Baseline) (*notes, error) {
	own, found, err := e.worktrees.load(sessionID)
	if err != nil {
		return nil, err
	}
	if !found || !own.Ready || own.Removed || !contains(own.Path, baseline.Folder) {
		return nil, errNotApart
	}
	kept, err := e.tracker.turnsOf(sessionID)
	if err != nil {
		return nil, err
	}
	if len(kept.Turns) == 0 {
		return nil, errNoTurnYet
	}
	return &notes{tracker: e.tracker, sessionID: sessionID, program: program, baseline: baseline, turnRecord: kept}, nil
}

func (n *notes) takeBack(ctx context.Context, state string) (nodelink.AgentTakeBack, error) {
	last := n.Turns[len(n.Turns)-1]
	folder := n.tracker.folderOf(n.sessionID)
	plan, err := n.program.PlanReturn(ctx, folder, n.baseline, last.From, last.To)
	if err != nil {
		return nodelink.AgentTakeBack{}, err
	}
	found, err := n.program.Between(ctx, folder, n.baseline, plan.Now, plan.Wanted)
	if err != nil {
		return nodelink.AgentTakeBack{}, err
	}
	commits, err := n.program.CommitsSince(ctx, n.baseline, last.From)
	if err != nil {
		n.tracker.logger.Warn("the commits of a turn are not counted", "session", n.sessionID, "error", withoutPath(err))
	}
	answer := nodelink.AgentTakeBack{
		State: fmt.Sprintf("%d.%s.%s", last.Number, plan.Now.Tree, plan.Wanted.Tree),
		Turn:  last.Number, TakesBack: last.TakesBack, Prompt: last.Prompt, Began: last.Began,
		Changes: listed(found, last.Began), Commits: commits.Made, Pushed: commits.Pushed,
	}
	for _, staying := range plan.Stays[:min(len(plan.Stays), staysListed)] {
		answer.Stays = append(answer.Stays, nodelink.AgentStaying{Path: staying.Path, Reason: stayReasons[staying.Reason]})
	}
	answer.StaysUnlisted = int64(len(plan.Stays) - len(answer.Stays))
	if plan.IsNothing() {
		answer.Obstacle = nodelink.ObstacleNothing
	}
	if plan.IsNothing() || state != answer.State {
		return answer, nil
	}
	answer.Done = true
	return answer, n.putBack(ctx, plan)
}

func (n *notes) putBack(ctx context.Context, plan git.Return) error {
	before := n.turnRecord
	before.Turns = slices.Clone(n.Turns)
	last := &n.Turns[len(n.Turns)-1]
	now := time.Now().UTC()
	if last.To == nil {
		n.close(ctx, last, plan.Now)
	}
	if last.Ended.IsZero() {
		last.Ended = now
	}
	back := turn{Number: last.last() + 1, TakesBack: last.Number, Began: now, Ended: now, From: plan.Now}
	n.close(ctx, &back, plan.Wanted)
	n.Turns, n.Latest = append(n.Turns, back), plan.Wanted
	if err := n.tracker.keepTurns(n.sessionID, n.turnRecord); err != nil {
		return err
	}
	refused := n.program.Return(ctx, n.tracker.folderOf(n.sessionID), n.baseline, plan)
	after := n.snapshot(ctx)
	if refused != nil && after != nil && after.Tree == plan.Now.Tree {
		return errors.Join(errKeepsMoving, n.tracker.keepTurns(n.sessionID, before))
	}
	if after != nil {
		reached := &n.Turns[len(n.Turns)-1]
		reached.Files, reached.Added, reached.Removed = 0, 0, 0
		n.close(ctx, reached, *after)
	}
	n.tidy()
	if err := n.tracker.keepTurns(n.sessionID, n.turnRecord); err != nil {
		return err
	}
	if refused != nil {
		n.tracker.logger.Warn("a turn was taken back only in part", "session", n.sessionID, "error", withoutPath(refused))
		return errHalfReturned
	}
	return nil
}
