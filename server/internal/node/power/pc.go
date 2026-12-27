package power

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	flagForceOthers  = 0x1
	flagForceSelf    = 0x2
	flagRestart      = 0x4
	flagPowerOff     = 0x8
	flagWithoutGrace = 0x20

	codeDone       = 0
	codeDenied     = 5
	codeInProgress = 1115
	codeScheduled  = 1190
	codeOthers     = 1191
)

var (
	errNoSleep     = errors.New("this computer has no sleep that a program can start. A laptop with Modern Standby sleeps when its lid closes")
	errNobody      = errors.New("nobody uses Windows with this account right now, so there is nothing to lock")
	errStillOpen   = errors.New("the screen did not confirm that it is locked")
	errMayNot      = errors.New("this Windows account may not shut down the computer")
	errOthersHere  = blockedError{reason: "somebody else is logged in on this computer too"}
	errPlanned     = blockedError{reason: "Windows already plans a shutdown or restart"}
	errStillAsking = errors.New("the screen still asks which programs may be closed, and Windows takes nothing else until then")
)

type desktopState struct {
	IsThere  bool
	IsLocked bool
}

type windowsSystem interface {
	Sleeps() bool
	Suspend() error
	Shutdown(flags uint32) (code uint32)
	EndPrograms() (ended int, err error)
	Desktop() (desktopState, error)
	Lock(ctx context.Context) (finish func(), err error)
}

type pc struct {
	system windowsSystem
}

func (p pc) Look(context.Context) nodelink.PowerOffer {
	obstacles := map[nodelink.PowerAction]error{}
	if !p.system.Sleeps() {
		obstacles[nodelink.PowerSleep] = errNoSleep
	}
	desktop, err := p.system.Desktop()
	switch {
	case err != nil:
		obstacles[nodelink.PowerLock] = fmt.Errorf("ask Windows who is logged in: %w", err)
	case !desktop.IsThere:
		obstacles[nodelink.PowerLock] = errNobody
	}
	return offerOf(true, obstacles)
}

func (p pc) Start(ctx context.Context, change nodelink.PowerChange) error {
	switch change.Action {
	case nodelink.PowerSleep:
		if err := p.system.Suspend(); err != nil {
			return fmt.Errorf("put Windows to sleep: %w", err)
		}
		return nil
	case nodelink.PowerLock:
		return within(ctx, startLimit, p.lock)
	default:
		return p.shutDown(change)
	}
}

func (p pc) shutDown(change nodelink.PowerChange) error {
	flags := uint32(flagPowerOff)
	if change.Action == nodelink.PowerRestart {
		flags = flagRestart
	}
	if change.Force {
		flags |= flagForceOthers | flagForceSelf | flagWithoutGrace
	}
	switch code := p.system.Shutdown(flags); code {
	case codeDone:
		return nil
	case codeInProgress:
		return p.goOn(change.Force)
	case codeScheduled:
		return errPlanned
	case codeOthers:
		return errOthersHere
	case codeDenied:
		return errMayNot
	default:
		return fmt.Errorf("the shutdown was refused with the error %d of Windows", code)
	}
}

func (p pc) goOn(force bool) error {
	if !force {
		return nil
	}
	ended, err := p.system.EndPrograms()
	if err != nil {
		return fmt.Errorf("end the programs that keep Windows on: %w", err)
	}
	if ended == 0 {
		return errStillAsking
	}
	return nil
}

func (p pc) lock(ctx context.Context) error {
	desktop, err := p.system.Desktop()
	if err != nil {
		return fmt.Errorf("ask Windows who is logged in: %w", err)
	}
	if !desktop.IsThere {
		return errNobody
	}
	if desktop.IsLocked {
		return nil
	}
	finish, err := p.system.Lock(ctx)
	if err != nil {
		return fmt.Errorf("lock Windows: %w", err)
	}
	defer finish()
	for deadline := time.Now().Add(lockConfirmation); clock.AwakeUntil(deadline) > 0 && ctx.Err() == nil; time.Sleep(lockGlance) {
		if desktop, err := p.system.Desktop(); err == nil && desktop.IsLocked {
			return nil
		}
	}
	return errStillOpen
}
