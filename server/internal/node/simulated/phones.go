package simulated

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/adb"
	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	adbPort    = "5555"
	hasStarted = "[apksim] first-frame"
	namePrefix = "tsynapse-phone-"

	mostPhones     = 4
	freeMemory     = 2 << 30
	reachPatience  = time.Minute
	reachPause     = 300 * time.Millisecond
	startPatience  = 90 * time.Second
	usualIdleLimit = 15 * time.Minute
	endPatience    = 30 * time.Second
)

var (
	errNotRunning = nodelink.Errorf(nodelink.CodeNotFound, "no build runs on your simulated phone. Put one on it with install_app")
	errAppEnded   = nodelink.Errorf(nodelink.CodeNotFound, "the app ended, and the simulated phone with it. read_app_log shows why, and install_app starts it again")
	errTooMany    = nodelink.Errorf(nodelink.CodeUnavailable, "%d simulated phones already run on this computer. Try again when one of them is given back", mostPhones)
	errNoMemory   = nodelink.Errorf(nodelink.CodeUnavailable, "this computer has less than %d GB of free memory now, too little for a simulated phone. Try again later", freeMemory>>30)
	errRanOut     = nodelink.Errorf(nodelink.CodeUnavailable, "the app needs more than %.1f GB of memory, which is all that a simulated phone has", float64(memory)/(1<<30))
	errUnready    = nodelink.Errorf(nodelink.CodeUnavailable, "the simulated phone did not start in time")
)

type Phones struct {
	logger    *slog.Logger
	settings  config.Node
	folder    string
	docker    docker
	hold      func(ctx context.Context) (socket string, release func(), err error)
	hasMemory func(ctx context.Context) bool
	idleLimit time.Duration
	tidy      sync.Once
	ending    sync.WaitGroup

	mutex  sync.Mutex
	phones map[string]*phone
	closed bool
}

type phone struct {
	name     string
	turn     sync.Mutex
	drive    *adb.Executor
	serial   string
	computer string
	release  func()
	idle     *time.Timer
}

func New(settings config.Node, logger *slog.Logger) *Phones {
	folder := filepath.Join(settings.StateDir, "simulated-phones")
	return &Phones{
		logger:    logger,
		settings:  settings,
		folder:    folder,
		docker:    usualDocker(),
		hold:      holdServer(folder, settings.ADBPath),
		hasMemory: hasMemory,
		idleLimit: usualIdleLimit,
		phones:    map[string]*phone{},
	}
}

func holdServer(folder, program string) func(ctx context.Context) (string, func(), error) {
	servers := ownserver.New(folder, "adb", func(ctx context.Context) (string, error) { return tools.Find(ctx, program) }, "ADB_BURST_MODE=1", homeOfKeys(folder))
	return func(ctx context.Context) (string, func(), error) {
		server, release, err := servers.Hold(ctx)
		if err != nil {
			return "", nil, err
		}
		return server.Socket(), release, nil
	}
}

func homeOfKeys(folder string) string {
	return "ANDROID_USER_HOME=" + folder
}

func hasMemory(ctx context.Context) bool {
	computer, err := processes.ReadComputer(ctx)
	return err == nil && computer.Memory-computer.MemoryInUse >= freeMemory
}

func (p *Phones) AreOffered(ctx context.Context) bool {
	if runtime.GOOS != "linux" || processorNames[runtime.GOARCH] == "" || p.settings.StateDir == "" {
		return false
	}
	if _, err := tools.Find(ctx, p.settings.ADBPath); err != nil || !p.docker.hasImage(ctx) {
		return false
	}
	p.tidy.Do(func() { p.removeLeft(ctx) })
	return true
}

func (p *Phones) removeLeft(ctx context.Context) {
	left, err := p.docker.leftBy(ctx, p.folder)
	if err == nil {
		err = p.docker.remove(ctx, left...)
	}
	if err != nil {
		p.logger.Warn("simulated phones that an earlier run left stay", "error", err)
	}
}

func (p *Phones) Install(ctx context.Context, phoneID string, build io.Reader) (nodelink.AgentSimulatedInstalled, error) {
	held, err := p.of(phoneID)
	if err != nil {
		return nodelink.AgentSimulatedInstalled{}, err
	}
	installed, isThere, err := p.install(ctx, phoneID, held, build)
	if !isThere {
		p.End(phoneID)
	}
	return installed, err
}

func (p *Phones) install(ctx context.Context, phoneID string, held *phone, build io.Reader) (installed nodelink.AgentSimulatedInstalled, isThere bool, err error) {
	held.turn.Lock()
	defer held.turn.Unlock()
	defer p.used(phoneID, held)
	defer func() { isThere = held.drive != nil }()
	folder, err := p.keep(phoneID, func(file *os.File) error {
		_, err := io.Copy(file, build)
		return err
	})
	if err != nil {
		return installed, false, err
	}
	seen, err := p.docker.inspect(ctx, held.name)
	if err == nil && seen.isRunning && held.drive != nil {
		result, err := held.drive.InstallFile(ctx, held.serial, filepath.Join(folder, buildName))
		return nodelink.AgentSimulatedInstalled{Problem: result.Problem, Computer: held.computer}, false, err
	}
	installed, err = p.start(ctx, held, folder)
	if err != nil {
		p.stop(context.WithoutCancel(ctx), held)
	}
	return installed, false, err
}

func (p *Phones) of(phoneID string) (*phone, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if known := p.phones[phoneID]; known != nil {
		return known, nil
	}
	switch {
	case p.closed:
		return nil, errNotRunning
	case len(p.phones) >= mostPhones:
		return nil, errTooMany
	}
	begun := &phone{name: namePrefix + phoneID}
	begun.idle = time.AfterFunc(p.idleLimit, func() { p.End(phoneID) })
	p.phones[phoneID] = begun
	return begun, nil
}

func (p *Phones) used(phoneID string, held *phone) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.phones[phoneID] == held {
		held.idle.Reset(p.idleLimit)
	}
}

func (p *Phones) start(ctx context.Context, held *phone, folder string) (nodelink.AgentSimulatedInstalled, error) {
	var installed nodelink.AgentSimulatedInstalled
	p.stop(ctx, held)
	if !p.hasMemory(ctx) {
		return installed, errNoMemory
	}
	socket, release, err := p.hold(ctx)
	if err != nil {
		return installed, err
	}
	held.release = release
	if held.computer, err = p.docker.openNetwork(ctx); err != nil {
		return installed, fmt.Errorf("open the network of the simulated phones: %w", err)
	}
	if err := p.docker.start(ctx, held.name, p.folder, folder, buildName); err != nil {
		return installed, fmt.Errorf("start a simulated phone: %w", err)
	}
	seen, err := p.docker.inspect(ctx, held.name)
	if err != nil {
		return installed, err
	}
	installed.Computer = held.computer
	held.serial = net.JoinHostPort(seen.address, adbPort)
	held.drive = adb.NewSimulated(socket, p.settings, p.logger, homeOfKeys(p.folder))
	starting, cancel := context.WithTimeout(ctx, startPatience)
	defer cancel()
	isShown, err := p.docker.waitFor(starting, held.name, hasStarted)
	if err != nil {
		return installed, err
	}
	seen, err = p.docker.inspect(ctx, held.name)
	switch {
	case err != nil:
		return installed, err
	case seen.ranOut:
		return installed, errRanOut
	case !seen.isRunning:
		installed.HasEnded = true
		return installed, nil
	case !isShown:
		p.logger.Info("a simulated phone runs an app that shows nothing yet")
	}
	return installed, p.reach(ctx, held)
}

func (p *Phones) reach(ctx context.Context, held *phone) error {
	ctx, cancel := context.WithTimeout(ctx, reachPatience)
	defer cancel()
	for {
		if held.drive.ConnectTo(ctx, held.serial) == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return errUnready
		case <-time.After(reachPause):
		}
	}
}

func (p *Phones) stop(ctx context.Context, held *phone) {
	ctx, cancel := context.WithTimeout(ctx, endPatience)
	defer cancel()
	if _, err := p.docker.inspect(ctx, held.name); err == nil {
		if err := p.docker.remove(ctx, held.name); err != nil {
			p.logger.Warn("a simulated phone does not end", "error", err)
		}
	}
	if held.release != nil {
		held.release()
	}
	held.release, held.drive, held.serial = nil, nil, ""
}

func (p *Phones) with(ctx context.Context, phoneID string, do func(held *phone) error) error {
	p.mutex.Lock()
	held := p.phones[phoneID]
	p.mutex.Unlock()
	if held == nil {
		return errNotRunning
	}
	held.turn.Lock()
	defer held.turn.Unlock()
	defer p.used(phoneID, held)
	seen, err := p.docker.inspect(ctx, held.name)
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case err != nil:
		return errNotRunning
	case seen.ranOut:
		return errRanOut
	case !seen.isRunning || held.drive == nil:
		return errAppEnded
	default:
		return do(held)
	}
}

func (p *Phones) Look(ctx context.Context, phoneID string, longestSide int) (seen nodelink.ADBLook, err error) {
	err = p.with(ctx, phoneID, func(held *phone) (err error) {
		seen, err = held.drive.LookAt(ctx, held.serial, longestSide)
		if err == nil {
			seen.WantsFile, seen.Permission = p.questionsOf(ctx, held)
		}
		return err
	})
	return seen, err
}

func (p *Phones) Do(ctx context.Context, phoneID string, commands [][]string) (done nodelink.AgentSimulatedDone, err error) {
	lines := make([]string, 0, len(commands))
	for _, command := range commands {
		line, err := lineOf(command)
		if err != nil {
			return done, err
		}
		lines = append(lines, line)
	}
	err = p.with(ctx, phoneID, func(held *phone) error {
		for _, line := range lines {
			result, err := held.drive.Do(ctx, held.serial, nodelink.LongestSimulatedStep, "shell", line)
			if err != nil {
				return err
			}
			if result.ExitCode != 0 || result.TimedOut || saysNo(result.Output) {
				done.IsRefused = true
				return nil
			}
		}
		return nil
	})
	return done, err
}

func (p *Phones) Log(ctx context.Context, phoneID string, lines int) (string, error) {
	p.mutex.Lock()
	held := p.phones[phoneID]
	p.mutex.Unlock()
	if held == nil {
		return "", errNotRunning
	}
	defer p.used(phoneID, held)
	text, err := p.docker.log(ctx, held.name, lines)
	if err != nil && ctx.Err() == nil {
		return "", errNotRunning
	}
	return text, err
}

func (p *Phones) End(phoneID string) {
	p.mutex.Lock()
	held := p.detach(phoneID)
	p.mutex.Unlock()
	if held != nil {
		p.dismiss(phoneID, held)
	}
}

func (p *Phones) detach(phoneID string) *phone {
	held := p.phones[phoneID]
	if held != nil {
		delete(p.phones, phoneID)
		p.ending.Add(1)
	}
	return held
}

func (p *Phones) dismiss(phoneID string, held *phone) {
	defer p.ending.Done()
	held.idle.Stop()
	held.turn.Lock()
	defer held.turn.Unlock()
	p.stop(context.Background(), held)
	if err := os.RemoveAll(filepath.Join(p.folder, phoneID)); err != nil {
		p.logger.Warn("the build of a simulated phone stays", "error", err)
	}
}

func (p *Phones) Close() {
	p.mutex.Lock()
	p.closed = true
	for phoneID := range p.phones {
		go p.dismiss(phoneID, p.detach(phoneID))
	}
	p.mutex.Unlock()
	p.ending.Wait()
}
