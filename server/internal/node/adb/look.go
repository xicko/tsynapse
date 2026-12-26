package adb

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/adb/look"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	pictureTimeout = 15 * time.Second
	treeTimeout    = 12 * time.Second
	installTimeout = 20 * time.Second

	pictureLimit = 32 << 20
	treeLimit    = 16 << 20
	installLimit = 64 << 10

	smallestSide = 200
	largestSide  = 2400

	withoutHelperFor = 10 * time.Minute
)

var errTooMuch = errors.New("adb printed more than expected")

type helpers struct {
	mutex   sync.Mutex
	refused map[string]time.Time
}

func (h *helpers) areRefusedBy(serial string) bool {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return time.Since(h.refused[serial]) < withoutHelperFor
}

func (h *helpers) refusedBy(serial string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.refused == nil {
		h.refused = map[string]time.Time{}
	}
	h.refused[serial] = time.Now()
}

func (e *Executor) look(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.ADBLookAsk
	if err := json.Unmarshal(body, &request); err != nil || request.LongestSide < smallestSide || request.LongestSide > largestSide {
		return nil, errInvalidRequest
	}
	return e.LookAt(ctx, request.Serial, request.LongestSide)
}

func (e *Executor) LookAt(ctx context.Context, serial string, longestSide int) (nodelink.ADBLook, error) {
	if err := checkCommand(serial, []string{"shell"}); err != nil {
		return nodelink.ADBLook{}, err
	}
	e.connections.use(serial)
	defer e.connections.use(serial)
	readTree, addElements := e.readTree, look.AddElements
	if e.isSimulated {
		readTree, addElements = e.dumpTree, look.AddDumped
	}
	tree, unread := readTree(ctx, serial)
	if ctx.Err() != nil {
		return nodelink.ADBLook{}, ctx.Err()
	}
	taken, err := e.capture(ctx, pictureTimeout, pictureLimit, append(toPhone(serial), "exec-out", "screencap", "-p")...)
	if err != nil {
		return nodelink.ADBLook{}, err
	}
	seen, err := look.Picture(taken, longestSide)
	if err != nil {
		return nodelink.ADBLook{}, nodelink.Errorf(nodelink.CodeUnavailable, "%s", err)
	}
	if unread == nil {
		unread = addElements(&seen, tree)
	}
	if unread != nil {
		seen.Unreadable = true
		e.logger.Warn("a phone did not tell what is on its screen", "reason", unread)
	}
	return seen, nil
}

func (e *Executor) readTree(ctx context.Context, serial string) ([]byte, error) {
	if e.helpers.areRefusedBy(serial) {
		return nil, look.ErrNoHelper
	}
	tree, err := e.capture(ctx, treeTimeout, treeLimit, append(toPhone(serial), "shell", look.Command)...)
	if err != nil || !look.NeedsHelper(tree) {
		return tree, err
	}
	if err := e.installHelper(ctx, serial); err != nil {
		if ctx.Err() == nil {
			e.helpers.refusedBy(serial)
		}
		return nil, err
	}
	return e.capture(ctx, treeTimeout, treeLimit, append(toPhone(serial), "shell", look.Command)...)
}

func (e *Executor) dumpTree(ctx context.Context, serial string) ([]byte, error) {
	return e.capture(ctx, treeTimeout, treeLimit, append(toPhone(serial), "exec-out", look.DumpCommand)...)
}

func (e *Executor) installHelper(ctx context.Context, serial string) error {
	folder, err := os.MkdirTemp("", "tsynapse-helper-")
	if err != nil {
		return fmt.Errorf("make a folder for the helper: %w", err)
	}
	defer func() { _ = os.RemoveAll(folder) }()
	path := filepath.Join(folder, "helper.apk")
	if err := os.WriteFile(path, look.Helper, 0o600); err != nil {
		return fmt.Errorf("write the helper: %w", err)
	}
	said, err := e.capture(ctx, installTimeout, installLimit, append(toPhone(serial), "install", "-r", "-t", path)...)
	if err != nil {
		return err
	}
	if !strings.Contains(string(said), "Success") {
		return errors.New("the phone did not install the helper that reads its screen")
	}
	return nil
}

type boundedOutput struct {
	kept    bytes.Buffer
	limit   int
	isAbove bool
}

func (o *boundedOutput) Write(data []byte) (int, error) {
	if o.kept.Len()+len(data) > o.limit {
		o.isAbove = true
		return 0, errTooMuch
	}
	return o.kept.Write(data)
}

func (e *Executor) capture(ctx context.Context, timeout time.Duration, limit int, arguments ...string) ([]byte, error) {
	if !e.commands.tryAcquire() {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the node already runs %d adb commands, try again when one ends", commandLimit)
	}
	defer e.commands.release()
	limited, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	program, err := e.Program(limited)
	if err != nil {
		return nil, err
	}
	output := &boundedOutput{limit: limit}
	environment, release, err := e.environmentFor(limited)
	if err != nil {
		return nil, err
	}
	defer release()
	command := newCommand(limited, environment, program, arguments)
	command.Stdout = output
	err = command.Run()
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case output.isAbove:
		return nil, errTooMuch
	case limited.Err() != nil:
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "adb did not finish within %s", timeout)
	case err == nil, errors.Is(err, exec.ErrWaitDelay), errors.As(err, new(*exec.ExitError)):
		return output.kept.Bytes(), nil
	default:
		return nil, fmt.Errorf("run adb: %w", err)
	}
}
