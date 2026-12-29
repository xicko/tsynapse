package install

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/node/wake"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	folderName        = "tsynapse"
	settingsName      = "node.env"
	logName           = "node.log"
	agentsName        = "agents"
	filesName         = "files"
	terminalsName     = tmux.OwnFolder
	foldersName       = "folders"
	copiesName        = "backups"
	desktopFolderName = "com.xicko.tsynapse.desktop"
	cacheName         = "tsynapse-node"

	folderMode   = 0o700
	settingsMode = 0o600
)

type runner func(ctx context.Context, name string, arguments ...string) (string, error)

type account struct {
	ID         string
	Name       string
	Privileged bool
}

type Computer struct {
	system     string
	account    account
	home       string
	configs    string
	caches     string
	programs   string
	searchPath string
	executable string
	run        runner
	device     func(ctx context.Context, socket string) (string, error)
	remove     func(path string) error
	atRestart  func(path string) error
	patience   time.Duration
	pause      time.Duration
	person     func(output io.Writer) (person, bool)

	stopsWaking func(ctx context.Context) []wake.Obstacle
}

func This() (Computer, error) {
	user, err := currentAccount()
	if err != nil {
		return Computer{}, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Computer{}, fmt.Errorf("find the home folder: %w", err)
	}
	configs, err := os.UserConfigDir()
	if err != nil {
		return Computer{}, fmt.Errorf("find the settings folder: %w", err)
	}
	caches, err := os.UserCacheDir()
	if err != nil {
		return Computer{}, fmt.Errorf("find the folder for temporary files: %w", err)
	}
	executable, err := os.Executable()
	if err != nil {
		return Computer{}, fmt.Errorf("find this program: %w", err)
	}
	computer := Computer{
		system:     runtime.GOOS,
		account:    user,
		home:       home,
		configs:    configs,
		caches:     caches,
		programs:   filepath.Join(home, ".local", "bin"),
		searchPath: os.Getenv("PATH"),
		executable: executable,
		run:        runProgram,
		device:     ownDevice,
		remove:     os.Remove,
		atRestart:  removeAtRestart,
		patience:   30 * time.Second,
		pause:      2 * time.Second,
		person:     whoeverSits,

		stopsWaking: wake.Obstacles,
	}
	if runtime.GOOS == "windows" {
		computer.programs = filepath.Join(caches, "Programs", folderName)
		computer.patience = 90 * time.Second
	}
	return computer, nil
}

func (c Computer) folder() string {
	return filepath.Join(c.configs, folderName)
}

func (c Computer) settingsFile() string {
	return filepath.Join(c.folder(), settingsName)
}

func (c Computer) logFile() string {
	return filepath.Join(c.folder(), logName)
}

func (c Computer) hasDesktopApp() bool {
	_, err := os.Stat(filepath.Join(c.configs, desktopFolderName))
	return err == nil
}

func runProgram(ctx context.Context, name string, arguments ...string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	command := newCommand(ctx, path, arguments)
	output, err := printed.Words(command)
	text := strings.TrimSpace(output)
	if err != nil {
		return text, fmt.Errorf("%s %s: %w: %s", name, strings.Join(arguments, " "), err, text)
	}
	return text, nil
}

func newCommand(ctx context.Context, path string, arguments []string) *exec.Cmd {
	command := exec.CommandContext(ctx, path)
	command.Args = append(command.Args, arguments...)
	command.Env = serviceEnvironment(os.Environ())
	return command
}

func ownDevice(ctx context.Context, socket string) (string, error) {
	tailscale := &local.Client{Socket: socket, UseSocketOnly: socket != ""}
	status, err := tailscale.StatusWithoutPeers(ctx)
	if err != nil {
		return "", fmt.Errorf("ask tailscale about this computer: %w", err)
	}
	if status.Self == nil {
		return "", errors.New("tailscale is not signed in")
	}
	return string(status.Self.ID), nil
}
