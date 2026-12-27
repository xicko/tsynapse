package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
)

const othersPatience = 6 * time.Second

type others struct {
	of   string
	tree string
}

func (t *tracker) withoutTheSession(ctx context.Context, program git.Program, sessionID string, baseline git.Baseline, from git.Snapshot, commit string) (tree string) {
	of := fmt.Sprintf("%s.%s.%d.%s", from.Tree, from.Commit, from.Taken.UnixNano(), commit)
	t.mutex.Lock()
	known := t.others[sessionID]
	t.mutex.Unlock()
	if known.of == of {
		return known.tree
	}
	ctx, cancel := context.WithTimeout(ctx, othersPatience)
	defer cancel()
	tree, err := program.WithoutTheSession(ctx, t.folderOf(sessionID), baseline, from, commit)
	if err != nil {
		t.showsAll(sessionID, err)
		return from.Tree
	}
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.others[sessionID] = others{of: of, tree: tree}
	return tree
}

func (t *tracker) showsAll(sessionID string, err error) {
	t.logger.Warn("what came from elsewhere is shown with the changes of a session", "session", sessionID, "error", withoutPath(err))
}

func (t *tracker) forgetOthers(sessionID string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	delete(t.others, sessionID)
}

func (t *tracker) apart(ctx context.Context, program git.Program, sessionID string, baseline git.Baseline, from, to git.Snapshot) (apart git.Snapshot, leftOut int64) {
	if from.Commit == to.Commit {
		return from, 0
	}
	tree := t.withoutTheSession(ctx, program, sessionID, baseline, from, to.Commit)
	apart, leftOut, err := program.Apart(ctx, t.folderOf(sessionID), baseline, from, tree, to)
	if err != nil {
		t.showsAll(sessionID, err)
		return from, 0
	}
	return apart, leftOut
}

func (t *tracker) sinceTheBeginning(ctx context.Context, program git.Program, sessionID string, baseline git.Baseline) (found span, isJoined bool, err error) {
	commit, err := program.HeadOf(ctx, baseline)
	if err != nil {
		return span{}, false, err
	}
	from := baseline.Snapshot()
	if t.withoutTheSession(ctx, program, sessionID, baseline, from, commit) == from.Tree {
		return span{}, false, nil
	}
	to, err := program.Snapshot(ctx, t.folderOf(sessionID), baseline)
	if err != nil {
		return span{}, false, err
	}
	found = span{to: to, since: baseline.Taken}
	found.from, found.leftOut = t.apart(ctx, program, sessionID, baseline, from, to)
	return found, true, nil
}
