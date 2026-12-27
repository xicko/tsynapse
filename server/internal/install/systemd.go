package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/installed"
)

const (
	unitName   = "tsynapse-node.service"
	lingerMark = "linger"

	journalGroup = "systemd-journal"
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

func (s systemd) apply(ctx context.Context, node service, say reporter) error {
	if _, err := writeDefinition(s.unitFile(), []byte(s.unit(node))); err != nil {
		return err
	}
	if _, err := s.control(ctx, "daemon-reload"); err != nil {
		return s.explain(err, node)
	}
	if _, err := s.control(ctx, "enable", unitName); err != nil {
		return err
	}
	if err := s.startWithoutLogin(ctx); err != nil {
		say("the node starts only after you log in. To start it with the computer, run: sudo loginctl enable-linger %s", s.computer.account.Name)
	}
	if s.missesLogins(ctx) {
		say("tsyn may not read the system journal, so failed logins stay unseen and your own computers can look like strangers. To change that, run: sudo usermod -aG %s %s, and restart the computer", journalGroup, s.computer.account.Name)
	}
	_, err := s.control(ctx, "restart", unitName)
	return err
}

func (s systemd) missesLogins(ctx context.Context) bool {
	if _, err := s.computer.run(ctx, "systemctl", append([]string{"is-active"}, sshServices...)...); err != nil {
		return false
	}
	entry, err := s.computer.run(ctx, "journalctl", "--system", "--quiet", "--no-pager", "--lines=1", "--output=cat")
	return entry == "" || err != nil && !errors.Is(err, exec.ErrNotFound)
}

func (s systemd) explain(err error, node service) error {
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("this Linux has no systemd, so start the node yourself: %s %s", node.program, strings.Join(node.arguments, " "))
	}
	return fmt.Errorf("%w\nlog in as %s directly, not with su or sudo, and try again", err, s.computer.account.Name)
}

func (s systemd) control(ctx context.Context, arguments ...string) (string, error) {
	return s.computer.run(ctx, "systemctl", append([]string{"--user"}, arguments...)...)
}

func (s systemd) startWithoutLogin(ctx context.Context) error {
	name := s.computer.account.Name
	if state, err := s.computer.run(ctx, "loginctl", "show-user", name, "--property=Linger"); err == nil && state == "Linger=yes" {
		return nil
	}
	if _, err := s.computer.run(ctx, "loginctl", "enable-linger", name); err != nil {
		return err
	}
	return os.WriteFile(s.lingerFile(), nil, 0o600)
}

func (s systemd) forget(ctx context.Context, say reporter) error {
	if _, err := os.Stat(s.unitFile()); err == nil {
		if _, err := s.control(ctx, "disable", unitName); err != nil && !errors.Is(err, exec.ErrNotFound) {
			return err
		}
	}
	if _, err := os.Stat(s.lingerFile()); err == nil {
		if _, err := s.computer.run(ctx, "loginctl", "disable-linger", s.computer.account.Name); err != nil {
			return err
		}
		say("programs of %s start only after a login again, as before", s.computer.account.Name)
	}
	return installed.Remove(s.unitFile())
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
