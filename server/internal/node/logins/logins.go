package logins

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	watchAgain  = 10 * time.Second
	mostWaiting = 500
)

type source interface {
	watch(ctx context.Context, tell func(nodelink.Login)) error
}

type Keeper struct {
	source source
	logger *slog.Logger
	news   chan struct{}

	mutex   sync.Mutex
	waiting []nodelink.Login
}

func New(logger *slog.Logger) *Keeper {
	return keeping(thisComputer(), logger)
}

func keeping(from source, logger *slog.Logger) *Keeper {
	return &Keeper{source: from, logger: logger, news: make(chan struct{}, 1)}
}

func (k *Keeper) Run(ctx context.Context) {
	if k.source == nil {
		return
	}
	problem := ""
	for ctx.Err() == nil {
		err := k.source.watch(ctx, k.add)
		if ctx.Err() != nil {
			return
		}
		if err != nil && err.Error() != problem {
			problem = err.Error()
			k.logger.Info("logins from other computers are not seen here", "retry", watchAgain, "error", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(watchAgain):
		}
	}
}

func (k *Keeper) News() <-chan struct{} {
	return k.news
}

func (k *Keeper) Waiting() []nodelink.Login {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	return slices.Clone(k.waiting[:min(len(k.waiting), nodelink.MostLogins)])
}

func (k *Keeper) Told(told []nodelink.Login) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.waiting = slices.DeleteFunc(k.waiting, func(login nodelink.Login) bool { return slices.Contains(told, login) })
}

func (k *Keeper) add(login nodelink.Login) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if len(k.waiting) == mostWaiting {
		index := k.leastMissed()
		k.waiting = slices.Delete(k.waiting, index, index+1)
	}
	k.waiting = append(k.waiting, login)
	select {
	case k.news <- struct{}{}:
	default:
	}
}

func (k *Keeper) leastMissed() int {
	for index, login := range k.waiting {
		if slices.ContainsFunc(k.waiting[index+1:], func(later nodelink.Login) bool {
			return later.Address == login.Address && later.Service == login.Service
		}) {
			return index
		}
	}
	return 0
}
