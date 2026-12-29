package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const probeTimeout = 5 * time.Second

func (u *Updater) check(ctx context.Context, next record) error {
	answering, cancel := context.WithTimeout(ctx, u.pace.Answer)
	defer cancel()
	output, err := onceWritten(func() ([]byte, error) {
		return printed.Answer(newCommand(answering, u.options.Place.Next(), "version"))
	})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	said := strings.TrimSpace(string(output))
	if err == nil && said == next.To.Release {
		return nil
	}
	next.Attempts++
	switch {
	case answering.Err() != nil:
		return u.count(next, "the new program does not say its version")
	case err != nil:
		return u.count(next, fmt.Sprintf("the new program does not start here: %v", err))
	default:
		return u.count(next, fmt.Sprintf("the new program says that it is %q", short(said)))
	}
}

func (u *Updater) Try(ctx context.Context) (isReplaced bool) {
	u.isReady = false
	isReplaced, err := u.replace(ctx)
	if err != nil && ctx.Err() == nil {
		u.complain(nodelink.UpdateFailed, err.Error())
	}
	return isReplaced
}

func (u *Updater) replace(ctx context.Context) (isReplaced bool, err error) {
	place := u.options.Place
	before, err := os.Stat(place.Program())
	if err != nil {
		return false, u.wait(u.target, err.Error())
	}
	if sum, err := installed.Checksum(place.Next()); err != nil || sum != u.target.SHA256 {
		return false, u.wait(u.target, "the downloaded program is gone or damaged")
	}
	tried := record{From: u.own, To: u.target}
	if kept, err := readRecord(u.options.Record); err == nil {
		tried.Attempts = kept.triedAgain(u.own, u.target).Attempts
	}
	tried.Attempts++
	if err := tried.write(u.options.Record); err != nil {
		return false, u.wait(u.target, err.Error())
	}
	u.options.Logger.Info("the new version of tsyn is tried", "version", tried.To.Release)
	running, problem := u.prove(ctx)
	if running != nil {
		defer running.stop(u.pace.Trial.Leaving)
	}
	if ctx.Err() != nil {
		tried.Attempts--
		return false, tried.write(u.options.Record)
	}
	if problem != nil {
		return false, u.count(tried, problem.Error())
	}
	if now, err := os.Stat(place.Program()); err != nil || !os.SameFile(before, now) {
		u.options.Logger.Info("tsyn was installed by hand in the meantime")
		return true, nil
	}
	if err := place.Swap(); err != nil {
		return false, u.count(tried, err.Error())
	}
	u.options.Logger.Info("tsyn is updated", "from", tried.From.Release, "to", tried.To.Release)
	running.mayLeave()
	select {
	case <-ctx.Done():
	case <-running.ended:
	}
	return true, nil
}

func (u *Updater) prove(ctx context.Context) (*child, error) {
	waited := time.Duration(0)
	var problem error
	for range u.pace.Trial.Starts {
		running, err := start(ctx, u.options.Place.Next(), append(append([]string{}, u.options.Arguments...), TrialOption))
		if err != nil {
			problem = err
		} else if problem = u.watch(ctx, running, &waited); problem == nil {
			return running, nil
		} else {
			running.stop(u.pace.Trial.Leaving)
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(problem, errNotLinked) {
			return nil, problem
		}
		if !tstime.Sleep(ctx, u.pace.Trial.Pause) {
			return nil, ctx.Err()
		}
	}
	return nil, problem
}

var errNotLinked = errors.New("the new version does not link to the hub")

func (u *Updater) watch(ctx context.Context, running *child, waited *time.Duration) error {
	pace := u.pace.Trial
	probe := time.NewTicker(pace.Probe)
	defer probe.Stop()
	proven := time.NewTimer(pace.Proven)
	proven.Stop()
	defer proven.Stop()
	isLinked := false
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-running.ended:
			return fmt.Errorf("the new version stopped by itself: %s", running.lastWords())
		case isLinked = <-running.links:
			if isLinked {
				proven.Reset(pace.Proven)
			} else {
				proven.Stop()
			}
		case <-proven.C:
			if !running.hasNews() {
				return nil
			}
		case <-probe.C:
			if isLinked || !u.hubIsThere(ctx) {
				continue
			}
			if *waited += pace.Probe; *waited >= pace.Patience {
				return errNotLinked
			}
		}
	}
}

func (u *Updater) hubIsThere(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	return u.options.Hub.Ready(ctx) == nil
}
