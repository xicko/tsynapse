package explorer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

func (j *job) canRetry() bool {
	if !j.isOver || j.Undoes != "" || j.Kind == jobMeasure || j.ProblemCount == 0 {
		return false
	}
	return j.State == jobFailed || j.State == jobDone && j.Kind != jobZip && j.Files != nil && j.DoneFiles < *j.Files
}

func (j *jobs) retry(id string) (nodelink.ExplorerJob, error) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	known := j.all[id]
	if known == nil {
		return nodelink.ExplorerJob{}, errNoJob
	}
	if !known.isOver {
		return known.told(), nil
	}
	for _, one := range j.all {
		if one.Undoes == id {
			return nodelink.ExplorerJob{}, errNoRetry
		}
	}
	if !known.canRetry() || known.items == nil && !j.store.read(id+itemsEnd, &known.items) {
		return nodelink.ExplorerJob{}, errNoRetry
	}
	again := known.record
	again.State, again.StartedAt, again.EndedAt = jobWaiting, time.Now().UTC(), nil
	again.Untold = nil
	again.Files, again.Bytes, again.Problems, again.ProblemCount = nil, nil, nil, 0
	if err := j.store.save(again); err != nil {
		return nodelink.ExplorerJob{}, err
	}
	known.record, known.isOver = again, false
	j.note(known)
	poke.Send(j.hurry)
	return known.told(), nil
}

func (e *Executor) tidy(ctx context.Context, left record) {
	if left.Host != nil {
		e.wayTo(*left.Host).leave(ctx, e.logger)
		return
	}
	if left.To == nil || left.Half == nil {
		return
	}
	var err error
	if isServer(left.To.PlaceID) {
		_, err = onServer(ctx, e.book, *left.To, func(far remote) (struct{}, error) { return struct{}{}, far.Remove(left.Half.Part, false) })
	} else {
		err = os.Remove(left.Half.Part)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		e.logger.Warn("a half file of an old job is still there", "reason", err)
	}
}
