package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	worktreeRecords = "worktrees"
	worktreeWork    = "worktree-work"
	recordEnding    = ".json"

	worktreeHome   = ".worktrees"
	ignoreFile     = ".gitignore"
	ignoreAll      = "*\n"
	branchStart    = "agent-"
	titleLetters   = 40
	uniqueLetters  = 8
	makePatience   = 40 * time.Second
	removePatience = 2 * time.Minute
)

var (
	otherLetters = regexp.MustCompile(`[^a-z0-9]+`)

	errWorktreeGone   = nodelink.Errorf(nodelink.CodeNotFound, "the worktree of this session was removed, start a new session")
	errRepositoryAway = nodelink.Errorf(nodelink.CodeForbidden, "the repository of this folder begins outside the folders where agents may work")
)

type madeWorktree struct {
	git.Worktree

	Ready   bool `json:"ready,omitempty"`
	Removed bool `json:"removed,omitempty"`
}

type worktrees struct {
	state  *os.Root
	base   string
	logger *slog.Logger
	turn   chan struct{}
}

func openWorktrees(state *os.Root, directory string, logger *slog.Logger) (*worktrees, error) {
	if err := state.MkdirAll(worktreeRecords, 0o700); err != nil {
		return nil, fmt.Errorf("create the folder for worktrees: %w", err)
	}
	base, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, fmt.Errorf("find the folder for worktrees: %w", err)
	}
	return &worktrees{state: state, base: base, logger: logger, turn: make(chan struct{}, 1)}, nil
}

func (w *worktrees) take(ctx context.Context) (release func(), err error) {
	if err := enter(ctx, w.turn); err != nil {
		return nil, err
	}
	return func() {
		if err := w.state.RemoveAll(worktreeWork); err != nil {
			w.logger.Warn("tidy the folder for worktrees", "error", withoutPath(err))
		}
		<-w.turn
	}, nil
}

func (w *worktrees) workFolder() string {
	return filepath.Join(w.base, worktreeWork)
}

func (w *worktrees) load(sessionID string) (known madeWorktree, found bool, err error) {
	if !isPlainID(sessionID) {
		return madeWorktree{}, false, nil
	}
	content, err := w.state.ReadFile(path.Join(worktreeRecords, sessionID+recordEnding))
	if errors.Is(err, fs.ErrNotExist) {
		return madeWorktree{}, false, nil
	}
	if err == nil {
		err = json.Unmarshal(content, &known)
	}
	if err != nil {
		return madeWorktree{}, false, fmt.Errorf("read where a worktree is: %w", withoutPath(err))
	}
	return known, true, nil
}

func (w *worktrees) save(sessionID string, made madeWorktree) error {
	content, err := json.Marshal(made)
	if err != nil {
		return fmt.Errorf("write where a worktree is: %w", err)
	}
	name := path.Join(worktreeRecords, sessionID+recordEnding)
	if err := w.state.WriteFile(name+".new", content, 0o600); err != nil {
		return fmt.Errorf("write where a worktree is: %w", withoutPath(err))
	}
	if err := w.state.Rename(name+".new", name); err != nil {
		return fmt.Errorf("write where a worktree is: %w", withoutPath(err))
	}
	return nil
}

func (w *worktrees) drop(sessionID string) error {
	if err := w.state.Remove(path.Join(worktreeRecords, sessionID+recordEnding)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("forget a worktree: %w", withoutPath(err))
	}
	return nil
}

func (w *worktrees) sessions() []string {
	entries, err := fs.ReadDir(w.state.FS(), worktreeRecords)
	if err != nil {
		w.logger.Warn("list the worktrees of sessions", "error", withoutPath(err))
	}
	var sessions []string
	for _, entry := range entries {
		if sessionID, isRecord := strings.CutSuffix(entry.Name(), recordEnding); isRecord && isPlainID(sessionID) && len(sessions) < foldersAtMost {
			sessions = append(sessions, sessionID)
		}
	}
	return sessions
}

func (e *Executor) worktreeAtWork(sessionID string) *nodelink.AgentWorktree {
	known, found, err := e.worktrees.load(sessionID)
	if err != nil {
		e.logger.Warn("the hub is not told where an agent works", "session", sessionID, "error", err)
	}
	if err != nil || !found || !known.Ready || known.Removed {
		return nil
	}
	directory, err := allowedDirectory(e.allowed(), known.Folder)
	if err != nil {
		return nil
	}
	return &nodelink.AgentWorktree{Directory: directory, Branch: known.Branch}
}

func (e *Executor) workplace(ctx context.Context, request nodelink.AgentStart) (string, *nodelink.AgentWorktree, error) {
	if request.Question {
		directory, err := e.questions.prepare(request.SessionID)
		return directory, nil, err
	}
	_, _ = e.openFolders()
	known, found, err := e.worktrees.load(request.SessionID)
	if err != nil {
		e.logger.Warn("the worktree of a session is not known", "session", request.SessionID, "error", err)
		return "", nil, nodelink.Errorf(nodelink.CodeInternal, "the worktree of this session is not known")
	}
	if found && known.Removed {
		return "", nil, errWorktreeGone
	}
	if !found || !known.Ready {
		directory, err := allowedDirectory(e.allowed(), request.Directory)
		if err != nil || request.Worktree == nil {
			return directory, nil, err
		}
		made, err := e.makeWorktree(ctx, request, directory)
		if err != nil {
			return "", nil, e.refusedWorktree(request.SessionID, err)
		}
		known = made
	}
	directory, err := allowedDirectory(e.allowed(), known.Folder)
	if err != nil {
		return "", nil, err
	}
	return directory, &nodelink.AgentWorktree{Directory: directory, Branch: known.Branch}, nil
}

func (e *Executor) refusedWorktree(sessionID string, err error) error {
	var refused *nodelink.Error
	switch {
	case errors.As(err, &refused):
		return refused
	case errors.Is(err, errNotInstalled):
		return nodelink.Errorf(nodelink.CodeNotFound, "Git is not installed on this computer")
	case errors.Is(err, git.ErrNoRepository):
		return nodelink.Errorf(nodelink.CodeNotFound, "the folder is in no Git repository")
	case errors.Is(err, git.ErrNoBranch):
		return nodelink.Errorf(nodelink.CodeNotFound, "the branch does not exist in this repository")
	case errors.Is(err, git.ErrNoSuchFolder):
		return nodelink.Errorf(nodelink.CodeNotFound, "the branch does not have this folder")
	}
	e.logger.Warn("a worktree was not made", "session", sessionID, "error", withoutPath(err))
	if errors.Is(err, context.DeadlineExceeded) {
		return nodelink.Errorf(nodelink.CodeInvalid, "the repository is too large to make a worktree in time")
	}
	return nodelink.Errorf(nodelink.CodeInvalid, "Git could not make a worktree")
}

func (e *Executor) makeWorktree(ctx context.Context, request nodelink.AgentStart, directory string) (madeWorktree, error) {
	ctx, cancel := within(ctx, makePatience)
	defer cancel()
	release, err := e.worktrees.take(ctx)
	if err != nil {
		return madeWorktree{}, err
	}
	defer release()
	program, err := e.git(ctx)
	if err != nil {
		return madeWorktree{}, err
	}
	half, found, err := e.worktrees.load(request.SessionID)
	switch {
	case err != nil:
		return madeWorktree{}, err
	case found && half.Ready:
		return half, nil
	case found:
		if err := program.RemoveWorktree(ctx, half.Worktree, true); err != nil {
			e.logger.Warn("a half-made worktree stays", "session", request.SessionID, "error", withoutPath(err))
		}
	}
	place, err := program.Locate(ctx, directory)
	if err != nil {
		return madeWorktree{}, err
	}
	home, err := worktreeHomeFor(e.allowed(), place.Top)
	if err != nil {
		return madeWorktree{}, err
	}
	name := worktreeName(request.Worktree.Name, request.SessionID)
	wanted := madeWorktree{Worktree: git.Worktree{
		Folder: directory, Path: filepath.Join(home, name), Repository: place.Top, Branch: branchStart + name,
	}}
	if err := e.worktrees.save(request.SessionID, wanted); err != nil {
		return madeWorktree{}, err
	}
	made, err := e.addWorktree(ctx, program, *request.Worktree, wanted.Worktree)
	if err != nil {
		return madeWorktree{}, errors.Join(err, e.worktrees.drop(request.SessionID))
	}
	ready := madeWorktree{Worktree: made, Ready: true}
	return ready, e.worktrees.save(request.SessionID, ready)
}

func worktreeName(title, sessionID string) string {
	name := strings.Trim(otherLetters.ReplaceAllString(strings.ToLower(title), "-"), "-")
	unique := sessionID[len(sessionID)-uniqueLetters:]
	if name == "" {
		return unique
	}
	return strings.TrimRight(shorten.Bytes(name, titleLetters), "-") + "-" + unique
}

func worktreeHomeFor(roots []string, repository string) (string, error) {
	outermost := ""
	for _, root := range roots {
		if contains(root, repository) && (outermost == "" || len(root) < len(outermost)) {
			outermost = root
		}
	}
	if outermost == "" {
		return "", errRepositoryAway
	}
	home := filepath.Join(outermost, worktreeHome)
	switch err := os.Mkdir(home, 0o750); {
	case err == nil:
		if err := os.WriteFile(filepath.Join(home, ignoreFile), []byte(ignoreAll), 0o600); err != nil {
			return "", fmt.Errorf("keep worktrees out of a repository: %w", err)
		}
	case !errors.Is(err, fs.ErrExist):
		return "", fmt.Errorf("make a folder for worktrees: %w", err)
	}
	resolved, err := node.RealDirectory(home)
	if err != nil || !contains(outermost, resolved) {
		return "", nodelink.Errorf(nodelink.CodeForbidden, "the folder for worktrees leads outside the folders where agents may work")
	}
	return resolved, nil
}

func (e *Executor) branches(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentBranchesAsk
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the folder is not valid")
	}
	ctx, cancel := within(ctx, searchPatience)
	defer cancel()
	_, _ = e.openFolders()
	directory, err := allowedDirectory(e.allowed(), asked.Directory)
	if err != nil {
		return nil, err
	}
	program, err := e.git(ctx)
	if err != nil {
		return nodelink.AgentBranches{Obstacle: obstacleOf(err)}, nil
	}
	place, err := program.Locate(ctx, directory)
	if err != nil {
		return nodelink.AgentBranches{Obstacle: obstacleOf(err)}, nil
	}
	if !isAllowed(e.allowed(), place.Top) {
		return nodelink.AgentBranches{Obstacle: nodelink.ObstacleAbove}, nil
	}
	found, err := program.Branches(ctx, directory)
	if err != nil {
		return nodelink.AgentBranches{Obstacle: obstacleOf(err)}, nil
	}
	if len(found) == 0 {
		return nodelink.AgentBranches{Obstacle: nodelink.ObstacleNoCommit}, nil
	}
	answer := nodelink.AgentBranches{}
	for _, branch := range found {
		answer.Branches = append(answer.Branches, nodelink.AgentBranch{Name: branch.Name, Current: branch.Current, ChangedAt: branch.Changed})
	}
	return answer, nil
}

func (e *Executor) removeWorktree(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentWorktreeRemoval
	if err := json.Unmarshal(body, &asked); err != nil || !isPlainID(asked.SessionID) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the session is not valid")
	}
	if !asked.Look && e.isAtWork(asked.SessionID) {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the agent still runs")
	}
	left, err := e.clearWorktree(ctx, asked)
	if err != nil {
		e.logger.Warn("a worktree was not removed", "session", asked.SessionID, "error", withoutPath(err))
		return nil, nodelink.Errorf(nodelink.CodeInternal, "Git could not remove the worktree")
	}
	return left, nil
}

func (e *Executor) isAtWork(sessionID string) bool {
	running := e.find(sessionID)
	if running == nil {
		return false
	}
	select {
	case <-running.done:
		return false
	default:
		return true
	}
}

func (e *Executor) clearWorktree(ctx context.Context, asked nodelink.AgentWorktreeRemoval) (nodelink.AgentWorktreeLeft, error) {
	ctx, cancel := within(context.WithoutCancel(ctx), removePatience)
	defer cancel()
	release, err := e.worktrees.take(ctx)
	if err != nil {
		return nodelink.AgentWorktreeLeft{}, err
	}
	defer release()
	known, found, err := e.worktrees.load(asked.SessionID)
	if err != nil || !found || known.Removed {
		return nodelink.AgentWorktreeLeft{Removed: err == nil}, err
	}
	program, err := e.git(ctx)
	if err != nil {
		return nodelink.AgentWorktreeLeft{}, err
	}
	left, err := program.LookAtWorktree(ctx, e.worktrees.workFolder(), known.Worktree)
	if err != nil {
		return nodelink.AgentWorktreeLeft{}, err
	}
	answer := nodelink.AgentWorktreeLeft{
		Files: left.Files, Commits: left.Loose,
		Ignored: left.Ignored, IgnoredCount: left.IgnoredCount,
	}
	if asked.Look || !left.IsClean() && !asked.Force {
		return answer, nil
	}
	if err := program.RemoveWorktree(ctx, known.Worktree, left.Commits == 0); err != nil {
		return nodelink.AgentWorktreeLeft{}, err
	}
	known.Removed, answer.Removed = true, true
	return answer, e.worktrees.save(asked.SessionID, known)
}

func (e *Executor) isWorkedIn(folder string) bool {
	return slices.ContainsFunc(e.running(), func(open *session) bool {
		return e.isAtWork(open.id) && contains(folder, open.directory)
	})
}

func (e *Executor) leaveWorktree(ctx context.Context, sessionID string) error {
	known, found, err := e.worktrees.load(sessionID)
	if err != nil || !found {
		return err
	}
	if e.isWorkedIn(known.Path) {
		e.logger.Info("a worktree stays while another agent works in it", "session", sessionID)
		return nil
	}
	left, err := e.clearWorktree(ctx, nodelink.AgentWorktreeRemoval{SessionID: sessionID})
	if err != nil {
		return fmt.Errorf("remove the worktree of a session: %w", withoutPath(err))
	}
	if !left.Removed {
		e.logger.Info("a worktree with changes stays after its session", "session", sessionID)
	}
	return e.worktrees.drop(sessionID)
}
