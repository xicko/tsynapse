package explorer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const deepest = 200

type worker struct {
	computer

	book     *book
	wayTo    func(host nodelink.ExplorerHost) *way
	shown    *shownArchives
	sources  map[string]int64
	ctx      context.Context
	jobs     *jobs
	job      *job
	items    []chosen
	isAgain  bool
	isSilent bool
	obstacle error
	isFull   bool
	isCut    bool
	isBroken bool
	away     absence
	steps    *os.File
	done     map[string]step
	brought  map[string]string
	apart    map[string]bool
	closed   []string
	ours     fs.FileInfo
}

type errand struct {
	file         func(at stop, details fs.FileInfo) error
	entered      func(at stop, details fs.FileInfo) error
	after        func(folder shelf, name string) error
	staysOnADisk bool
}

type stop struct {
	folder shelf
	name   string
	path   string
	real   string
	place  string
	disk   uint64
	depth  int
}

func (s stop) key() string {
	return s.place + "\n" + s.path
}

func (w *worker) leave() {
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	if w.steps != nil {
		_ = w.steps.Close()
	}
	w.job.isActive = false
	w.job.cancel()
	w.jobs.save(w.job)
	w.jobs.note(w.job)
}

func (w *worker) finish() {
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	if w.ctx.Err() != nil {
		return
	}
	state := jobDone
	if w.isFull || w.isCut || w.isBroken || w.job.ProblemCount > 0 && w.job.DoneFiles == 0 {
		state = jobFailed
	}
	w.jobs.end(w.job, state)
}

func (w *worker) change(apply func(told *job)) {
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	apply(w.job)
	if w.job.isOver {
		w.job.current = ""
		return
	}
	w.jobs.note(w.job)
	if clock.AwakeSince(w.job.savedAt) >= saveEvery {
		w.jobs.save(w.job)
	}
}

func (w *worker) count(files, bytes int64) {
	w.change(func(told *job) {
		if len(w.done) == 0 || w.moves() {
			files += told.DoneFiles
			bytes += told.DoneBytes
		}
		told.Files, told.Bytes = &files, &bytes
	})
}

func (w *worker) did(name string, files, bytes int64) {
	w.change(func(told *job) {
		told.DoneFiles += files
		told.DoneBytes += bytes
		told.current = nodelink.ShownExplorerName(name)
	})
}

func (w *worker) fail(at string, err error) {
	if w.isSilent && (errors.Is(err, errOwnFolder) || errors.Is(err, errOtherDisk)) {
		w.obstacle = err
	}
	isFirstCut := stateOf(err) != "" && !w.isCut
	w.isCut = w.isCut || isFirstCut
	if w.isSilent && !isFirstCut || w.ctx.Err() != nil {
		return
	}
	w.isFull = w.isFull || isFull(err) || nodelink.HasCode(err, nodelink.CodeExplorerFull)
	var known *nodelink.Error
	if !errors.As(explained(err), &known) {
		return
	}
	w.change(func(told *job) {
		told.ProblemCount++
		if len(told.Problems) < mostProblems {
			told.Problems = append(told.Problems, nodelink.ExplorerProblem{Path: at, Code: known.Code, Reason: known.Message})
		}
	})
}

func (w *worker) begin(here computer, known *book, shown *shownArchives) {
	w.computer, w.book, w.shown, w.sources = here, known, shown, map[string]int64{}
	w.closed = here.guarded()
	w.ours, _ = os.Stat(here.own)
	w.items = w.withoutTwinItems()
}

func (w *worker) all(do errand) {
	for _, item := range w.items {
		if w.mustStop() {
			return
		}
		if at, isThere := w.open(item, do.after != nil); isThere {
			w.visit(at, do)
			_ = at.folder.Close()
		}
	}
}

func (w *worker) mustStop() bool {
	return w.ctx.Err() != nil || w.isCut || w.isBroken
}

func (w *worker) open(item chosen, goesAway bool) (at stop, isThere bool) {
	if !goesAway {
		if at, isIn, err := w.openPacked(item); err != nil {
			w.fail(item.Path, err)
			return stop{}, false
		} else if isIn {
			return at, true
		}
	}
	if isServer(item.PlaceID) {
		folder, name, err := w.openFar(item, goesAway)
		if err != nil {
			w.fail(item.Path, err)
			return stop{}, false
		}
		if _, err := folder.Lstat(name); err != nil {
			if !w.isAgain || !errors.Is(err, fs.ErrNotExist) {
				w.fail(item.Path, err)
			}
			return stop{}, false
		}
		return stop{folder: folder, name: name, path: item.Path, real: folder.At(name), place: item.PlaceID}, true
	}
	real, found, isThere := w.find(item, goesAway)
	if !isThere {
		return stop{}, false
	}
	folder, err := w.openDisk(filepath.Dir(real))
	if err != nil {
		w.fail(item.Path, err)
		return stop{}, false
	}
	around, err := folder.Root.Stat(".")
	if err == nil {
		var now fs.FileInfo
		if now, err = folder.Lstat(filepath.Base(real)); err != nil || !os.SameFile(now, found) {
			err = errMoved
		}
	}
	if err != nil {
		w.fail(item.Path, err)
		_ = folder.Close()
		return stop{}, false
	}
	return stop{folder: folder, name: filepath.Base(real), path: item.Path, real: real, place: item.PlaceID, disk: diskOf(around)}, true
}

func (w *worker) find(item chosen, goesAway bool) (real string, details fs.FileInfo, isThere bool) {
	real, details, err := w.meet(item, goesAway)
	if err == nil {
		return real, details, true
	}
	if !w.isAgain || real == "" || !errors.Is(err, fs.ErrNotExist) {
		w.fail(item.Path, err)
	}
	return "", nil, false
}

func (w *worker) meet(item chosen, goesAway bool) (real string, details fs.FileInfo, err error) {
	at, full, err := w.locate(w.ctx, item.ExplorerSpot)
	if err == nil {
		real, err = w.reach(at, full)
	}
	if err != nil {
		return "", nil, err
	}
	if goesAway && holds(real, []string{w.home}) {
		return "", nil, errHoldsHome
	}
	if details, err = os.Lstat(real); err != nil {
		return real, nil, err
	}
	if item.isAnother(madeAt(real, details)) {
		return "", nil, errMoved
	}
	return real, details, nil
}

func (w *worker) visit(at stop, do errand) (isWhole bool) {
	if w.mustStop() {
		return false
	}
	details, err := at.folder.Lstat(at.name)
	if err == nil && isOurs(at.name) {
		err = errOwnFolder
	}
	if err == nil && !details.IsDir() {
		err = do.file(at, details)
	}
	if err != nil {
		w.fail(at.path, err)
		return false
	}
	if !details.IsDir() {
		return true
	}
	if do.staysOnADisk && diskOf(details) != at.disk {
		w.fail(at.path, errOtherDisk)
		return false
	}
	if !w.visitFolder(at, details, do) {
		return false
	}
	if do.after == nil {
		return true
	}
	if err := do.after(at.folder, at.name); err != nil {
		w.fail(at.path, err)
		return false
	}
	return true
}

func (w *worker) visitFolder(at stop, details fs.FileInfo, do errand) (isWhole bool) {
	inside, err := w.enter(at, details)
	if err != nil {
		w.fail(at.path, err)
		return false
	}
	defer func() { _ = inside.Close() }()
	if do.staysOnADisk && inside.IsMounted() {
		w.fail(at.path, errOtherDisk)
		return false
	}
	if do.entered != nil {
		if err := do.entered(at, details); err != nil {
			w.fail(at.path, err)
			return false
		}
	}
	names, err := inside.Names()
	if err != nil {
		w.fail(at.path, err)
		return false
	}
	isWhole = true
	for _, name := range names {
		next := stop{folder: inside, name: name, path: path.Join(at.path, nodelink.ShownExplorerName(name)), real: inside.At(name), disk: diskOf(details), depth: at.depth + 1}
		if !w.visit(next, do) {
			isWhole = false
		}
	}
	return isWhole
}

func (w *worker) enter(at stop, details fs.FileInfo) (shelf, error) {
	if at.depth >= deepest {
		return nil, errTooDeep
	}
	return at.folder.Enter(at.name, details)
}
