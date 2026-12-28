package files

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type fetches struct {
	mutex   sync.Mutex
	running map[uuid.UUID]map[*fetch]struct{}
}

type fetch struct {
	cancel context.CancelCauseFunc
}

func newFetches() *fetches {
	return &fetches{running: map[uuid.UUID]map[*fetch]struct{}{}}
}

func (f *fetches) begin(ctx context.Context, id uuid.UUID) (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(ctx)
	mine := &fetch{cancel: cancel}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.running[id] == nil {
		f.running[id] = map[*fetch]struct{}{}
	}
	f.running[id][mine] = struct{}{}
	return ctx, func() {
		cancel(nil)
		f.mutex.Lock()
		defer f.mutex.Unlock()
		delete(f.running[id], mine)
		if len(f.running[id]) == 0 {
			delete(f.running, id)
		}
	}
}

func (f *fetches) end(id uuid.UUID) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for one := range f.running[id] {
		one.cancel(errNoFile)
	}
}
