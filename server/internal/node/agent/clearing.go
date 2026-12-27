package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/conversations"
	"github.com/xicko/tsynapse/server/internal/node/checkouts"
	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/leftovers"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	findPatience  = 3 * time.Minute
	clearPatience = 4 * time.Minute
)

var (
	ownName = regexp.MustCompile(`^([a-z0-9-]+-)?[0-9a-f]{8}$`)

	errStays      = errors.New("the folder of the worktree is still there")
	errNotRemoved = nodelink.Errorf(nodelink.CodeNotFound, "tsynapse did not remove a worktree there in the last 30 days")
)

type workedInBoard struct {
	mutex   sync.Mutex
	folders map[string]bool
}

func (b *workedInBoard) note(worked map[string][]string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.folders = make(map[string]bool, len(worked))
	for folder, conversations := range worked {
		b.folders[folder] = len(conversations) > 0
	}
}

func (b *workedInBoard) knows(folder string) bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.folders[folder]
}

func isOfTsynapse(folder, branch string) bool {
	name := filepath.Base(folder)
	return ownName.MatchString(name) && branch == branchStart+name && filepath.Base(filepath.Dir(folder)) == worktreeHome
}

func (e *Executor) isOfAnAgent(worktree leftovers.Worktree) bool {
	return isOfTsynapse(worktree.Path, worktree.Branch) || e.leftBehind.workedIn.knows(worktree.Path)
}

func (e *Executor) doneLeftovers(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	answer := nodelink.AgentDoneLeftovers{Worktrees: []nodelink.AgentDoneLeftover{}}
	if !leftovers.MayRemove() {
		return answer, nil
	}
	if answer.Busy = len(e.heavyWork()) > 0; answer.Busy {
		return answer, nil
	}
	ctx, cancel := context.WithTimeout(ctx, clearPatience)
	defer cancel()
	program, found, err := e.findCheckouts(ctx)
	if err != nil {
		return nil, e.cannotClear(err)
	}
	done := slices.DeleteFunc(e.findDone(ctx, program, found), func(worktree leftovers.Worktree) bool {
		return !workplaces.IsSearchable(worktree.Path)
	})
	if len(done) == 0 {
		return answer, nil
	}
	places := make([]workplaces.Place, 0, len(done))
	for _, worktree := range done {
		places = append(places, workplaces.Place{Folder: worktree.Path, Since: repositories.MadeAt(worktree.Path)})
	}
	worked, err := e.workedIn(ctx, places)
	if err != nil {
		return nil, e.cannotClear(err)
	}
	e.leftBehind.workedIn.note(worked)
	for _, worktree := range done {
		if e.isOfAnAgent(worktree) {
			answer.Worktrees = append(answer.Worktrees, nodelink.AgentDoneLeftover{
				Folder: worktree.Path, Commit: worktree.Commit, Conversations: worked[worktree.Path],
			})
		}
	}
	return answer, nil
}

func (e *Executor) cannotClear(err error) error {
	e.logger.Warn("a finished worktree is not removed", "error", withoutPath(err))
	return nodelink.Errorf(nodelink.CodeUnavailable, "the finished worktrees of this computer are not known")
}

func (e *Executor) workedIn(ctx context.Context, places []conversations.Place) (map[string][]string, error) {
	homes := map[string]string{}
	for _, provider := range []string{conversations.Claude, conversations.Codex} {
		home, err := e.homeOf(provider)
		if err != nil {
			return nil, err
		}
		homes[provider] = home
	}
	return conversations.WorkedIn(ctx, homes, places)
}

func (e *Executor) findCheckouts(ctx context.Context) (git.Program, checkouts.Found, error) {
	_, _ = e.openFolders()
	program, err := e.git(ctx)
	if err != nil {
		return git.Program{}, checkouts.Found{}, err
	}
	return program, checkouts.Find(ctx, program, e.allowed(), e.knownRepositories()), nil
}

func (e *Executor) findDone(ctx context.Context, program git.Program, found checkouts.Found) []leftovers.Worktree {
	ctx, cancel := context.WithTimeout(ctx, findPatience)
	defer cancel()
	return e.whatIsDone(ctx, program, found)
}

func (e *Executor) whatIsDone(ctx context.Context, program git.Program, found checkouts.Found) []leftovers.Worktree {
	roots := e.allowed()
	done := leftovers.Done(ctx, program, found, func(path string) bool { return isAllowed(roots, path) }, time.Now())
	return slices.DeleteFunc(done, func(worktree leftovers.Worktree) bool {
		return slices.ContainsFunc(e.running(), func(open *session) bool { return contains(worktree.Path, open.directory) })
	})
}

func (e *Executor) clearLeftover(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.AgentLeftoverToClear
	if err := json.Unmarshal(body, &wanted); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the worktree is not valid")
	}
	ctx, cancel := context.WithTimeout(ctx, clearPatience)
	defer cancel()
	release, err := e.worktrees.take(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	program, found, err := e.findCheckouts(ctx)
	if err != nil {
		return nil, e.cannotClear(err)
	}
	for index := range found.Repositories {
		repository := &found.Repositories[index]
		repository.Checkouts = slices.DeleteFunc(repository.Checkouts, func(checkout git.Checkout) bool {
			return checkout.Path != wanted.Folder || checkout.Commit != wanted.Commit
		})
	}
	done := e.whatIsDone(ctx, program, found)
	if len(done) != 1 || !e.isOfAnAgent(done[0]) {
		return nodelink.AgentLeftoverCleared{}, nil
	}
	if err := e.remove(context.WithoutCancel(ctx), program, done[0]); err != nil {
		return nil, e.cannotClear(err)
	}
	return nodelink.AgentLeftoverCleared{Removed: true}, nil
}

func (e *Executor) remove(ctx context.Context, program git.Program, worktree leftovers.Worktree) error {
	ctx, cancel := context.WithTimeout(ctx, removePatience)
	defer cancel()
	defer e.leftBehind.looks.forget()
	records := e.leftBehind.records
	if err := records.Keep(leftovers.RemovedFrom(worktree, time.Now())); err != nil {
		return err
	}
	err := leftovers.Remove(ctx, program, worktree)
	if _, missing := os.Lstat(worktree.Path); !errors.Is(missing, fs.ErrNotExist) {
		return errors.Join(errStays, err, records.Drop(worktree.Path))
	}
	if err := errors.Join(err, e.worktrees.noteRemoved(worktree.Path, true)); err != nil {
		e.logger.Warn("a worktree is gone, but not all that belongs to it", "error", withoutPath(err))
	}
	return nil
}

func (e *Executor) bringBackLeftover(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.AgentLeftoverWanted
	if err := json.Unmarshal(body, &wanted); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the worktree is not valid")
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), makePatience)
	defer cancel()
	release, err := e.worktrees.take(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	defer e.leftBehind.looks.forget()
	err = e.bringBack(ctx, wanted.Folder)
	var refused *nodelink.Error
	switch {
	case err == nil:
		return struct{}{}, nil
	case errors.As(err, &refused):
		return nil, refused
	case errors.Is(err, git.ErrPlaceTaken):
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "its folder or its branch is in use again")
	}
	e.logger.Warn("a worktree did not come back", "error", withoutPath(err))
	return nil, nodelink.Errorf(nodelink.CodeInternal, "Git could not make the worktree again")
}

func (e *Executor) bringBack(ctx context.Context, folder string) error {
	known, err := e.leftBehind.records.List(time.Now())
	if err != nil {
		return err
	}
	index := slices.IndexFunc(known, func(one leftovers.Removed) bool { return one.Folder == folder })
	if index < 0 {
		return errNotRemoved
	}
	_, _ = e.openFolders()
	if roots := e.allowed(); !isAllowed(roots, folder) || !isAllowed(roots, known[index].Repository) {
		return errRepositoryAway
	}
	program, err := e.git(ctx)
	if err != nil {
		return err
	}
	if err := leftovers.BringBack(ctx, program, e.worktrees.workFolder(), known[index]); err != nil {
		return err
	}
	return errors.Join(e.leftBehind.records.Drop(folder), e.worktrees.noteRemoved(folder, false))
}

func (w *worktrees) noteRemoved(path string, isRemoved bool) error {
	var failures []error
	for _, sessionID := range w.sessions() {
		known, found, err := w.load(sessionID)
		if err == nil && found && known.Path == path && known.Removed != isRemoved {
			known.Removed = isRemoved
			err = w.save(sessionID, known)
		}
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}
