package update

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/release"
)

const (
	mostAttempts = 3

	onlyDownloads = "it downloads the new version, and what runs there continues"
	noRelease     = "this tsynapse does not come from a release. Run the command of “Add a computer” there once more"
	noKey         = "this computer does not know the key of your releases yet. Run the command of “Add a computer” there once more"
	otherKey      = "the version of the hub is not signed with a key that this computer knows. Run the command of “Add a computer” there once more if you made a new key"
	noSignature   = "the version of the hub is not signed"
	tooOld        = "the hub has an older version, and this computer kept no program of it. Run the command of “Add a computer” there once more"
)

type Options struct {
	Release     string
	BuiltAt     int64
	Place       installed.Place
	Arguments   []string
	Record      string
	Key         string
	LearnedKeys string
	Off         bool
	Hub         Hub
	Pace        Pace
	Logger      *slog.Logger
}

type Updater struct {
	*standing
	options Options
	own     Program
	system  func() (release.System, error)
	free    func(folder string) (int64, error)
	pace    Pace
	news    chan struct{}

	mutex    sync.Mutex
	wanted   nodelink.HubRelease
	isLinked bool
	forgives bool

	target    Program
	isReady   bool
	postponed string
	failures  int
	setback   setback
}

type setback struct {
	release string
	until   time.Time
	reason  string
}

func New(options Options) *Updater {
	first := nodelink.UpdateNone
	if options.Off {
		first = nodelink.UpdateOff
	}
	return &Updater{
		standing: newStanding(first, ""),
		options:  options,
		own:      Program{Release: options.Release, BuiltAt: options.BuiltAt},
		system:   release.ThisSystem,
		free:     freeSpace,
		pace:     options.Pace,
		news:     make(chan struct{}, 1),
	}
}

func freeSpace(folder string) (int64, error) {
	space, err := diskspace.Measure(folder)
	return space.Free, err
}

func (u *Updater) Linked(told nodelink.HubRelease) {
	u.Told(told)
}

func (u *Updater) Told(told nodelink.HubRelease) {
	u.mutex.Lock()
	u.wanted, u.isLinked = told, true
	u.forgives = u.forgives || told.Retry
	u.mutex.Unlock()
	poke.Send(u.news)
}

func (u *Updater) Unlinked() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.isLinked = false
}

func (u *Updater) heard() (wanted nodelink.HubRelease, isLinked bool) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	return u.wanted, u.isLinked
}

func (u *Updater) forgiving() bool {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	return u.forgives
}

func (u *Updater) forgave() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.forgives = false
}

func (u *Updater) IsReady() bool {
	return u.isReady
}

type Computer interface {
	Holds() (obstacle string)
	Rest() (obstacle string)
}

func (u *Updater) Care(ctx context.Context, computer Computer) (leaves bool) {
	u.isReady, u.target = false, Program{}
	for ctx.Err() == nil {
		wait := u.look(ctx, computer)
		if u.isReady {
			return true
		}
		select {
		case <-ctx.Done():
		case <-u.news:
			u.failures = 0
		case <-time.After(wait):
		}
	}
	return false
}

func (u *Updater) look(ctx context.Context, computer Computer) (wait time.Duration) {
	if u.options.Off {
		return u.pace.Idle
	}
	wanted, isLinked := u.heard()
	if wanted.Version == "" || wanted.Hold || wanted.Version == u.own.Release {
		if wanted.Version == u.own.Release {
			u.tidy()
		}
		u.target = Program{}
		u.say(nodelink.UpdateNone, "")
		return u.pace.Idle
	}
	if !isLinked {
		return u.pace.Look
	}
	if u.target.Release != wanted.Version || u.forgiving() {
		obstacle := computer.Holds()
		if obstacle != "" && u.postponed == wanted.Version {
			u.say(nodelink.UpdateWaiting, obstacle)
			return u.pace.Look
		}
		target, err := u.obtain(ctx, wanted.Version, obstacle)
		if err != nil {
			u.target = Program{}
			return u.explain(ctx, err)
		}
		u.target = target
	}
	if obstacle := computer.Rest(); obstacle != "" {
		u.say(nodelink.UpdateWaiting, obstacle)
		return u.pace.Look
	}
	u.say(nodelink.UpdateRunning, "")
	if tstime.Sleep(ctx, u.pace.Farewell) {
		u.isReady = true
	}
	return 0
}

type refusal struct {
	state  nodelink.UpdateState
	reason string
}

func (r refusal) Error() string { return r.reason }

type delay struct {
	until  time.Time
	reason string
}

func (d delay) Error() string { return d.reason }

type busyComputerError string

func (b busyComputerError) Error() string { return string(b) }

func (u *Updater) explain(ctx context.Context, err error) (wait time.Duration) {
	var refused refusal
	var later delay
	var busy busyComputerError
	switch {
	case ctx.Err() != nil:
		return 0
	case errors.As(err, &refused):
		u.complain(refused.state, refused.reason)
		return u.pace.Idle
	case errors.As(err, &busy):
		u.say(nodelink.UpdateWaiting, busy.Error())
		return u.pace.Look
	case errors.As(err, &later):
		u.complain(nodelink.UpdateFailed, later.reason)
		return max(clock.Until(later.until), time.Millisecond)
	}
	if _, isLinked := u.heard(); !isLinked {
		return u.pace.Look
	}
	u.complain(nodelink.UpdateFailed, err.Error())
	wait = min(u.pace.FirstRetry<<min(u.failures, 10), u.pace.LastRetry)
	u.failures++
	return wait
}

func (u *Updater) complain(state nodelink.UpdateState, reason string) {
	if u.say(state, reason) {
		u.options.Logger.Warn("tsyn is not updated", "reason", reason)
	}
}

func (u *Updater) tidy() {
	place := u.options.Place
	for _, left := range append(append(place.Parts(), place.Replaced()...), place.Next()) {
		_ = os.Remove(left)
	}
}

func (u *Updater) obtain(ctx context.Context, wanted, obstacle string) (Program, error) {
	if u.own.BuiltAt == 0 {
		return Program{}, refusal{nodelink.UpdateImpossible, noRelease}
	}
	kept, err := readRecord(u.options.Record)
	if err != nil {
		u.options.Logger.Warn("what is known about the last update is lost", "error", err)
	}
	if u.own.SHA256, err = installed.Checksum(u.options.Place.Program()); err != nil {
		return Program{}, err
	}
	forgives := u.forgiving()
	if forgives {
		kept.Attempts, kept.Problem, u.setback = 0, "", setback{}
	}
	target := kept.besides(u.own)
	var program release.Program
	if target.Release != wanted || !u.bringBack(target) {
		if program, target, err = u.learn(ctx, wanted); err != nil {
			return Program{}, err
		}
	}
	next := kept.triedAgain(u.own, target)
	if err := u.mayTry(next); err != nil {
		return Program{}, err
	}
	if program.Name != "" && !u.bringBack(target) {
		if obstacle != "" {
			u.postponed = wanted
			return Program{}, busyComputerError(obstacle)
		}
		u.say(nodelink.UpdateRunning, onlyDownloads)
		u.options.Logger.Info("a new version of tsyn is downloaded", "version", target.Release)
		if err := u.fetch(ctx, program); err != nil {
			return Program{}, err
		}
	}
	if err := next.write(u.options.Record); err != nil {
		return Program{}, err
	}
	if forgives {
		u.forgave()
	}
	return target, u.check(ctx, next)
}

func (u *Updater) bringBack(target Program) bool {
	place := u.options.Place
	if sum, err := installed.Checksum(place.Next()); err == nil && sum == target.SHA256 {
		return true
	}
	if sum, err := installed.Checksum(place.Previous()); err != nil || sum != target.SHA256 {
		return false
	}
	return place.BringBack() == nil
}

func (u *Updater) learn(ctx context.Context, wanted string) (release.Program, Program, error) {
	known, err := u.knownKeys()
	if err != nil {
		return release.Program{}, Program{}, refusal{nodelink.UpdateImpossible, noKey}
	}
	offered, err := u.askForRelease(ctx)
	if err != nil {
		return release.Program{}, Program{}, err
	}
	if known, err = u.follow(known, offered.Keys); err != nil {
		return release.Program{}, Program{}, err
	}
	described, err := offered.Open(known.Keys...)
	switch {
	case errors.Is(err, release.ErrUnsigned):
		return release.Program{}, Program{}, refusal{nodelink.UpdateImpossible, noSignature}
	case errors.Is(err, release.ErrOtherKey):
		return release.Program{}, Program{}, refusal{nodelink.UpdateImpossible, otherKey}
	case err != nil:
		return release.Program{}, Program{}, err
	case described.Version != wanted:
		return release.Program{}, Program{}, fmt.Errorf("the hub gives out %s and not %s", described.Version, wanted)
	case described.BuiltAt <= u.own.BuiltAt:
		return release.Program{}, Program{}, refusal{nodelink.UpdateImpossible, tooOld}
	}
	system, err := u.system()
	if err != nil {
		return release.Program{}, Program{}, err
	}
	program, err := described.ProgramFor(system)
	if err != nil {
		return release.Program{}, Program{}, refusal{nodelink.UpdateImpossible, err.Error()}
	}
	return program, Program{Release: described.Version, BuiltAt: described.BuiltAt, SHA256: program.SHA256}, nil
}

func (u *Updater) mayTry(next record) error {
	switch {
	case next.Attempts >= mostAttempts && next.Problem == "":
		return refusal{nodelink.UpdateFailed, fmt.Sprintf("this computer stopped %d times while it changed to the new version", next.Attempts)}
	case next.Attempts >= mostAttempts:
		return refusal{nodelink.UpdateFailed, next.Problem}
	case u.setback.release == next.To.Release && clock.Until(u.setback.until) > 0:
		return delay{until: u.setback.until, reason: u.setback.reason}
	default:
		return nil
	}
}

func (u *Updater) count(tried record, problem string) error {
	tried.Problem = problem
	u.options.Logger.Warn("the new version of tsyn does not work here", "version", tried.To.Release, "attempt", tried.Attempts, "reason", problem)
	if err := tried.write(u.options.Record); err != nil {
		u.options.Logger.Warn("the failed update is not written down", "error", err)
	}
	return u.wait(tried.To, problem)
}

func (u *Updater) wait(target Program, problem string) error {
	u.setback = setback{release: target.Release, until: time.Now().Add(u.pace.AfterTrial), reason: problem}
	return delay{until: u.setback.until, reason: problem}
}
