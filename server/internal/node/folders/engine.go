package folders

import (
	"bufio"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	homeName     = "engine"
	runningName  = "running.json"
	settingsName = "config.xml"

	startPatience = time.Minute
	stopPatience  = 20 * time.Second
	longestLine   = 1 << 20
	privateFolder = 0o700
	privateFile   = 0o600
)

var pageAddress = regexp.MustCompile(`GUI and API listening .*address=(127\.0\.0\.1:\d+)`)

type engine struct {
	client

	id      string
	command *exec.Cmd
	ended   chan struct{}
	applied setup
}

func startEngine(ctx context.Context, program, base string) (*engine, error) {
	home, err := prepareHome(ctx, program, base)
	if err != nil {
		return nil, err
	}
	key := rand.Text()
	started := &engine{ended: make(chan struct{})}
	started.command = exec.CommandContext(context.WithoutCancel(ctx), program)
	started.command.Args = append(started.command.Args, "serve", "--home", home)
	started.command.Env = append(environment(),
		"STNOUPGRADE=1", "STNORESTART=1", "STMONITORED=yes", "STNOBROWSER=1", "STPAUSED=1", "STLOGFILE=-",
		"STGUIADDRESS=127.0.0.1:0", "STGUIAPIKEY="+key,
	)
	output, err := started.command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := started.command.Start(); err != nil {
		return nil, fmt.Errorf("start Syncthing: %w", err)
	}
	addresses := make(chan string, 1)
	go func() {
		defer close(started.ended)
		defer close(addresses)
		listen(output, addresses)
		_ = started.command.Wait()
	}()
	if err := started.meet(ctx, addresses, key); err != nil {
		started.kill()
		return nil, err
	}
	if err := started.leaveNote(base); err != nil {
		started.stop()
		return nil, err
	}
	return started, nil
}

func (e *engine) meet(ctx context.Context, addresses <-chan string, key string) error {
	ctx, cancel := context.WithTimeout(ctx, startPatience)
	defer cancel()
	select {
	case <-ctx.Done():
		return errNotStarted
	case address, isUp := <-addresses:
		if !isUp {
			return errNotStarted
		}
		e.client = client{Address: address, Key: key}
	}
	told, err := e.status(ctx)
	if err != nil {
		return err
	}
	if !nodelink.IsFolderEngineID(told.ID) {
		return errNotStarted
	}
	e.id = told.ID
	return nil
}

func listen(output io.Reader, addresses chan<- string) {
	lines := bufio.NewScanner(output)
	lines.Buffer(nil, longestLine)
	for lines.Scan() {
		if found := pageAddress.FindStringSubmatch(lines.Text()); found != nil {
			select {
			case addresses <- found[1]:
			default:
			}
		}
	}
	_, _ = io.Copy(io.Discard, output)
}

func environment() []string {
	var kept []string
	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "TSYN_") && !strings.HasPrefix(variable, "ST") {
			kept = append(kept, variable)
		}
	}
	return kept
}

func prepareHome(ctx context.Context, program, base string) (string, error) {
	home := filepath.Join(base, homeName)
	if _, err := os.Stat(home); err == nil {
		return home, nil
	}
	half := home + unfinished
	if err := os.RemoveAll(half); err != nil {
		return "", err
	}
	if err := os.MkdirAll(half, privateFolder); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(half, settingsName), []byte(firstSettings), privateFile); err != nil {
		return "", err
	}
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, "generate", "--home", half, "--gui-user", rand.Text(), "--gui-password=-")
	command.Env = environment()
	command.Stdin = strings.NewReader(rand.Text() + "\n")
	command.WaitDelay = stopPatience
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("prepare Syncthing: %w", err)
	}
	return home, os.Rename(half, home)
}

func (e *engine) leaveNote(base string) error {
	note, err := json.Marshal(e.client)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(base, runningName), note, privateFile)
}

func endLeftover(ctx context.Context, base string) error {
	path := filepath.Join(base, runningName)
	note, _ := fs.ReadFile(os.DirFS(base), runningName)
	var left client
	if json.Unmarshal(note, &left) == nil && strings.HasPrefix(left.Address, "127.0.0.1:") {
		if left.shutDown(ctx) == nil {
			waitUntilGone(ctx, left)
		}
		told, err := left.status(ctx)
		switch {
		case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
			return nil
		case nodelink.IsFolderEngineID(told.ID):
			return errStillRuns
		}
	}
	_ = os.Remove(path)
	return nil
}

func waitUntilGone(ctx context.Context, left client) {
	ctx, cancel := context.WithTimeout(ctx, stopPatience)
	defer cancel()
	for {
		if _, err := left.status(ctx); err != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (e *engine) apply(ctx context.Context, wanted setup) error {
	if reflect.DeepEqual(e.applied, wanted) {
		return nil
	}
	e.applied = setup{}
	devices := append([]device{{ID: e.id}}, wanted.devices...)
	if err := e.call(ctx, http.MethodPatch, "config/options", wanted.options, nil); err != nil {
		return err
	}
	if err := e.takeOut(ctx, "config/folders", func(id string) bool {
		return slices.ContainsFunc(wanted.folders, func(one folder) bool { return one.ID == id })
	}); err != nil {
		return err
	}
	if err := e.takeOut(ctx, "config/devices", func(id string) bool {
		return slices.ContainsFunc(devices, func(one device) bool { return one.ID == id })
	}); err != nil {
		return err
	}
	if err := e.call(ctx, http.MethodPut, "config/devices", devices, nil); err != nil {
		return err
	}
	if err := e.call(ctx, http.MethodPut, "config/folders", wanted.folders, nil); err != nil {
		return err
	}
	e.applied = wanted
	return nil
}

func (e *engine) takeOut(ctx context.Context, list string, stays func(id string) bool) error {
	var held []struct {
		FolderID string `json:"id"`
		DeviceID string `json:"deviceID"`
	}
	if err := e.call(ctx, http.MethodGet, list, nil, &held); err != nil {
		return err
	}
	for _, one := range held {
		id := cmp.Or(one.FolderID, one.DeviceID)
		if stays(id) {
			continue
		}
		e.applied = setup{}
		if err := e.call(ctx, http.MethodDelete, list+"/"+id, nil, nil); err != nil {
			return err
		}
	}
	return nil
}

func (e *engine) hasEnded() bool {
	select {
	case <-e.ended:
		return true
	default:
		return false
	}
}

func (e *engine) stop() {
	ctx, cancel := context.WithTimeout(context.Background(), stopPatience)
	defer cancel()
	if e.shutDown(ctx) == nil {
		select {
		case <-e.ended:
			return
		case <-ctx.Done():
		}
	}
	e.kill()
}

func (e *engine) kill() {
	_ = e.command.Process.Kill()
	<-e.ended
}
