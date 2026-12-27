package leftovers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"sync"
	"time"
)

const (
	recordsFile = "removed-worktrees.json"
	mostRecords = 200
	keptFor     = 30 * 24 * time.Hour
)

var errListFull = errors.New("the list of removed worktrees is full")

type Records struct {
	state *os.Root
	mutex sync.Mutex
}

func OpenRecords(state *os.Root) *Records {
	return &Records{state: state}
}

func (r *Records) List(now time.Time) ([]Removed, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.read(now)
}

func (r *Records) Keep(one Removed) error {
	return r.change(func(known []Removed) ([]Removed, error) {
		known = without(known, one.Folder)
		if len(known) >= mostRecords {
			return nil, errListFull
		}
		return append(known, one), nil
	})
}

func (r *Records) Drop(folder string) error {
	return r.change(func(known []Removed) ([]Removed, error) { return without(known, folder), nil })
}

func without(known []Removed, folder string) []Removed {
	return slices.DeleteFunc(known, func(one Removed) bool { return one.Folder == folder })
}

func (r *Records) read(now time.Time) ([]Removed, error) {
	content, err := r.state.ReadFile(recordsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	var known []Removed
	if err == nil {
		err = json.Unmarshal(content, &known)
	}
	if err != nil {
		return nil, fmt.Errorf("read which worktrees were removed: %w", err)
	}
	known = slices.DeleteFunc(known, func(one Removed) bool { return now.Sub(one.RemovedAt) > keptFor })
	slices.SortStableFunc(known, func(left, right Removed) int { return right.RemovedAt.Compare(left.RemovedAt) })
	return known, nil
}

func (r *Records) change(do func(known []Removed) ([]Removed, error)) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	known, err := r.read(time.Now())
	if err != nil {
		return err
	}
	if known, err = do(known); err != nil {
		return err
	}
	content, err := json.Marshal(known)
	if err != nil {
		return err
	}
	if err := r.state.WriteFile(recordsFile+".new", content, 0o600); err != nil {
		return fmt.Errorf("write which worktrees were removed: %w", err)
	}
	if err := r.state.Rename(recordsFile+".new", recordsFile); err != nil {
		return fmt.Errorf("write which worktrees were removed: %w", err)
	}
	return nil
}
