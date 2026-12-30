package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	unitName   = "tsynapse-node.service"
	lingerMark = "linger"

	journalGroup = "systemd-journal"

	notStarted = "offline"
)

var sshServices = []string{"ssh.service", "sshd.service", "ssh.socket", "sshd.socket"}

type systemd struct {
	computer Computer
}

func (s systemd) unitFile() string {
	return filepath.Join(s.computer.configs, "systemd", "user", unitName)
}

func (s systemd) lingerFile() string {
	return filepath.Join(s.computer.folder(), lingerMark)
}

func (s systemd) unit(node service) string {
	words := make([]string, 0, len(node.arguments)+1)
	for _, word := range append([]string{node.program}, node.arguments...) {
		words = append(words, quoteForSystemd(word))
	}
	return strings.Join([]string{
		"[Unit]",
		"Description=tsynapse node",
		"StartLimitIntervalSec=0",
		"",
		"[Service]",
		"ExecStart=" + strings.Join(words, " "),
		"Restart=always",
		"RestartSec=5",
		"KillMode=process",
		"TimeoutStopSec=30",
		"",
		"[Install]",
		"WantedBy=default.target",
		"",
	}, "\n")
}

func quoteForSystemd(word string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`, `$`, `$$`).Replace(word) + `"`
}

func (s systemd) apply(ctx context.Context, node service, at desk) error {
	if _, err := writeDefinition(s.unitFile(), []byte(s.unit(node))); err != nil {
		return err
	}
	lingers := s.startWithoutLogin(ctx) == nil
	if _, err := s.control(ctx, "daemon-reload"); err != nil {
		if err := s.explainSystem(ctx, err, node); err != nil {
			return err
		}
		lingers = lingers || s.askToLinger(ctx, at)
		if !lingers {
			return fmt.Errorf("this login has no services of its own. Run this and then the installation again: sudo loginctl enable-linger %s", s.computer.account.Name)
		}
		if err := s.untilServed(ctx); err != nil {
			return fmt.Errorf("%w\nlog in as %s directly, not with su or sudo, and try again", err, s.computer.account.Name)
		}
	} else if !lingers && !s.askToLinger(ctx, at) {
		at.say(wording.Say("the node starts only after you log in. To start it with the computer, run: sudo loginctl enable-linger %s", s.computer.account.Name))
	}
	if _, err := s.control(ctx, "enable", unitName); err != nil {
		return err
	}
	if s.missesLogins(ctx) {
		s.offerTheJournal(ctx, at)
	}
	_, err := s.control(ctx, "restart", unitName)
	return err
}

func (s systemd) explainSystem(ctx context.Context, err error, node service) error {
	system, _ := s.computer.run(ctx, "systemctl", "is-system-running")
	isMissing := errors.Is(err, exec.ErrNotFound)
	if !isMissing && system != notStarted {
		return nil
	}
	if s.computer.insideWindows {
		return errors.New("systemd is off in this Linux under Windows. Write two lines into /etc/wsl.conf, [boot] and systemd=true, run wsl --shutdown in PowerShell, and then the installation again")
	}
	return fmt.Errorf("tsynapse is installed, but this Linux has no systemd that starts it. Let your own system start this command as %s: %s %s", s.computer.account.Name, node.program, strings.Join(node.arguments, " "))
}

func (s systemd) askToLinger(ctx context.Context, at desk) bool {
	name := s.computer.account.Name
	reason := wording.Say("tsyn may start only after a login here, and not with the computer yet")
	return s.computer.mayRun(ctx, at, reason, "sudo", "loginctl", "enable-linger", name) && s.lingers(ctx) && s.markLinger() == nil
}

func (s systemd) offerTheJournal(ctx context.Context, at desk) {
	name := s.computer.account.Name
	reason := wording.Say("tsyn may not read the system journal, so failed logins stay unseen and your own computers can look like strangers")
	if s.computer.mayRun(ctx, at, reason, "sudo", "usermod", "-aG", journalGroup, name) {
		at.say(wording.Say("changed. It counts from the next restart of the computer"))
		return
	}
	at.say(wording.Say("%s. To change that, run this and restart the computer: sudo usermod -aG %s %s", reason, journalGroup, name))
}

func (s systemd) untilServed(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.computer.patience)
	defer cancel()
	for {
		_, err := s.control(ctx, "daemon-reload")
		if err == nil || !tstime.Sleep(ctx, s.computer.pause) {
			return err
		}
	}
}

func (s systemd) missesLogins(ctx context.Context) bool {
	if _, err := s.computer.run(ctx, "systemctl", append([]string{"is-active"}, sshServices...)...); err != nil {
		return false
	}
	entry, err := s.computer.run(ctx, "journalctl", "--system", "--quiet", "--no-pager", "--lines=1", "--output=cat")
	return entry == "" || err != nil && !errors.Is(err, exec.ErrNotFound)
}

func (s systemd) control(ctx context.Context, arguments ...string) (string, error) {
	return s.computer.run(ctx, "systemctl", append([]string{"--user"}, arguments...)...)
}

func (s systemd) lingers(ctx context.Context) bool {
	state, err := s.computer.run(ctx, "loginctl", "show-user", s.computer.account.Name, "--property=Linger")
	return err == nil && state == "Linger=yes"
}

func (s systemd) markLinger() error {
	return os.WriteFile(s.lingerFile(), nil, 0o600)
}

func (s systemd) startWithoutLogin(ctx context.Context) error {
	if s.lingers(ctx) {
		return nil
	}
	if _, err := s.computer.run(ctx, "loginctl", "enable-linger", s.computer.account.Name); err != nil {
		return err
	}
	return s.markLinger()
}

func (s systemd) forget(ctx context.Context, say reporter) error {
	if _, err := os.Stat(s.unitFile()); err == nil {
		if _, err := s.control(ctx, "disable", unitName); err != nil && !errors.Is(err, exec.ErrNotFound) {
			return err
		}
	}
	if _, err := os.Stat(s.lingerFile()); err == nil {
		say(s.startWithLoginAgain(ctx))
	}
	return installed.Remove(s.unitFile())
}

func (s systemd) startWithLoginAgain(ctx context.Context) wording.Text {
	name := s.computer.account.Name
	if _, err := s.computer.run(ctx, "loginctl", "disable-linger", name); err != nil {
		return wording.Say("programs of %s may still start with the computer. To change that, run: sudo loginctl disable-linger %s", name, name)
	}
	return wording.Say("programs of %s start only after a login again, as before", name)
}

func (s systemd) stop(ctx context.Context) error {
	state, err := s.control(ctx, "is-active", unitName)
	if err != nil && state != "deactivating" && state != "activating" {
		return nil
	}
	if _, err := s.control(ctx, "stop", unitName); err != nil {
		return err
	}
	_, err = s.control(ctx, "daemon-reload")
	return err
}
