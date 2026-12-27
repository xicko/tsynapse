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
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	trackedFolder  = "changes"
	recordName     = "begun.json"
	arrivingRecord = "begun.arriving"
	trackedAtMost  = 200
	comparedAtOnce = 2

	beginPatience   = 8 * time.Second
	comparePatience = 15 * time.Second
)

var errNotTracked = errors.New("the beginning of the session is not known")

type record struct {
	Obstacle string       `json:"obstacle,omitempty"`
	Baseline git.Baseline `json:"baseline"`
}

type tracker struct {
	state    *os.Root
	base     string
	program  func(ctx context.Context) (git.Program, error)
	patience time.Duration
	limits   turnLimits
	logger   *slog.Logger
	lanes    chan struct{}

	background context.Context
	cancel     context.CancelFunc
	group      sync.WaitGroup

	mutex  sync.Mutex
	held   map[string]chan struct{}
	noting map[string]chan struct{}
	paces  map[string]pace
	others map[string]others
	closed bool
}

func openTracker(state *os.Root, directory string, program func(ctx context.Context) (git.Program, error), patience time.Duration, limits turnLimits, logger *slog.Logger) (*tracker, error) {
	if err := state.MkdirAll(trackedFolder, 0o700); err != nil {
		return nil, fmt.Errorf("create the folder for changes: %w", err)
	}
	base, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, fmt.Errorf("find the folder for changes: %w", err)
	}
	background, cancel := context.WithCancel(context.Background())
	return &tracker{
		state: state, base: base, program: program, patience: patience, limits: limits, logger: logger,
		lanes: make(chan struct{}, comparedAtOnce), background: background, cancel: cancel,
		held: map[string]chan struct{}{}, noting: map[string]chan struct{}{}, paces: map[string]pace{}, others: map[string]others{},
	}, nil
}

func (t *tracker) folderOf(sessionID string) string {
	return filepath.Join(t.base, trackedFolder, sessionID)
}

func enter(ctx context.Context, lane chan struct{}) error {
	select {
	case lane <- struct{}{}:
		return nil
	default:
	}
	select {
	case lane <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t *tracker) hold(ctx context.Context, sessionID string) (release func(), err error) {
	t.mutex.Lock()
	lock := t.held[sessionID]
	if lock == nil {
		lock = make(chan struct{}, 1)
		t.held[sessionID] = lock
	}
	t.mutex.Unlock()
	if err := enter(ctx, lock); err != nil {
		return nil, err
	}
	if err := enter(ctx, t.lanes); err != nil {
		<-lock
		return nil, err
	}
	return func() { <-t.lanes; <-lock }, nil
}

func (t *tracker) begin(ctx context.Context, sessionID, folder string) {
	if !isPlainID(sessionID) {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, t.patience)
	defer cancel()
	release, err := t.hold(ctx, sessionID)
	if err != nil {
		return
	}
	defer release()
	known, err := t.load(sessionID)
	if err == nil && (known.Obstacle == "" || known.Obstacle == nodelink.ObstacleSlow) {
		return
	}
	begun := record{}
	begun.Baseline, err = t.capture(ctx, sessionID, folder)
	if err != nil {
		begun.Obstacle = obstacleOf(err)
		if begun.Obstacle != nodelink.ObstacleNoRepository {
			t.logger.Warn("the changes of a session cannot be shown", "session", sessionID, "reason", begun.Obstacle, "error", withoutPath(err))
		}
	}
	if err := t.save(sessionID, begun); err != nil {
		t.logger.Warn("the beginning of a session is not kept", "session", sessionID, "error", withoutPath(err))
	} else if begun.Obstacle == "" {
		if err := t.firstSnapshot(sessionID, begun.Baseline); err != nil {
			t.logger.Warn("the turns of a session are not kept apart", "session", sessionID, "error", withoutPath(err))
		}
	}
	t.tidy(sessionID)
}

func (t *tracker) capture(ctx context.Context, sessionID, folder string) (git.Baseline, error) {
	t.forgetOthers(sessionID)
	if err := t.state.RemoveAll(path.Join(trackedFolder, sessionID)); err != nil {
		return git.Baseline{}, err
	}
	program, err := t.program(ctx)
	if err != nil {
		return git.Baseline{}, err
	}
	return program.Begin(ctx, t.folderOf(sessionID), folder)
}

func obstacleOf(err error) string {
	switch {
	case errors.Is(err, errNotInstalled):
		return nodelink.ObstacleNoGit
	case errors.Is(err, git.ErrNoRepository):
		return nodelink.ObstacleNoRepository
	case errors.Is(err, git.ErrIgnored):
		return nodelink.ObstacleIgnored
	case errors.Is(err, context.DeadlineExceeded):
		return nodelink.ObstacleSlow
	case errors.Is(err, errNotTracked):
		return nodelink.ObstacleNotBegun
	default:
		return nodelink.ObstacleUnreadable
	}
}

func (t *tracker) load(sessionID string) (record, error) {
	content, err := t.state.ReadFile(path.Join(trackedFolder, sessionID, recordName))
	if errors.Is(err, fs.ErrNotExist) {
		return record{}, errNotTracked
	}
	if err != nil {
		return record{}, fmt.Errorf("read the beginning of a session: %w", err)
	}
	var known record
	if err := json.Unmarshal(content, &known); err != nil {
		return record{}, fmt.Errorf("read the beginning of a session: %w", err)
	}
	return known, nil
}

func (t *tracker) save(sessionID string, begun record) error {
	content, err := json.Marshal(begun)
	if err != nil {
		return fmt.Errorf("write the beginning of a session: %w", err)
	}
	folder := path.Join(trackedFolder, sessionID)
	if begun.Obstacle != "" {
		if err := t.state.RemoveAll(folder); err != nil {
			return err
		}
	}
	if err := t.state.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	if err := t.state.WriteFile(path.Join(folder, arrivingRecord), content, 0o600); err != nil {
		return err
	}
	return t.state.Rename(path.Join(folder, arrivingRecord), path.Join(folder, recordName))
}

func (t *tracker) tidy(current string) {
	type entry struct {
		sessionID string
		begun     time.Time
	}
	var kept []entry
	for _, sessionID := range t.tracked() {
		details, err := t.state.Stat(path.Join(trackedFolder, sessionID, recordName))
		if err == nil && sessionID != current {
			kept = append(kept, entry{sessionID: sessionID, begun: details.ModTime()})
		}
	}
	if len(kept) < trackedAtMost {
		return
	}
	slices.SortFunc(kept, func(one, other entry) int { return other.begun.Compare(one.begun) })
	for _, old := range kept[trackedAtMost-1:] {
		if err := t.state.RemoveAll(path.Join(trackedFolder, old.sessionID)); err != nil {
			t.logger.Warn("the beginning of an old session stays", "session", old.sessionID, "error", withoutPath(err))
		}
	}
}

func (t *tracker) tracked() []string {
	entries, err := fs.ReadDir(t.state.FS(), trackedFolder)
	if err != nil {
		t.logger.Warn("list the sessions with changes", "error", withoutPath(err))
	}
	var sessions []string
	for _, entry := range entries {
		if entry.IsDir() && isPlainID(entry.Name()) && len(sessions) < foldersAtMost {
			sessions = append(sessions, entry.Name())
		}
	}
	return sessions
}

func (t *tracker) forget(ctx context.Context, sessionID string) error {
	if !isPlainID(sessionID) {
		return nodelink.Errorf(nodelink.CodeInvalid, "the session id is not valid")
	}
	release, err := t.hold(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	if err := t.state.RemoveAll(path.Join(trackedFolder, sessionID)); err != nil {
		return fmt.Errorf("remove the beginning of a session: %w", withoutPath(err))
	}
	t.mutex.Lock()
	defer t.mutex.Unlock()
	delete(t.held, sessionID)
	delete(t.paces, sessionID)
	delete(t.others, sessionID)
	return nil
}
