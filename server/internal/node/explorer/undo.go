package explorer

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/xicko/tsynapse/server/internal/node/trash"
)

type step struct {
	Trashed *trash.Thrown `json:"trashed,omitempty"`
	Path    string        `json:"path"`
	Files   int64         `json:"files"`
	Bytes   int64         `json:"bytes"`
}

func (w *worker) remember(done step) {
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
	w.change(func(told *job) { told.CanUndo = true })
}

func (w *worker) throwAway() {
	type found struct {
		step

		real string
	}
	all := make([]found, 0, len(w.job.items))
	var files, bytes int64
	for _, item := range w.job.items {
		real, isThere := w.find(item, true)
		if !isThere {
			continue
		}
		one := found{real: real, step: step{Path: item.Path}}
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
		if errors.Is(w.obstacle, errOwnFolder) {
			w.obstacle = errHoldsOurs
		}
		if w.obstacle != nil {
			w.fail(item.Path, w.obstacle)
			continue
		}
		files, bytes = files+one.Files, bytes+one.Bytes
		all = append(all, one)
	}
	w.count(files, bytes)
	paths := make([]string, len(all))
	about := make(map[string]step, len(all))
	for index, one := range all {
		paths[index], about[one.real] = one.real, one.step
	}
	w.throw(w.ctx, paths, func(path string, thrown trash.Thrown, err error) {
		one := about[path]
		if err != nil {
			w.fail(one.Path, err)
			return
		}
		one.Trashed = &thrown
		w.remember(one)
		w.did(filepath.Base(path), one.Files, one.Bytes)
	})
}

func (w *worker) undo() {
	steps, err := w.jobs.store.steps(w.job.Undoes)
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
	folder, err := filepath.EvalSymlinks(filepath.Dir(one.Trashed.From))
	if err != nil {
		return err
	}
	if err := w.refuseOwn(folder); err != nil {
		return err
	}
	return trash.Back(*one.Trashed)
}

func isGone(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, fs.ErrNotExist)
}
