package install

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/seat"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	closingTimeout      = 5 * time.Second
	sendsWithDesktopApp = "--send"
)

type Remains struct {
	KeptTerminals     func() (int, error)
	EndTerminals      func()
	EndFolders        func()
	ForgetAgents      func() error
	DiscardUnfinished func() error
}

func (c Computer) Uninstall(ctx context.Context, whenBusy string, output io.Writer, remains Remains) error {
	return c.inOwnLanguage(c.uninstall(ctx, whenBusy, output, remains))
}

func (c Computer) uninstall(ctx context.Context, whenBusy string, output io.Writer, remains Remains) error {
	if !slices.Contains([]string{"", busyEnd, busyStop}, whenBusy) {
		return errEndOrStop
	}
	say := c.reporterTo(output)
	if err := c.checkAccount(); err != nil {
		return err
	}
	services, err := c.manager()
	if err != nil {
		return err
	}
	if err := c.mayEndWork(ctx, whenBusy, output, remains.KeptTerminals); err != nil {
		return err
	}
	if err := remains.ForgetAgents(); err != nil {
		say(wording.Say("an agent still calls this program, take its hooks out by hand: %v", err))
	}
	if err := services.forget(ctx, say); err != nil {
		return fmt.Errorf("remove the service: %w", err)
	}
	if err := c.removeProgram(); err != nil {
		return err
	}
	if err := c.removeFolder(say, filesName, terminalsName, foldersName); err != nil {
		return err
	}
	if err := services.stop(ctx); err != nil {
		return fmt.Errorf("stop the node: %w", err)
	}
	remains.EndTerminals()
	remains.EndFolders()
	if err := c.removeProgram(); err != nil {
		return err
	}
	if !c.hasDesktopApp() {
		if err := remains.DiscardUnfinished(); err != nil {
			return fmt.Errorf("remove the unfinished files: %w", err)
		}
	}
	if err := c.removeFolder(func(wording.Text) {}); err != nil {
		return err
	}
	if err := removeOnceClosed(filepath.Join(c.caches, cacheName)); err != nil {
		return fmt.Errorf("remove the waiting notifications: %w", err)
	}
	say(wording.Say("the node, its settings and its log are gone from this computer"))
	return nil
}

func (c Computer) removeProgram() error {
	var problems []error
	for _, path := range slices.Concat(c.shortcuts(), c.Place().Leftovers(), []string{c.program()}) {
		if _, err := os.Lstat(path); err == nil {
			problems = append(problems, c.discard(path))
		}
	}
	return errors.Join(problems...)
}

func (c Computer) shortcuts() []string {
	if c.system != "windows" {
		return nil
	}
	windows := filepath.Join(c.configs, "Microsoft", "Windows")
	made := []string{
		filepath.Join(windows, "Start Menu", "Programs", "tsynapse in Edge.lnk"),
		filepath.Join(c.programs, "tsynapse.ico"),
	}
	if sendTo := filepath.Join(windows, "SendTo", "tsynapse.lnk"); !opensDesktopApp(sendTo) {
		made = append(made, sendTo)
	}
	return made
}

func opensDesktopApp(shortcut string) bool {
	content, err := os.ReadFile(filepath.Clean(shortcut))
	letters := bytes.ReplaceAll(content, []byte{0}, nil)
	return err == nil && bytes.Contains(letters, []byte(sendsWithDesktopApp))
}

func (c Computer) removeFolder(say reporter, neededUntilItStops ...string) error {
	var shared []string
	if c.hasDesktopApp() {
		shared = []string{agentsName, filesName, terminalsName}
	}
	hasCopies := c.hasCopies()
	if len(shared)+len(neededUntilItStops) == 0 && !hasCopies {
		return removeOnceClosed(c.folder())
	}
	entries, err := os.ReadDir(c.folder())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list the settings folder: %w", err)
	}
	for _, entry := range entries {
		if hasCopies && entry.Name() == copiesName {
			say(wording.Say("kept %s with the copies of the backups of the hub. Delete it yourself if you do not need them", filepath.Join(c.folder(), copiesName)))
			continue
		}
		if slices.Contains(shared, entry.Name()) {
			say(wording.Say("kept %s, because the desktop app uses it too", filepath.Join(c.folder(), entry.Name())))
			continue
		}
		if slices.Contains(neededUntilItStops, entry.Name()) {
			continue
		}
		if slices.Contains(seat.Files, entry.Name()) {
			continue
		}
		if err := removeOnceClosed(filepath.Join(c.folder(), entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func (c Computer) hasCopies() bool {
	entries, err := os.ReadDir(filepath.Join(c.folder(), copiesName))
	return err == nil && len(entries) > 0
}

func removeOnceClosed(path string) error {
	deadline := time.Now().Add(closingTimeout)
	for {
		err := os.RemoveAll(path)
		if err == nil || clock.AwakeUntil(deadline) < 0 {
			return err
		}
		time.Sleep(progressPause)
	}
}
