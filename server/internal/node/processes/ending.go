package processes

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"
)

const (
	endPatience = 3 * time.Second
	endLook     = 100 * time.Millisecond
)

var (
	ErrNotRunning = errors.New("the program is not running")
	ErrNeeded     = errors.New("the program is needed here")

	needed = map[string]bool{
		"csrss": true, "ctfmon": true, "dbus-broker": true, "dbus-daemon": true, "dwm": true, "explorer": true,
		"fontdrvhost": true, "gnome-session-binary": true, "gnome-shell": true, "hyprland": true, "init": true,
		"kwin_wayland": true, "kwin_x11": true, "launchd": true, "loginwindow": true, "logonui": true, "plasmashell": true,
		"sihost": true, "sshd": true, "sshd-session": true, "svchost": true, "sway": true, "systemd": true,
		"tailscale": true, "tailscale-ipn": true, "tailscaled": true, "windowserver": true, "winlogon": true,
		"wsl": true, "wslhost": true, "wslrelay": true, "wslservice": true, "vmmem": true, "vmmemwsl": true,
		"xorg": true, "xwayland": true,
	}
)

type keptNames map[string]bool

func (k keptNames) has(name string) bool {
	return k[strings.ToLower(name)] || needed[strings.ToLower(name)]
}

func keptBy(found map[int]running, self int) keptNames {
	kept := keptNames{"": true}
	seen := map[int]bool{}
	for id := self; !seen[id]; id = found[id].parent {
		seen[id] = true
		kept[strings.ToLower(found[id].name)] = true
	}
	return kept
}

func (p *Programs) End(ctx context.Context, name string, byForce bool) (left int, err error) {
	defer p.forgetLook()
	found, err := listRunning()
	if err != nil {
		return 0, err
	}
	if keptBy(found, os.Getpid()).has(name) {
		return 0, ErrNeeded
	}
	chosen := ownOf(found, name)
	if len(chosen) == 0 {
		return 0, ErrNotRunning
	}
	asked := chosen
	if !byForce {
		asked = eldest(chosen)
	}
	stop(ctx, asked, byForce)
	return waitFor(ctx, chosen, endPatience), nil
}

func (p *Programs) forgetLook() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.largest = nil
}

func ownOf(found map[int]running, name string) map[int]running {
	own := map[int]running{}
	for id, process := range found {
		if process.isOwn && process.name == name {
			own[id] = process
		}
	}
	return own
}

func eldest(chosen map[int]running) map[int]running {
	first := map[int]running{}
	for id, process := range chosen {
		if _, hasParent := chosen[process.parent]; !hasParent {
			first[id] = process
		}
	}
	return first
}

func waitFor(ctx context.Context, chosen map[int]running, patience time.Duration) int {
	deadline := time.After(patience)
	for {
		left := 0
		for id, process := range chosen {
			if started, isRunning := startOf(id); isRunning && started == process.started {
				left++
			}
		}
		if left == 0 {
			return 0
		}
		select {
		case <-ctx.Done():
			return left
		case <-deadline:
			return left
		case <-time.After(endLook):
		}
	}
}
