package install

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	launchdLabel  = "com.xicko.tsynapse.node"
	unloadTimeout = 40 * time.Second
	unloadPause   = 200 * time.Millisecond
)

type launchd struct {
	computer Computer
}

func (l launchd) agentFile() string {
	return filepath.Join(l.computer.home, "Library", "LaunchAgents", launchdLabel+".plist")
}

func (l launchd) domain() string {
	return "gui/" + l.computer.account.ID
}

func (l launchd) target() string {
	return l.domain() + "/" + launchdLabel
}

func (l launchd) agent(node service) []byte {
	var words strings.Builder
	for _, word := range append([]string{node.program}, node.arguments...) {
		fmt.Fprintf(&words, "    <string>%s</string>\n", escapeXML(word))
	}
	return fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>%s</string>
  <key>ProgramArguments</key>
  <array>
%s  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>ExitTimeOut</key>
  <integer>30</integer>
</dict>
</plist>
`, launchdLabel, words.String())
}

func escapeXML(text string) string {
	var escaped bytes.Buffer
	_ = xml.EscapeText(&escaped, []byte(text))
	return escaped.String()
}

func (l launchd) apply(ctx context.Context, node service, at desk) error {
	changed, err := writeDefinition(l.agentFile(), l.agent(node))
	if err != nil {
		return err
	}
	if _, err := l.control(ctx, "print", l.domain()); err != nil {
		at.say(wording.Say("nobody is logged in on the screen of this Mac. The node starts at the next login"))
		return errNotStarted
	}
	loaded := l.isLoaded(ctx)
	if loaded && !changed {
		_, err := l.control(ctx, "kickstart", "-k", l.target())
		return err
	}
	if loaded {
		if err := l.stop(ctx); err != nil {
			return err
		}
	}
	if _, err := l.control(ctx, "enable", l.target()); err != nil {
		return err
	}
	_, err = l.control(ctx, "bootstrap", l.domain(), l.agentFile())
	return err
}

func (l launchd) control(ctx context.Context, arguments ...string) (string, error) {
	return l.computer.run(ctx, "launchctl", arguments...)
}

func (l launchd) isLoaded(ctx context.Context) bool {
	_, err := l.control(ctx, "print", l.target())
	return err == nil
}

func (l launchd) forget(context.Context, reporter) error {
	return installed.Remove(l.agentFile())
}

func (l launchd) stop(ctx context.Context) error {
	if !l.isLoaded(ctx) {
		return nil
	}
	_, unloading := l.control(ctx, "bootout", l.target())
	for deadline := time.Now().Add(unloadTimeout); clock.AwakeUntil(deadline) > 0 && ctx.Err() == nil; time.Sleep(unloadPause) {
		if !l.isLoaded(ctx) {
			return nil
		}
	}
	return errors.Join(errors.New("the node does not stop"), unloading)
}
