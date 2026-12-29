package logins

import (
	"context"
	"log/slog"
	"maps"
	"net/netip"
	"slices"
	"sync"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	firstPause   = 10 * time.Second
	longestPause = time.Hour
	lookEvery    = time.Minute
	mostWaiting  = 500
)

type sessions interface {
	watch(ctx context.Context, began func(), tell func(session)) error
}

type reader func(ctx context.Context, arguments []string, each func(line []byte)) error

type counter struct {
	from source
	hour time.Time
}

type Keeper struct {
	sessions []sessions
	read     reader
	logger   *slog.Logger
	news     chan struct{}
	keys     func() []string

	mutex   sync.Mutex
	waiting []nodelink.Login
	failed  map[counter]nodelink.FailedLogins
	offered []nodelink.FailedLogins
	sees    nodelink.LoginSight
	open    int
}

func New(logger *slog.Logger) *Keeper {
	open, read := thisComputer()
	keeper := keeping(open, read, logger)
	keeper.keys = keysOfThisUser
	return keeper
}

func keeping(open []sessions, read reader, logger *slog.Logger) *Keeper {
	return &Keeper{sessions: open, read: read, logger: logger, news: make(chan struct{}, 1), keys: func() []string { return nil }, failed: map[counter]nodelink.FailedLogins{}}
}

func (k *Keeper) Run(ctx context.Context) {
	var watching sync.WaitGroup
	defer watching.Wait()
	for _, from := range k.sessions {
		watching.Go(func() { k.followSessions(ctx, from) })
	}
	if k.read != nil {
		watching.Go(func() { k.readFailures(ctx) })
	}
}

func (k *Keeper) followSessions(ctx context.Context, from sessions) {
	problem, wait := "", firstPause
	for ctx.Err() == nil {
		isOpen := false
		err := from.watch(ctx, func() {
			problem, wait, isOpen = "", firstPause, true
			k.follows(1)
		}, func(seen session) { k.add(k.withKey(ctx, seen)) })
		if ctx.Err() != nil {
			return
		}
		if isOpen {
			k.follows(-1)
		}
		problem = k.note("logins from other computers are not seen here", problem, err)
		tstime.Sleep(ctx, wait)
		wait = min(wait*2, longestPause)
	}
}

func (k *Keeper) follows(more int) {
	k.look(func(sees *nodelink.LoginSight) {
		k.open += more
		sees.Logins = k.open > 0
	})
}

func (k *Keeper) readFailures(ctx context.Context) {
	found := newFailures(k.addFailure)
	from := &journal{read: k.read, found: found, since: time.Now()}
	problem, wait := "", lookEvery
	for ctx.Err() == nil {
		err := from.look(ctx)
		if ctx.Err() != nil {
			return
		}
		k.look(func(sees *nodelink.LoginSight) { sees.FailedLogins = err == nil })
		problem = k.note("failed logins are not seen here", problem, err)
		found.forget(time.Now().Add(-failuresWithin))
		k.announceFailures()
		if wait = min(wait*2, longestPause); err == nil {
			wait = lookEvery
		}
		tstime.Sleep(ctx, wait)
	}
}

func (k *Keeper) note(what, before string, err error) string {
	if err == nil {
		return ""
	}
	if err.Error() != before {
		k.logger.Info(what, "error", err)
	}
	return err.Error()
}

func (k *Keeper) look(change func(sees *nodelink.LoginSight)) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	before := k.sees
	change(&k.sees)
	if k.sees != before {
		k.announce()
	}
}

func (k *Keeper) announceFailures() {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if len(k.failed) > 0 {
		k.announce()
	}
}

func (k *Keeper) announce() {
	poke.Send(k.news)
}

func (k *Keeper) News() <-chan struct{} {
	return k.news
}

func (k *Keeper) Waiting() nodelink.Logins {
	keys := k.keys()
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if len(k.offered) == 0 {
		k.offerFailed()
	}
	return nodelink.Logins{
		Logins: append([]nodelink.Login{}, k.waiting[:min(len(k.waiting), nodelink.MostLogins)]...),
		Failed: slices.Clone(k.offered),
		Sees:   k.sees,
		Keys:   keys,
	}
}

func (k *Keeper) offerFailed() {
	for _, counted := range k.oldestFirst() {
		if len(k.offered) == nodelink.MostLogins {
			return
		}
		k.offered = append(k.offered, k.failed[counted])
		delete(k.failed, counted)
	}
}

func (k *Keeper) oldestFirst() []counter {
	return slices.SortedFunc(maps.Keys(k.failed), func(one, other counter) int {
		return k.failed[one].LastAt.Compare(k.failed[other].LastAt)
	})
}

func (k *Keeper) Told(told nodelink.Logins) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.waiting = slices.DeleteFunc(k.waiting, func(login nodelink.Login) bool { return slices.Contains(told.Logins, login) })
	k.offered = nil
}

func (k *Keeper) add(login nodelink.Login) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if slices.Contains(k.waiting, login) {
		return
	}
	if len(k.waiting) == mostWaiting {
		index := k.leastMissed()
		k.waiting = slices.Delete(k.waiting, index, index+1)
	}
	k.waiting = append(k.waiting, login)
	k.announce()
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

func (k *Keeper) addFailure(from source, at time.Time) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	hour := at.Truncate(nodelink.LongestFailures)
	if _, isKnown := k.failed[counter{from: from.counted(), hour: hour}]; !isKnown && len(k.failed) >= mostWaiting {
		from.isFew = from.isFew || from.address.IsValid()
	}
	counted := counter{from: from.counted(), hour: hour}
	failed, isKnown := k.failed[counted]
	if !isKnown {
		if len(k.failed) >= 2*mostWaiting {
			delete(k.failed, k.oldestFirst()[0])
		}
		failed = nodelink.FailedLogins{Service: nodelink.LoginSSH, Address: from.address, Few: from.isFew, FirstAt: at, LastAt: at}
	}
	if failed.Address != from.address {
		failed.Address = netip.Addr{}
	}
	failed.Count++
	if at.Before(failed.FirstAt) {
		failed.FirstAt = at
	}
	if at.After(failed.LastAt) {
		failed.LastAt = at
	}
	k.failed[counted] = failed
}
