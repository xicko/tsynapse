package explorer

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/trash"
)

const (
	stepTrashed = "trashed"
	stepMoved   = "moved"
	stepCopied  = "copied"
	stepMade    = "made"
	stepEntered = "entered"
	stepLeft    = "left"
)

type step struct {
	Trashed *trash.Thrown `json:"trashed,omitempty"`
	Path    string        `json:"path"`
	Files   int64         `json:"files"`
	Bytes   int64         `json:"bytes"`
	Made    time.Time     `json:"made,omitzero"`
}

func (w *worker) remember(done step) {
	w.noteBrought(done)
	content, err := json.Marshal(done)
	if err == nil && w.steps == nil {
		w.steps, err = w.jobs.store.follow(w.job.ID)
	}
	if err == nil {
		_, err = w.steps.WriteString("\n" + string(content) + "\n")
	}
	if err != nil {
		w.jobs.logger.Warn("a step of a job with files is not stored, so it cannot be undone", "reason", err)
		return
	}
	w.change(func(told *job) {
		told.IsFinal = told.IsFinal || done.IsFinal
		told.CanUndo = !told.IsFinal
	})
}

func (w *worker) throwAway() {
	type found struct {
		step

		item chosen
		real string
	}
	all := make([]found, 0, len(w.job.items))
	var files, bytes int64
	for _, item := range w.job.items {
		real, _, isThere := w.find(item, true)
		if !isThere {
			continue
		}
		one := found{item: item, real: real, step: step{Path: item.Path}}
		w.isSilent, w.obstacle = true, nil
		w.one(item, errand{staysOnADisk: true, file: func(_ *os.Root, _ string, details fs.FileInfo) error {
			one.Files++
			one.Bytes += sizeOnDisk(details)
			return nil
		}})
		w.isSilent = false
		if w.ctx.Err() != nil {
			return
		}
		if errors.Is(obstacle, errOwnFolder) {
			obstacle = errHoldsOurs
		}
		if obstacle != nil {
			w.fail(item.Path, obstacle)
			continue
		}
		files, bytes = files+one.Files, bytes+one.Bytes
		all = append(all, one)
	}
	w.count(files, bytes)
	paths := make([]string, len(all))
	about := make(map[string]found, len(all))
	for index, one := range all {
		paths[index], about[one.real] = one.real, one
	}
	isSame := func(path string) error {
		real, _, err := w.meet(about[path].item, true)
		if err == nil && real != path {
			err = errMoved
		}
		return err
	}
	w.throw(w.ctx, paths, isSame, func(path string, thrown trash.Thrown, err error) {
		one := about[path]
		if err == nil {
			one.Made = bornAt(thrown.Kept)
		}
		if err == nil && one.item.isAnother(one.Made) && trash.Back(thrown) == nil {
			err = errMoved
		}
		if err != nil {
			w.fail(one.Path, err)
			return
		}
		one.Trashed = &thrown
		w.remember(one.step)
		w.did(filepath.Base(path), one.Files, one.Bytes)
	})
	if w.steps == nil {
		return
	}
	if err := w.steps.Sync(); err != nil {
		w.jobs.logger.Warn("the steps of a job with files may not outlast a power cut", "reason", err)
	}
}

func (w *worker) undo() {
	steps, err := w.jobs.store.steps(w.job.Undoes)
	if err == nil && len(steps) == 0 {
		err = errNoUndo
	}
	if err != nil {
		w.fail("", err)
		return
	}
	var files, bytes int64
	for _, one := range steps {
		files, bytes = files+one.Files, bytes+one.Bytes
	}
	w.change(func(told *job) { told.DoneFiles, told.DoneBytes, told.Files, told.Bytes = 0, 0, &files, &bytes })
	for _, one := range slices.Backward(steps) {
		if w.ctx.Err() != nil {
			return
		}
		if err := w.bringBack(one); err != nil {
			w.fail(one.Path, err)
			continue
		}
		w.did(filepath.Base(one.Path), one.Files, one.Bytes)
	}
}

func (w *worker) bringBack(one step) error {
	if one.Trashed == nil {
		return errNoUndo
	}
	if w.isAgain && isGone(one.Trashed.Kept) && !isGone(one.Trashed.From) {
		return nil
	}
	if (chosen{Made: one.Made}).isAnother(bornAt(one.Trashed.Kept)) {
		return errNoUndo
	}
	folder, err := filepath.EvalSymlinks(filepath.Dir(one.Trashed.From))
	if err != nil {
		return err
	}
	defer func() { _ = folder.Close() }()
	files, bytes, _ := w.scan(stop{folder: folder, name: filepath.Base(real), path: about.Path, real: real})
	about.Files, about.Bytes = files, bytes
	return w.obstacle
}

func (w *worker) bringBack(one step) error {
	for _, path := range []string{one.From, one.To} {
		if path == "" {
			continue
		}
		folder, err := filepath.EvalSymlinks(filepath.Dir(path))
		if err != nil {
			return err
		}
		if err := w.refuseOwn(folder); err != nil {
			return err
		}
	}
	switch one.Kind {
	case stepTrashed, stepMoved:
		if w.isAgain && isGone(one.To) && !isGone(one.From) {
			return nil
		}
		return trash.Back(trash.Thrown{From: one.From, Kept: one.To, Note: one.Note})
	case stepLeft:
		if err := os.Mkdir(one.From, one.Mode|storeMode); err != nil && (!w.isAgain || !errors.Is(err, fs.ErrExist)) {
			return err
		}
		return nil
	case stepCopied, stepMade:
		return w.takeBack(one)
	default:
		return nil
	}
}

func (w *worker) takeBack(one step) error {
	folder, err := os.OpenRoot(filepath.Dir(one.To))
	if err != nil {
		return err
	}
	defer func() { _ = folder.Close() }()
	name := filepath.Base(one.To)
	details, err := folder.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if one.Kind == stepCopied && (details.IsDir() || sizeOnDisk(details) != one.Bytes || !details.ModTime().Equal(one.ChangedAt)) || one.Kind == stepMade && !details.IsDir() {
		return errChangedSince
	}
	return folder.Remove(name)
}

func isGone(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, fs.ErrNotExist)
}
