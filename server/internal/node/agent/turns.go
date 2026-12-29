package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync/atomic"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	turnsName       = "turns.json"
	arrivingTurns   = "turns.arriving"
	turnsAtMost     = 50
	turnPromptLimit = 160
	turnsStored     = 64 << 20

	snapshotPatience = 10 * time.Second
	prunePatience    = 30 * time.Second
	closePatience    = 2 * time.Second
	snapshotShare    = 20
)

var usualTurnLimits = turnLimits{prompt: time.Second, snapshot: 500 * time.Millisecond}

var errNoTurn = nodelink.Errorf(nodelink.CodeNotFound, "this turn is no longer known")

type turn struct {
	Number    int64         `json:"number"`
	Last      int64         `json:"last,omitempty"`
	TakesBack int64         `json:"takesBack,omitempty"`
	Message   string        `json:"message,omitempty"`
	Prompt    string        `json:"prompt,omitempty"`
	Began     time.Time     `json:"began"`
	Ended     time.Time     `json:"ended,omitzero"`
	From      git.Snapshot  `json:"from"`
	To        *git.Snapshot `json:"to,omitempty"`
	Files     int64         `json:"files,omitempty"`
	Added     int64         `json:"added,omitempty"`
	Removed   int64         `json:"removed,omitempty"`

	TakesBackLast int64 `json:"takesBackLast,omitempty"`
	Rewinds       bool  `json:"rewinds,omitempty"`
	Looked        bool  `json:"looked,omitempty"`
}

func (t turn) wasLookedAt() bool {
	return t.Looked && t.To != nil
}

func (t turn) last() int64 {
	return max(t.Number, t.Last)
}

type turnRecord struct {
	Stored int64        `json:"stored"`
	Latest git.Snapshot `json:"latest"`
	Turns  []turn       `json:"turns,omitempty"`
}

type pace struct {
	finished time.Time
	took     time.Duration
}

type turnLimits struct {
	prompt   time.Duration
	snapshot time.Duration
}

func (e *Executor) LooksAtTurnsWithin(patience time.Duration) {
	e.turnLimits = turnLimits{prompt: patience, snapshot: patience}
}

func (t *tracker) isResting(last pace) bool {
	return last.took > t.limits.snapshot && clock.Since(last.finished) < snapshotShare*last.took
}

type notes struct {
	tracker   *tracker
	sessionID string
	program   git.Program
	baseline  git.Baseline
	turnRecord
}

func headlineOf(text string) string {
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line != "" {
			return shorten.Bytes(visible(line), turnPromptLimit)
		}
	}
	return ""
}

func (t *tracker) turnBegins(sessionID string, said prompt, waits bool) {
	begun := turn{Prompt: headlineOf(said.text), Message: said.id, Began: time.Now().UTC()}
	isReleased := &atomic.Bool{}
	isReleased.Store(!waits)
	noted := t.inOrder(sessionID, func(ctx context.Context, n *notes) { n.begin(ctx, begun, isReleased) })
	if !waits {
		return
	}
	patience := time.NewTimer(t.limits.prompt)
	defer patience.Stop()
	select {
	case <-noted:
	case <-patience.C:
		isReleased.Store(true)
	}
}

func (t *tracker) turnEnds(sessionID string) {
	ended := time.Now().UTC()
	t.inOrder(sessionID, func(ctx context.Context, n *notes) { n.end(ctx, ended) })
}

func (t *tracker) inOrder(sessionID string, work func(ctx context.Context, n *notes)) <-chan struct{} {
	done := make(chan struct{})
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.closed {
		close(done)
		return done
	}
	previous := t.noting[sessionID]
	t.noting[sessionID] = done
	t.group.Go(func() {
		defer close(done)
		if previous != nil {
			<-previous
		}
		if err := t.note(sessionID, work); err != nil {
			t.logger.Warn("a turn of a session is not kept apart", "session", sessionID, "error", withoutPath(err))
		}
		t.mutex.Lock()
		defer t.mutex.Unlock()
		if t.noting[sessionID] == done {
			delete(t.noting, sessionID)
		}
	})
	return done
}

func (t *tracker) untilNoted(ctx context.Context, sessionID string) error {
	t.mutex.Lock()
	noted := t.noting[sessionID]
	t.mutex.Unlock()
	if noted == nil {
		return nil
	}
	select {
	case <-noted:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t *tracker) note(sessionID string, work func(ctx context.Context, n *notes)) error {
	release, err := t.hold(t.background, sessionID)
	if err != nil {
		return err
	}
	defer release()
	ctx, cancel := within(t.background, max(snapshotPatience, t.limits.prompt))
	defer cancel()
	known, err := t.load(sessionID)
	if errors.Is(err, errNotTracked) || known.Obstacle != "" {
		return nil
	}
	if err != nil {
		return err
	}
	kept, err := t.turnsOf(sessionID)
	if err != nil {
		return err
	}
	program, err := t.program(ctx)
	if err != nil {
		return err
	}
	noted := &notes{tracker: t, sessionID: sessionID, program: program, baseline: known.Baseline, turnRecord: kept}
	work(ctx, noted)
	noted.tidy()
	return t.keepTurns(sessionID, noted.turnRecord)
}

func (n *notes) snapshot(ctx context.Context) *git.Snapshot {
	began := time.Now()
	taken, err := n.program.Snapshot(ctx, n.tracker.folderOf(n.sessionID), n.baseline)
	n.tracker.setPace(n.sessionID, pace{finished: time.Now(), took: clock.AwakeSince(began)})
	if err != nil {
		n.tracker.logger.Warn("the state of a folder at a turn is not kept", "session", n.sessionID, "error", withoutPath(err))
		return nil
	}
	n.Latest = taken
	return &taken
}

func (n *notes) begin(ctx context.Context, begun turn, isReleased *atomic.Bool) {
	var last *turn
	number := int64(1)
	if len(n.Turns) > 0 {
		last = &n.Turns[len(n.Turns)-1]
		number = last.last() + 1
	}
	isOpen := last != nil && last.To == nil
	from := n.Latest
	pace := n.tracker.paceOf(n.sessionID)
	isTooLate := from.Tree != "" && !isOpen && (isReleased.Load() || pace.took > n.tracker.limits.prompt)
	var now *git.Snapshot
	if !isTooLate && !n.tracker.isResting(pace) {
		now = n.snapshot(ctx)
	}
	begun.Looked = now != nil && !isReleased.Load()
	if isOpen {
		last.Looked = false
	}
	switch {
	case isOpen && now == nil:
		last.Last, last.Ended = number, time.Time{}
		return
	case isOpen:
		n.close(ctx, last, *now)
		from = *now
	case now != nil && (begun.Looked || from.Tree == ""):
		from = *now
	case from.Tree == "":
		from = n.baseline.Snapshot()
	}
	if isOpen && last.Ended.IsZero() {
		last.Ended = begun.Began
	}
	begun.Number, begun.From = number, from
	n.Turns = append(n.Turns, begun)
}

func (n *notes) end(ctx context.Context, ended time.Time) {
	if len(n.Turns) == 0 {
		return
	}
	last := &n.Turns[len(n.Turns)-1]
	if last.To != nil {
		return
	}
	last.Ended = ended
	if n.tracker.isResting(n.tracker.paceOf(n.sessionID)) {
		return
	}
	if now := n.snapshot(ctx); now != nil {
		last.Looked = last.Looked && clock.Since(ended) <= n.tracker.limits.prompt
		n.close(ctx, last, *now)
	}
}

func (n *notes) close(ctx context.Context, open *turn, now git.Snapshot) {
	open.To = &now
	from, _ := n.tracker.apart(ctx, n.program, n.sessionID, n.baseline, open.From, now)
	found, err := n.program.Between(ctx, n.tracker.folderOf(n.sessionID), n.baseline, from, now)
	if err != nil {
		n.tracker.logger.Warn("the changes of a turn are not counted", "session", n.sessionID, "error", withoutPath(err))
		return
	}
	open.Files = int64(len(found.Files))
	for _, file := range found.Files {
		open.Added += file.Added
		open.Removed += file.Removed
	}
}

func (n *notes) tidy() {
	n.Turns = n.Turns[max(0, len(n.Turns)-turnsAtMost):]
	folder := n.tracker.folderOf(n.sessionID)
	stored, err := git.Stored(folder)
	if err != nil {
		n.tracker.logger.Warn("the states of a folder are not measured", "session", n.sessionID, "error", withoutPath(err))
		return
	}
	if n.Stored == 0 {
		n.Stored = max(stored, 1)
	}
	if stored-n.Stored <= turnsStored {
		return
	}
	ctx, cancel := within(n.tracker.background, prunePatience)
	defer cancel()
	for {
		if err := n.program.Prune(ctx, folder, n.baseline, n.trees()); err != nil {
			n.tracker.logger.Warn("old states of a folder stay", "session", n.sessionID, "error", withoutPath(err))
			return
		}
		n.tracker.forgetOthers(n.sessionID)
		stored, err := git.Stored(folder)
		if err != nil || stored-n.Stored <= turnsStored*3/4 || len(n.Turns) < 2 {
			return
		}
		n.Turns = n.Turns[(len(n.Turns)+1)/2:]
	}
}

func (n *notes) trees() []string {
	trees := []string{n.Latest.Tree}
	for _, turn := range n.Turns {
		trees = append(trees, turn.From.Tree)
		if turn.To != nil {
			trees = append(trees, turn.To.Tree)
		}
	}
	return trees
}

func (t *tracker) paceOf(sessionID string) pace {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.paces[sessionID]
}

func (t *tracker) setPace(sessionID string, now pace) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.paces[sessionID] = now
}

func (t *tracker) turnsOf(sessionID string) (turnRecord, error) {
	content, err := t.state.ReadFile(path.Join(trackedFolder, sessionID, turnsName))
	if errors.Is(err, fs.ErrNotExist) {
		return turnRecord{}, nil
	}
	if err != nil {
		return turnRecord{}, fmt.Errorf("read the turns of a session: %w", err)
	}
	var kept turnRecord
	if err := json.Unmarshal(content, &kept); err != nil {
		return turnRecord{}, fmt.Errorf("read the turns of a session: %w", err)
	}
	return kept, nil
}

func (t *tracker) keepTurns(sessionID string, kept turnRecord) error {
	content, err := json.Marshal(kept)
	if err != nil {
		return fmt.Errorf("write the turns of a session: %w", err)
	}
	folder := path.Join(trackedFolder, sessionID)
	if err := t.state.WriteFile(path.Join(folder, arrivingTurns), content, 0o600); err != nil {
		return err
	}
	return t.state.Rename(path.Join(folder, arrivingTurns), path.Join(folder, turnsName))
}

func (t *tracker) firstSnapshot(sessionID string, baseline git.Baseline) error {
	stored, err := git.Stored(t.folderOf(sessionID))
	if err != nil {
		return err
	}
	return t.keepTurns(sessionID, turnRecord{Stored: max(stored, 1), Latest: baseline.Snapshot()})
}

func (t *tracker) close() {
	t.mutex.Lock()
	t.closed = true
	t.mutex.Unlock()
	patience := time.AfterFunc(closePatience, t.cancel)
	defer patience.Stop()
	t.group.Wait()
	t.cancel()
}
