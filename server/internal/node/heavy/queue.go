package heavy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/filelock"
)

const (
	folderName = "heavy"
	changeFile = "change.lock"
	heldEnding = ".held"
	workEnding = ".json"
	newEnding  = ".new"

	folderMode = 0o700
	fileMode   = 0o600

	lookAgain    = 500 * time.Millisecond
	longestAhead = 30 * time.Minute
	endPatience  = 10 * time.Second
)

type Work struct {
	SessionID string    `json:"sessionId,omitempty"`
	Command   string    `json:"command"`
	Queued    time.Time `json:"queued"`
	Began     time.Time `json:"began,omitzero"`
}

func (w Work) Runs() bool { return !w.Began.IsZero() }

type ticket struct {
	number int
	work   Work
}

type Queue struct {
	folder    string
	lookAgain time.Duration
	longest   time.Duration
	now       func() time.Time
}

func In(stateFolder string) *Queue {
	return &Queue{folder: filepath.Join(stateFolder, folderName), lookAgain: lookAgain, longest: longestAhead, now: time.Now}
}

type Turn struct {
	queue  *Queue
	number int
	held   *os.File
}

func (q *Queue) List() ([]Work, error) {
	folder, err := os.OpenRoot(q.folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open the queue for heavy work: %w", err)
	}
	defer func() { _ = folder.Close() }()
	waiting, _, err := tickets(folder)
	works := make([]Work, 0, len(waiting))
	for _, one := range waiting {
		works = append(works, one.work)
	}
	return works, err
}

func (q *Queue) Wait(ctx context.Context, work Work, tell func(ahead []Work)) (*Turn, error) {
	work.Queued, work.Began = q.now(), time.Time{}
	turn, err := q.join(ctx, work)
	if err != nil {
		return nil, err
	}
	told := -1
	for {
		ahead, err := q.begin(ctx, turn, work)
		if err != nil {
			return nil, errors.Join(err, turn.End())
		}
		if len(ahead) == 0 {
			return turn, nil
		}
		if len(ahead) != told {
			told = len(ahead)
			tell(ahead)
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(context.Cause(ctx), turn.End())
		case <-time.After(q.lookAgain):
		}
	}
}

func (q *Queue) join(ctx context.Context, work Work) (turn *Turn, err error) {
	err = q.change(ctx, func(folder *os.Root) error {
		waiting, over, err := tickets(folder)
		if err != nil {
			return err
		}
		number := 1
		for _, one := range waiting {
			number = max(number, one.number+1)
		}
		for _, one := range over {
			remove(folder, one)
		}
		held, err := folder.OpenFile(strconv.Itoa(number)+heldEnding, os.O_CREATE|os.O_EXCL|os.O_RDWR, fileMode)
		if err != nil {
			return fmt.Errorf("take a place in the queue: %w", err)
		}
		if err := errors.Join(filelock.Wait(ctx, held), write(folder, number, work)); err != nil {
			return errors.Join(err, held.Close())
		}
		turn = &Turn{queue: q, number: number, held: held}
		return nil
	})
	return turn, err
}

func (q *Queue) begin(ctx context.Context, turn *Turn, work Work) (ahead []Work, err error) {
	err = q.change(ctx, func(folder *os.Root) error {
		waiting, _, err := tickets(folder)
		if err != nil {
			return err
		}
		for _, one := range waiting {
			isStuck := one.work.Runs() && q.now().Sub(one.work.Began) > q.longest
			if one.number < turn.number && !isStuck {
				ahead = append(ahead, one.work)
			}
		}
		if len(ahead) > 0 {
			return nil
		}
		work.Began = q.now()
		return write(folder, turn.number, work)
	})
	return ahead, err
}

func (t *Turn) End() error {
	ctx, cancel := context.WithTimeout(context.Background(), endPatience)
	defer cancel()
	leave := sync.OnceValue(func() error {
		filelock.Release(t.held)
		return t.held.Close()
	})
	err := t.queue.change(ctx, func(folder *os.Root) error {
		err := leave()
		remove(folder, t.number)
		return err
	})
	return errors.Join(err, leave())
}

func (q *Queue) change(ctx context.Context, do func(folder *os.Root) error) (err error) {
	if err := os.MkdirAll(q.folder, folderMode); err != nil {
		return fmt.Errorf("create the queue for heavy work: %w", err)
	}
	folder, err := os.OpenRoot(q.folder)
	if err != nil {
		return fmt.Errorf("open the queue for heavy work: %w", err)
	}
	defer func() { _ = folder.Close() }()
	file, err := folder.OpenFile(changeFile, os.O_CREATE|os.O_RDWR, fileMode)
	if err != nil {
		return fmt.Errorf("open the queue for heavy work: %w", err)
	}
	defer func() { _ = file.Close() }()
	if err := filelock.Wait(ctx, file); err != nil {
		return fmt.Errorf("change the queue for heavy work: %w", err)
	}
	defer filelock.Release(file)
	return do(folder)
}

func tickets(folder *os.Root) (waiting []ticket, over []int, err error) {
	entries, err := fs.ReadDir(folder.FS(), ".")
	if err != nil {
		return nil, nil, fmt.Errorf("read the queue for heavy work: %w", err)
	}
	for _, entry := range entries {
		name, isTicket := strings.CutSuffix(entry.Name(), heldEnding)
		number, err := strconv.Atoi(name)
		if !isTicket || err != nil {
			continue
		}
		if isOver(folder, entry.Name()) {
			over = append(over, number)
			continue
		}
		waiting = append(waiting, ticket{number: number, work: read(folder, number)})
	}
	slices.SortFunc(waiting, func(a, b ticket) int { return a.number - b.number })
	return waiting, over, nil
}

func isOver(folder *os.Root, name string) bool {
	file, err := folder.OpenFile(name, os.O_RDWR, fileMode)
	if err != nil {
		return errors.Is(err, fs.ErrNotExist)
	}
	defer func() { _ = file.Close() }()
	if filelock.Try(file) != nil {
		return false
	}
	filelock.Release(file)
	return true
}

func read(folder *os.Root, number int) (work Work) {
	content, err := folder.ReadFile(strconv.Itoa(number) + workEnding)
	if err == nil {
		err = json.Unmarshal(content, &work)
	}
	if err != nil {
		return Work{}
	}
	return work
}

func write(folder *os.Root, number int, work Work) error {
	content, err := json.Marshal(work)
	if err != nil {
		return fmt.Errorf("describe heavy work: %w", err)
	}
	name := strconv.Itoa(number) + workEnding
	if err := folder.WriteFile(name+newEnding, content, fileMode); err != nil {
		return fmt.Errorf("describe heavy work: %w", err)
	}
	if err := folder.Rename(name+newEnding, name); err != nil {
		return fmt.Errorf("describe heavy work: %w", err)
	}
	return nil
}

func remove(folder *os.Root, number int) {
	_ = folder.Remove(strconv.Itoa(number) + workEnding)
	_ = folder.Remove(strconv.Itoa(number) + heldEnding)
}
