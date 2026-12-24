package power

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	sleepProgram  = "/usr/bin/pmset"
	scriptProgram = "/usr/bin/osascript"

	loginLibrary = `ObjC.bindFunction('dlopen', ['void *', ['char *', 'int']]);
$.dlopen('/System/Library/PrivateFrameworks/login.framework/Versions/Current/login', 1);
`
	askForScreen = loginLibrary + `ObjC.import('Foundation');
ObjC.import('CoreGraphics');
ObjC.import('SystemConfiguration');
ObjC.bindFunction('SCDynamicStoreCopyConsoleUser', ['id', ['void *', 'void *', 'void *']]);
const person = ObjC.unwrap($.SCDynamicStoreCopyConsoleUser(null, null, null));
const isEmpty = !person || person === 'loginwindow' || person === 'root';
const session = ObjC.deepUnwrap(ObjC.castRefToObject($.CGSessionCopyCurrentDictionary())) || {};
let locks = true;
try {
  ObjC.bindFunction('SACScreenLockEnabled', ['bool', []]);
  $.SACScreenLockEnabled();
} catch (error) {
  locks = false;
}
JSON.stringify({
  person: isEmpty ? 'nobody' : person === ObjC.unwrap($.NSUserName()) ? 'self' : 'other',
  isLocked: Boolean(session.CGSSessionScreenIsLocked),
  locks,
});`
	lockScreen = loginLibrary + `ObjC.bindFunction('SACLockScreenImmediate', ['int', []]);
String($.SACLockScreenImmediate());`
	screenLocked = "0"
)

var (
	errOtherPerson = errors.New("somebody else uses the screen of this Mac")
	errEmptyScreen = errors.New("nobody uses the screen of this Mac, so there is nothing to lock")
	errMacAsks     = errors.New("macOS asks on the screen of this Mac before a program may shut it down or restart it, so it cannot be done from here")
	errNoMacLock   = errors.New("this version of macOS does not let a program lock the screen")
	errMacSilent   = errors.New("macOS did not say who uses the screen of this Mac")
)

type macScreen struct {
	Person   string `json:"person"`
	IsLocked bool   `json:"isLocked"`
	Locks    bool   `json:"locks"`
}

type mac struct {
	run func(ctx context.Context, program string, arguments ...string) (string, error)
}

func (m mac) Look(ctx context.Context) nodelink.PowerOffer {
	screen, err := m.screen(ctx)
	obstacles := map[nodelink.PowerAction]error{
		nodelink.PowerShutDown: errMacAsks,
		nodelink.PowerRestart:  errMacAsks,
		nodelink.PowerLock:     screen.obstacle(err),
	}
	if err != nil || screen.Person == "other" {
		obstacles[nodelink.PowerSleep] = screen.obstacle(err)
	}
	return offerOf(false, obstacles)
}

func (s macScreen) obstacle(err error) error {
	switch {
	case err != nil:
		return errMacSilent
	case s.Person == "other":
		return errOtherPerson
	case s.Person != "self":
		return errEmptyScreen
	case !s.Locks:
		return errNoMacLock
	default:
		return nil
	}
}

func (m mac) screen(ctx context.Context) (macScreen, error) {
	var screen macScreen
	answer, err := m.script(ctx, askForScreen)
	if err != nil {
		return screen, err
	}
	if err := json.Unmarshal([]byte(answer), &screen); err != nil {
		return macScreen{}, fmt.Errorf("read the answer of macOS: %w", err)
	}
	return screen, nil
}

func (m mac) Start(ctx context.Context, change nodelink.PowerChange) error {
	return within(ctx, startLimit, func(ctx context.Context) error {
		switch change.Action {
		case nodelink.PowerSleep:
			if _, err := m.run(ctx, sleepProgram, "sleepnow"); err != nil {
				return fmt.Errorf("put this Mac to sleep: %w", err)
			}
			return nil
		case nodelink.PowerLock:
			return m.lock(ctx)
		default:
			return errMacAsks
		}
	})
}

func (m mac) lock(ctx context.Context) error {
	if screen, err := m.screen(ctx); err == nil && screen.IsLocked {
		return nil
	}
	answer, err := m.script(ctx, lockScreen)
	if err != nil {
		return fmt.Errorf("lock the screen: %w", err)
	}
	if answer != screenLocked {
		return fmt.Errorf("macOS did not lock the screen, its answer was %q", answer)
	}
	return nil
}

func (m mac) script(ctx context.Context, script string) (string, error) {
	return m.run(ctx, scriptProgram, "-l", "JavaScript", "-e", script)
}
