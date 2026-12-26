package adb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	buildTimeout = 3 * time.Minute
	buildName    = "build.apk"
)

var installProblem = regexp.MustCompile(`\b(INSTALL_[A-Z0-9_]{1,80})\b`)

func (e *Executor) install(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.ADBInstall
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errInvalidRequest
	}
	if err := checkCommand(request.Serial, []string{"shell"}); err != nil {
		return nil, err
	}
	release := e.connections.hold(request.Serial)
	defer release()
	folder, err := os.MkdirTemp("", "tsynapse-build-")
	if err != nil {
		return nil, fmt.Errorf("make a folder for a build: %w", err)
	}
	defer func() { _ = os.RemoveAll(folder) }()
	if err := receiveBuild(ctx, stream, folder); err != nil {
		return nil, err
	}
	return e.InstallFile(ctx, request.Serial, filepath.Join(folder, buildName))
}

func (e *Executor) InstallFile(ctx context.Context, serial, path string) (nodelink.ADBInstalled, error) {
	result, err := e.command(ctx, buildTimeout, "", append(toPhone(serial), "install", "-r", "-d", "-t", path)...)
	switch {
	case err != nil:
		return nodelink.ADBInstalled{}, err
	case result.TimedOut:
		return nodelink.ADBInstalled{}, nodelink.Errorf(nodelink.CodeUnavailable, "the phone did not finish the installation within %s. It may ask something on its screen", buildTimeout)
	}
	return nodelink.ADBInstalled{Problem: problemOf(result)}, nil
}

func (e *Executor) PushFile(ctx context.Context, serial, path, place string) error {
	result, err := e.command(ctx, defaultTimeout, "", append(toPhone(serial), "push", path, place)...)
	switch {
	case err != nil:
		return err
	case result.TimedOut || result.ExitCode != 0:
		return nodelink.Errorf(nodelink.CodeUnavailable, "the file did not reach the phone")
	default:
		return nil
	}
}

func receiveBuild(ctx context.Context, stream *nodelink.Stream, folder string) (err error) {
	build, err := nodelink.ReceiveBuild(ctx, stream)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return fmt.Errorf("keep a build: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file, err := root.Create(buildName)
	if err != nil {
		return fmt.Errorf("keep a build: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if _, err := io.Copy(file, build); err != nil {
		return fmt.Errorf("keep a build: %w", err)
	}
	return nil
}

func problemOf(result nodelink.ADBResult) string {
	if problem := installProblem.FindString(result.Output); problem != "" {
		return problem
	}
	if result.ExitCode == 0 && strings.Contains(result.Output, "Success") {
		return ""
	}
	return nodelink.UnknownInstallProblem
}
