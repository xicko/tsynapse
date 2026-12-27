package send

import (
	"context"
	"os"
	"sync"

	"golang.org/x/sync/errgroup"
)

const mostOffered = 16

type tally struct {
	begin  func(index int)
	report func(Progress)

	mutex    sync.Mutex
	size     int64
	done     map[int]int64
	finished int
}

func (s *Sender) offerBundle(ctx context.Context, bundle Bundle, begin func(index int)) (Way, error) {
	if _, err := s.ready.open(ctx); err == nil {
		defer s.ready.leave()
	}
	tally := newTally(bundle, begin, s.options.Report)
	outcome := outcome{bundle: bundle, ways: map[Way]int{}}
	group, sending := errgroup.WithContext(ctx)
	group.SetLimit(mostOffered)
	for index, parcel := range bundle.Parcels {
		group.Go(func() error {
			if sending.Err() != nil {
				return sending.Err()
			}
			way, err := s.SendTelling(sending, parcel, func(progress Progress) { tally.show(index, progress) })
			return tally.end(func() error { return outcome.add(parcel, way, err) })
		})
	}
	err := group.Wait()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", err
	}
	return outcome.result()
}

func newTally(bundle Bundle, begin func(index int), report func(Progress)) *tally {
	made := &tally{begin: begin, report: report, done: map[int]int64{}}
	for _, parcel := range bundle.Parcels {
		if information, err := os.Stat(parcel.Path); err == nil {
			made.size += information.Size()
		}
	}
	return made
}

func (t *tally) show(index int, progress Progress) {
	if progress.Reading {
		return
	}
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.done[index] = progress.Done
	progress.Done, progress.Size = 0, t.size
	for _, done := range t.done {
		progress.Done += done
	}
	t.begin(min(t.finished, len(t.done)-1))
	t.report(progress)
}

func (t *tally) end(record func() error) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.finished++
	return record()
}
