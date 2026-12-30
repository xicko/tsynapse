package explorer

import (
	"context"
	"crypto/rand"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	jobDelete  = "delete"
	jobMeasure = "measure"
	jobCopy    = "copy"
	jobMove    = "move"
	jobTrash   = "trash"
	jobZip     = "zip"
	jobUnzip   = "unzip"

	jobWaiting = "waiting"
	jobRunning = "running"
	jobDone    = "done"
	jobFailed  = "failed"
	jobStopped = "stopped"

	jobsAtOnce   = 2
	mostWaiting  = 100
	mostProblems = 20
	mostNames    = 3
	keptJobs     = 24 * time.Hour
	lookForOld   = time.Hour
	saveEvery    = 2 * time.Second
	tellEvery    = time.Second
	tellPatience = 10 * time.Second
	lastPatience = 5 * time.Second
)

type job struct {
	record

	items     []chosen
	current   string
	question  *nodelink.ExplorerQuestion
	reply     chan nodelink.ExplorerAnswer
	savedAt   time.Time
	awaySince time.Time
	isAway    bool
	isActive  bool
	isOver    bool
	cancel    context.CancelFunc
}

type jobs struct {
	store  *store
	logger *slog.Logger
	hurry  chan struct{}
	news   chan struct{}
	pauses pauses
	piece  int64
	tidy   func(ctx context.Context, left record)

	mutex   sync.Mutex
	all     map[string]*job
	changed map[string]struct{}
	running sync.WaitGroup
}

func openJobs(folder string, logger *slog.Logger) (*jobs, error) {
	kept, err := openStore(folder)
	if err != nil {
		return nil, err
	}
	known, err := kept.load()
	if err != nil {
		return nil, err
	}
	return &jobs{store: kept, logger: logger, hurry: make(chan struct{}, 1), news: make(chan struct{}, 1), pauses: usualPauses, piece: usualPiece, tidy: func(context.Context, record) {}, all: known, changed: map[string]struct{}{}}, nil
}

func (j *jobs) add(wanted nodelink.ExplorerNewJob, items []chosen, host *nodelink.ExplorerHost) (nodelink.ExplorerJob, error) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	waiting := 0
	for _, known := range j.all {
		if known.Key == wanted.Key {
			return known.told(), nil
		}
		if known.State == jobWaiting {
			waiting++
		}
	}
	if waiting >= mostWaiting {
		return nodelink.ExplorerJob{}, errTooMuchWork
	}
	id := rand.Text()
	if host != nil {
		id = host.Guest.ID
	}
	if j.all[id] != nil {
		return nodelink.ExplorerJob{}, errInvalid
	}
	made := &job{
		record: record{ID: id, Host: host, Key: wanted.Key, Kind: wanted.Kind, State: jobWaiting, Names: firstNames(items), ItemCount: len(items), To: wanted.To, Name: wanted.Name, WhenThere: wanted.WhenThere, StartedAt: time.Now().UTC()},
		items:  items,
	}
	if err := j.store.keep(made); err != nil && (made.Kind != jobDelete || !isFull(err)) {
		return nodelink.ExplorerJob{}, err
	}
	j.all[made.ID] = made
	j.note(made)
	poke.Send(j.hurry)
	return made.told(), nil
}

func (j *jobs) undo(id string) (nodelink.ExplorerJob, error) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	known := j.all[id]
	if known == nil {
		return nodelink.ExplorerJob{}, errNoJob
	}
	for _, one := range j.all {
		if one.Undoes == id {
			return one.told(), nil
		}
	}
	if !known.isOver {
		return nodelink.ExplorerJob{}, errNotOver
	}
	if !known.CanUndo {
		return nodelink.ExplorerJob{}, errNoUndo
	}
	made := &job{record: record{ID: rand.Text(), Undoes: id, Kind: jobMove, State: jobWaiting, Names: known.Names, ItemCount: known.ItemCount, StartedAt: time.Now().UTC()}}
	if err := j.store.keep(made); err != nil {
		return nodelink.ExplorerJob{}, err
	}
	j.all[made.ID] = made
	known.CanUndo = false
	j.save(known)
	j.note(known)
	j.note(made)
	poke.Send(j.hurry)
	return made.told(), nil
}

func (j *jobs) mayBegin(one *job) bool {
	undone := j.all[one.Undoes]
	return !one.isOver && !one.isActive && (undone == nil || !undone.isActive)
}

func (j *jobs) isNeeded(id string) bool {
	for _, one := range j.all {
		if one.Undoes == id && (one.isActive || !one.isOver) {
			return true
		}
	}
	return false
}

func (j *jobs) known(key string) (nodelink.ExplorerJob, bool) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	for _, one := range j.all {
		if one.Key == key {
			return one.told(), true
		}
	}
	return nodelink.ExplorerJob{}, false
}

func (j *jobs) list() nodelink.ExplorerJobs {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	told := nodelink.ExplorerJobs{Items: []nodelink.ExplorerJob{}}
	newest := func(one, other *job) int { return other.StartedAt.Compare(one.StartedAt) }
	for _, one := range slices.SortedFunc(maps.Values(j.all), newest) {
		told.Items = append(told.Items, one.told())
	}
	return told
}

func (j *jobs) stop(id string) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	known, isKnown := j.all[id]
	if !isKnown {
		return errNoJob
	}
	j.end(known, jobStopped)
	return nil
}

func (j *jobs) stopAll() {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	for _, one := range j.all {
		j.end(one, jobStopped)
	}
}

func (j *jobs) end(one *job, state string) {
	if one.isOver {
		return
	}
	now := time.Now().UTC()
	one.State, one.EndedAt, one.current, one.question, one.reply, one.isAway, one.isOver = state, &now, "", nil, nil, false, true
	if one.cancel != nil {
		one.cancel()
	}
	j.save(one)
	j.note(one)
}

func (j *jobs) save(one *job) {
	one.savedAt = time.Now()
	if err := j.store.save(one.record); err != nil {
		j.logger.Warn("the state of a job with files is not stored", "reason", err)
	}
}

func (j *jobs) note(one *job) {
	j.changed[one.ID] = struct{}{}
	poke.Send(j.news)
}

func (j *job) rests() bool { return j.question != nil || j.isAway }

func (j *jobs) isBusy() bool {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	for _, one := range j.all {
		if !one.isOver && one.question == nil && (!one.isAway || clock.AwakeSince(one.awaySince) < j.pauses.server) {
			return true
		}
	}
	return false
}

func (j *jobs) run(ctx context.Context, work func(at *worker)) {
	defer j.wait()
	old := time.NewTicker(lookForOld)
	defer old.Stop()
	for {
		j.forgetOld(ctx)
		for next := j.next(ctx); next != nil; next = j.next(ctx) {
			j.running.Go(func() {
				defer poke.Send(j.hurry)
				defer next.leave()
				work(next)
			})
		}
		select {
		case <-ctx.Done():
			return
		case <-j.hurry:
		case <-old.C:
		}
	}
}

func (j *jobs) next(ctx context.Context) *worker {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	active := 0
	var first *job
	for _, one := range j.all {
		if one.isActive && !one.rests() {
			active++
		}
		if j.mayBegin(one) && (first == nil || one.StartedAt.Before(first.StartedAt)) {
			first = one
		}
	}
	if active >= jobsAtOnce || first == nil || ctx.Err() != nil {
		return nil
	}
	ctx, first.cancel = context.WithCancel(ctx)
	first.isActive = true
	first.State = jobRunning
	j.note(first)
	again := first.Began
	first.Began = true
	j.save(first)
	return &worker{ctx: ctx, jobs: j, job: first, isAgain: again, done: map[string]step{}, brought: map[string]string{}, apart: map[string]bool{}}
}

func (j *jobs) lookAgain() { poke.Send(j.hurry) }

func (j *jobs) forgetOld(ctx context.Context) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	for id, one := range j.all {
		if one.isOver && !one.isActive && clock.Since(*one.EndedAt) > keptJobs && !j.isNeeded(id) {
			delete(j.all, id)
			j.store.forget(id)
			if one.Half != nil || one.Host != nil {
				j.running.Go(func() { j.tidy(ctx, one.record) })
			}
		}
	}
}

func (j *jobs) tell(ctx context.Context, hub node.Caller) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-j.news:
		}
		j.mutex.Lock()
		changed := j.changed
		j.changed = map[string]struct{}{}
		j.mutex.Unlock()
		for id := range changed {
			calling, cancel := context.WithTimeout(ctx, tellPatience)
			err := hub.Call(calling, nodelink.MethodExplorerJobChanged, nodelink.ExplorerJobID{ID: id}, nil)
			cancel()
			if err != nil {
				j.logger.Debug("the hub did not hear of a job with files", "reason", err)
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(tellEvery):
		}
	}
}

func (j *jobs) wait() {
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		j.running.Wait()
	}()
	select {
	case <-ended:
	case <-time.After(lastPatience):
		j.logger.Warn("a job with files does not end, its disk hangs")
	}
}
