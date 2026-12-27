package power

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	lockConfirmation = 3 * time.Second
	lockGlance       = 100 * time.Millisecond
	stops            = "block"
)

var (
	errNoLogind      = errors.New("this Linux has no systemd-logind that answers, and tsynapse knows no other way")
	errNeedsPassword = errors.New("this Linux asks for the password of an administrator first. A rule for polkit changes that, the setup guide of tsynapse has one")
	errNotHere       = errors.New("this computer cannot do that")
	errNoDesktop     = errors.New("nobody is logged in to a desktop on this computer with this account, so there is nothing to lock")
	errUnsaved       = blockedError{reason: "a program on its desktop has unsaved work"}
	errNotConfirmed  = errors.New("the desktop of this computer did not confirm that it is locked")
)

type inhibitor struct {
	What string
	Who  string
	Why  string
	Mode string
	User uint32
	PID  uint32
}

type desktopSession interface {
	Lock(ctx context.Context) error
	IsLocked(ctx context.Context) (bool, error)
}

type loginManager interface {
	Can(ctx context.Context, action nodelink.PowerAction) (string, error)
	Inhibitors(ctx context.Context) ([]inhibitor, error)
	Begin(ctx context.Context, action nodelink.PowerAction, force bool) error
	Desktops(ctx context.Context) ([]desktopSession, error)
	DesktopRefuses(ctx context.Context) bool
}

type linux struct {
	manager loginManager
}

func (l linux) Look(ctx context.Context) nodelink.PowerOffer {
	obstacles := map[nodelink.PowerAction]error{}
	for _, action := range []nodelink.PowerAction{nodelink.PowerSleep, nodelink.PowerShutDown, nodelink.PowerRestart} {
		obstacles[action] = l.obstacle(ctx, action)
	}
	desktops, err := l.manager.Desktops(ctx)
	switch {
	case err != nil:
		obstacles[nodelink.PowerLock] = errNoLogind
	case len(desktops) == 0:
		obstacles[nodelink.PowerLock] = errNoDesktop
	}
	return offerOf(true, obstacles)
}

func (l linux) obstacle(ctx context.Context, action nodelink.PowerAction) error {
	answer, err := l.manager.Can(ctx, action)
	if err != nil {
		return errNoLogind
	}
	switch answer {
	case "yes", "inhibited", "inhibitor-blocked":
		return nil
	case "challenge", "challenge-inhibitor-blocked", "no":
		return errNeedsPassword
	default:
		return errNotHere
	}
}

func (l linux) Start(ctx context.Context, change nodelink.PowerChange) error {
	return within(ctx, startLimit, func(ctx context.Context) error {
		if change.Action == nodelink.PowerLock {
			return l.lock(ctx)
		}
		if !change.Force {
			if err := l.whoStops(ctx, change.Action); err != nil {
				return err
			}
		}
		if err := l.manager.Begin(ctx, change.Action, change.Force); err != nil {
			return fmt.Errorf("ask systemd-logind: %w", err)
		}
		return nil
	})
}

func (l linux) whoStops(ctx context.Context, action nodelink.PowerAction) error {
	inhibitors, err := l.manager.Inhibitors(ctx)
	if err != nil {
		return fmt.Errorf("ask systemd-logind what keeps this computer on: %w", err)
	}
	kind := "shutdown"
	if action == nodelink.PowerSleep {
		kind = "sleep"
	}
	var programs []string
	for _, found := range inhibitors {
		if found.Mode == stops && slices.Contains(strings.Split(found.What, ":"), kind) && !slices.Contains(programs, found.Who) {
			programs = append(programs, found.Who)
		}
	}
	if len(programs) > 0 {
		return blockedError{reason: fmt.Sprintf("stopped by %s", strings.Join(programs, ", "))}
	}
	if action.EndsPrograms() && l.manager.DesktopRefuses(ctx) {
		return errUnsaved
	}
	return nil
}

func (l linux) lock(ctx context.Context) error {
	desktops, err := l.manager.Desktops(ctx)
	if err != nil {
		return errNoLogind
	}
	if len(desktops) == 0 {
		return errNoDesktop
	}
	for _, desktop := range desktops {
		if err := desktop.Lock(ctx); err != nil {
			return fmt.Errorf("ask the desktop to lock: %w", err)
		}
	}
	for deadline := time.Now().Add(lockConfirmation); clock.AwakeUntil(deadline) > 0 && ctx.Err() == nil; time.Sleep(lockGlance) {
		if areLocked(ctx, desktops) {
			return nil
		}
	}
	return errNotConfirmed
}

func areLocked(ctx context.Context, desktops []desktopSession) bool {
	return !slices.ContainsFunc(desktops, func(desktop desktopSession) bool {
		locked, err := desktop.IsLocked(ctx)
		return err != nil || !locked
	})
}
