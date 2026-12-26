package logins

import (
	"context"
	"log/slog"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	watchAgain  = 10 * time.Second
	lookEvery   = time.Minute
	mostWaiting = 500
)

type sessions interface {
	watch(ctx context.Context, began func(), tell func(nodelink.Login)) error
}

type reader func(ctx context.Context, arguments []string, each func(line []byte)) error

type Keeper struct {
	sessions sessions
	read     reader
	logger   *slog.Logger
	news     chan struct{}

	mutex   sync.Mutex
	waiting []nodelink.Login
	failed  map[netip.Addr]nodelink.FailedLogins
	offered []nodelink.FailedLogins
	sees    nodelink.LoginSight
}

func New(logger *slog.Logger) *Keeper {
	open, read := thisComputer()
	return keeping(open, read, logger)
}

func keeping(open sessions, read reader, logger *slog.Logger) *Keeper {
	return &Keeper{sessions: open, read: read, logger: logger, news: make(chan struct{}, 1), failed: map[netip.Addr]nodelink.FailedLogins{}}
}

func (k *Keeper) Run(ctx context.Context) {
	var watching sync.WaitGroup
	defer watching.Wait()
	if k.sessions != nil {
		watching.Go(func() { k.followSessions(ctx) })
	}
	if k.read != nil {
		watching.Go(func() { k.readFailures(ctx) })
	}
}

func (k *Keeper) followSessions(ctx context.Context) {
	problem := ""
	for ctx.Err() == nil {
		err := k.sessions.watch(ctx, func() { k.look(func(sees *nodelink.LoginSight) { sees.Logins = true }) }, k.add)
		if ctx.Err() != nil {
			return
		}
		k.look(func(sees *nodelink.LoginSight) { sees.Logins = false })
		problem = k.note("logins from other computers are not seen here", problem, err)
		pause(ctx, watchAgain)
	}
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
		pause(ctx, wait)
	}
}

func pause(ctx context.Context, wait time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(wait):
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

func (k *Keeper) announce() {
	select {
	case k.news <- struct{}{}:
	default:
	}
}

func (k *Keeper) News() <-chan struct{} {
	return k.news
}

func (k *Keeper) Waiting() nodelink.Logins {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if len(k.offered) == 0 {
		k.offerFailed()
	}
	return nodelink.Logins{
		Logins: append([]nodelink.Login{}, k.waiting[:min(len(k.waiting), nodelink.MostLogins)]...),
		Failed: slices.Clone(k.offered),
		Sees:   k.sees,
	}
}

func (k *Keeper) offerFailed() {
	for address, failed := range k.failed {
		if len(k.offered) == nodelink.MostLogins {
			return
		}
		k.offered = append(k.offered, failed)
		delete(k.failed, address)
	}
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

func (k *Keeper) addFailure(address netip.Addr, at time.Time) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	hour := at.Truncate(nodelink.LongestFailures)
	if _, isKnown := k.failed[counter{from: from.counted(), hour: hour}]; !isKnown && len(k.failed) >= mostWaiting {
		from.isFew = from.isFew || from.address.IsValid()
	}
	counted := counter{from: from.counted(), hour: hour}
	failed, isKnown := k.failed[counted]
	if !isKnown {
		if len(k.failed) == mostWaiting {
			return
		}
		failed = nodelink.FailedLogins{Service: nodelink.LoginSSH, Address: from.address, Few: from.isFew, FirstAt: at, LastAt: at}
	}
	if failed.Address != from.address {
		failed.Address = netip.Addr{}
	}
	failed.Count++
	failed.LastAt = at
	k.failed[address] = failed
	k.announce()
}
