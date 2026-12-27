package jobs

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

type activeRuns struct {
	mutex   sync.Mutex
	cancels map[uuid.UUID]context.CancelCauseFunc
}

func (a *activeRuns) claim(ctx context.Context, jobID uuid.UUID) (claimed context.Context, release func(), err error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if _, found := a.cancels[jobID]; found {
		return nil, nil, errAlreadyRunning
	}
	claimed, cancel := context.WithCancelCause(ctx)
	a.cancels[jobID] = cancel
	return claimed, func() {
		a.mutex.Lock()
		defer a.mutex.Unlock()
		delete(a.cancels, jobID)
		cancel(nil)
	}, nil
}

func (a *activeRuns) cancelDeleted(jobID uuid.UUID) {
	a.cancel(jobID, core.ErrNotFound)
}

func (a *activeRuns) cancel(jobID uuid.UUID, cause error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if cancel, found := a.cancels[jobID]; found {
		cancel(cause)
	}
}
