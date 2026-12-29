package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	returnPatience = 2 * time.Minute
	staysListed    = 50
	firstTurn      = 1

	turnTakenBack = "The owner took back what your last turn changed, so the files in this folder are as they were before it. "
	allTakenBack  = "The owner took back everything that you changed in this session, so the files in this folder are as they were before your first turn. "
	whatStayed    = "Commits stayed, and so did files that something changed again afterwards, or that came with commits made elsewhere, for example from the main branch. " +
		"Read a file again before you rely on it, and make these changes again only when you are asked to."
)

var (
	errNotApart     = errors.New("the session does not work in a worktree of its own")
	errMainFolder   = errors.New("the session works in the main folder of a repository")
	errNotAlone     = errors.New("another session is open in the same worktree")
	errNoTurnYet    = errors.New("the session has no turn yet")
	errNotLooked    = errors.New("the folder was not looked at when a turn began or ended")
	errKeepsMoving  = nodelink.Errorf(nodelink.CodeUnavailable, "the files change right now, look again in a moment")
	errHalfReturned = nodelink.Errorf(nodelink.CodeInternal, "Git put back only a part of the files. The changes show what is different")

	stayReasons = map[git.Reason]string{
		git.TooLarge:      nodelink.StaysLarge,
		git.OwnRepository: nodelink.StaysNested,
		git.ChangedLater:  nodelink.StaysChangedLater,
		git.InTheWay:      nodelink.StaysInTheWay,
	}
)

func (e *Executor) takeBack(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	return e.takeBackBy(ctx, body, (*notes).takeBack)
}

func (e *Executor) takeAllBack(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	return e.takeBackBy(ctx, body, (*notes).takeAllBack)
}

func (e *Executor) takeBackBy(ctx context.Context, body json.RawMessage, work func(noted *notes, ctx context.Context, state string) (nodelink.AgentTakeBack, error)) (any, error) {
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
	answer, err := e.returnFiles(ctx, asked, patience, func(ctx context.Context, noted *notes) (nodelink.AgentTakeBack, error) {
		return work(noted, ctx, asked.State)
	})
	if err != nil {
		return nil, err
	}
	return *answer, nil
}

func (e *Executor) returnFiles(ctx context.Context, asked nodelink.AgentTakeBackAsk, patience time.Duration, work func(ctx context.Context, noted *notes) (nodelink.AgentTakeBack, error)) (*nodelink.AgentTakeBack, error) {
	ctx, cancel := within(ctx, patience)
	defer cancel()
	if err := e.tracker.untilNoted(ctx, asked.SessionID); err != nil {
		return &nodelink.AgentTakeBack{Obstacle: e.obstacle(asked.SessionID, err)}, nil
	}
	var answer nodelink.AgentTakeBack
	known, err := e.compareFolder(ctx, asked.SessionID, func(program git.Program, baseline git.Baseline) error {
		noted, err := e.notesApart(ctx, asked, program, baseline)
		if err != nil {
			return err
		}
		answer, err = work(ctx, noted)
		return err
	})
	var refused *nodelink.Error
	switch {
	case errors.As(err, &refused):
		return nil, refused
	case errors.Is(err, errNotApart):
		answer.Obstacle = nodelink.ObstacleNoWorktree
	case errors.Is(err, errMainFolder):
		answer.Obstacle = nodelink.ObstacleMainFolder
	case errors.Is(err, errNotAlone):
		answer.Obstacle = nodelink.ObstacleNotAlone
	case errors.Is(err, errNoTurnYet):
		answer.Obstacle = nodelink.ObstacleNoTurn
	case errors.Is(err, errNotLooked):
		answer.Obstacle = nodelink.ObstacleNotLooked
	case errors.Is(err, git.ErrStateGone):
		answer.Obstacle = nodelink.ObstacleStateGone
	case err != nil:
		answer.Obstacle = e.obstacle(asked.SessionID, err)
	case known.Obstacle != "":
		answer.Obstacle = known.Obstacle
	}
	return &answer, nil
}

func (e *Executor) mayTakeBack(ctx context.Context, asked nodelink.AgentTakeBackAsk, program git.Program, baseline git.Baseline) error {
	own, found, err := e.worktrees.load(asked.SessionID)
	switch {
	case err != nil:
		return err
	case found && own.Ready && !own.Removed && contains(own.Path, baseline.Folder):
		return nil
	case found || !asked.AnyWorktree:
		return errNotApart
	}
	isApart, err := program.IsApart(ctx, baseline.Folder)
	if err != nil {
		return err
	}
	if !isApart {
		return errMainFolder
	}
	top, err := os.Stat(baseline.Top)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(asked.Others, func(folder string) bool { return isWithin(top, folder) }) {
		return errNotAlone
	}
	return nil
}

func isWithin(top os.FileInfo, folder string) bool {
	if resolved, err := filepath.EvalSymlinks(folder); err == nil {
		folder = resolved
	}
	for {
		if details, err := os.Stat(folder); err == nil && os.SameFile(top, details) {
			return true
		}
		above := filepath.Dir(folder)
		if above == folder {
			return false
		}
		folder = above
	}
}

func (e *Executor) notesApart(ctx context.Context, asked nodelink.AgentTakeBackAsk, program git.Program, baseline git.Baseline) (*notes, error) {
	sessionID := asked.SessionID
	if err := e.mayTakeBack(ctx, asked, program, baseline); err != nil {
		return nil, err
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
	last := n.Turns[len(n.Turns)-1:]
	return n.takeTurnsBack(ctx, last, state, turn{TakesBack: last[0].Number})
}

func (n *notes) takeAllBack(ctx context.Context, state string) (nodelink.AgentTakeBack, error) {
	if n.Turns[0].Number != firstTurn {
		return nodelink.AgentTakeBack{}, git.ErrStateGone
	}
	return n.takeTurnsBack(ctx, n.Turns, state, turn{TakesBack: firstTurn, TakesBackLast: n.Turns[len(n.Turns)-1].last()})
}

func (n *notes) takeTurnsBack(ctx context.Context, turns []turn, state string, back turn) (nodelink.AgentTakeBack, error) {
	answer, plan, err := n.look(ctx, turns)
	if err != nil || plan.IsNothing() || state != answer.State {
		return answer, err
	}
	answer.Done = true
	return answer, n.putBack(ctx, plan, back)
}

func (n *notes) look(ctx context.Context, turns []turn) (nodelink.AgentTakeBack, git.Return, error) {
	if slices.ContainsFunc(turns, func(one turn) bool { return !one.wasLookedAt() }) {
		return nodelink.AgentTakeBack{}, git.Return{}, errNotLooked
	}
	first, last := turns[0], turns[len(turns)-1]
	folder := n.tracker.folderOf(n.sessionID)
	plan, err := n.program.PlanReturn(ctx, folder, n.baseline, turnedBy(turns)...)
	if err != nil {
		return nodelink.AgentTakeBack{}, plan, err
	}
	found, err := n.program.Between(ctx, folder, n.baseline, plan.Now, plan.Wanted)
	if err != nil {
		return nodelink.AgentTakeBack{}, plan, err
	}
	answer := nodelink.AgentTakeBack{
		State: fmt.Sprintf("%d.%s.%s", last.Number, plan.Now.Tree, plan.Wanted.Tree),
		Turn:  first.Number, TakesBack: first.TakesBack, Prompt: first.Prompt, Began: first.Began,
		Changes: listed(found, first.Began), Commits: plan.Commits.Made, Pushed: plan.Commits.Pushed, Arrived: plan.Arrived,
	}
	for _, staying := range plan.Stays[:min(len(plan.Stays), staysListed)] {
		answer.Stays = append(answer.Stays, nodelink.AgentStaying{Path: staying.Path, Reason: stayReasons[staying.Why]})
	}
	answer.StaysUnlisted = int64(len(plan.Stays) - len(answer.Stays))
	if plan.IsNothing() {
		answer.Obstacle = nodelink.ObstacleNothing
	}
	return answer, plan, nil
}

func (t *tracker) tellsOfTakenBack(sessionID string) string {
	kept, err := t.turnsOf(sessionID)
	if err != nil {
		t.logger.Warn("an agent may not know that its files went back", "session", sessionID, "error", withoutPath(err))
	}
	if said := kept.whatWentBack(); said != "" {
		return said + whatStayed
	}
	return ""
}

func (r turnRecord) whatWentBack() string {
	lastOwn := len(r.Turns) - 1
	for lastOwn >= 0 && r.Turns[lastOwn].TakesBack != 0 && !r.Turns[lastOwn].Rewinds {
		lastOwn--
	}
	before, now := turnTakenBack, ""
	for _, back := range r.Turns[lastOwn+1:] {
		if back.TakesBackLast != 0 {
			before, now = now, allTakenBack
		} else {
			before, now = now, before
		}
	}
	return now
}

func (n *notes) putBack(ctx context.Context, plan git.Return, back turn) error {
	before := n.turnRecord
	before.Turns = slices.Clone(n.Turns)
	now := time.Now().UTC()
	back.Number, back.Began, back.Ended, back.From = n.Turns[len(n.Turns)-1].last()+1, now, now, plan.Now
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
		reached.Files, reached.Added, reached.Removed, reached.Looked = 0, 0, 0, true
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
