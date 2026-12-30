package install

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/version"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const windowsSystemAccount = "S-1-5-18"

var errNotStarted = errors.New("the node is not started yet")

type Options struct {
	Hub          string
	HubDevice    string
	Capabilities string
	AgentRoots   string
	ReceiveDir   string
	StayAwake    string
	KeepBackups  string
	Update       string
	ReleaseKey   string
	WhenBusy     string
}

func (c Computer) Install(ctx context.Context, options Options, output io.Writer) error {
	return c.inOwnLanguage(c.install(ctx, options, output))
}

func (c Computer) install(ctx context.Context, options Options, output io.Writer) error {
	say := c.reporterTo(output)
	if err := errors.Join(c.checkAccount(), checkWhenBusy(options.WhenBusy)); err != nil {
		return err
	}
	services, err := c.manager()
	if err != nil {
		return err
	}
	values, notes, err := c.settings(options)
	if err != nil {
		return err
	}
	settings, err := config.LoadNodeFrom(values)
	if err != nil {
		return err
	}
	wake, err := c.untilTheNodeRests(ctx, options.WhenBusy, output)
	if err != nil {
		return err
	}
	defer wake()
	if err := c.prepareFolder(ctx); err != nil {
		return err
	}
	if err := c.makeFolders(options); err != nil {
		return err
	}
	if err := c.placeProgram(); err != nil {
		return err
	}
	if options.ReleaseKey != "" {
		if err := installed.Remove(c.LearnedKeys()); err != nil {
			return fmt.Errorf("forget the learned keys: %w", err)
		}
	}
	if err := config.WriteFile(c.settingsFile(), values); err != nil {
		return err
	}
	for _, note := range notes {
		say(note)
	}
	if c.hasDesktopApp() {
		say(wording.Say("the desktop app has a node of its own, which now leaves the work to this one. What this computer may do is set with this command from now on, and no longer in the app"))
	}
	started := time.Now()
	if err := services.apply(ctx, c.node(), desk{output: output, say: say}); err != nil {
		if errors.Is(err, errNotStarted) {
			return nil
		}
		return err
	}
	say(wording.Say("installed %s, version %s", c.program(), version.Current()))
	if !c.isFoundByName() {
		say(wording.Say("a terminal does not find tsyn by its name here, because %s is not in the PATH. Write the whole path in a command, or add this folder to the PATH", c.programs))
	}
	if err := c.confirmLink(ctx, settings, started, say); err != nil {
		return err
	}
	c.offerToStayConnected(ctx, settings.TailscaleSocket, output, say)
	c.offerToWake(ctx, output, say)
	return nil
}

func (c Computer) isFoundByName() bool {
	return slices.ContainsFunc(filepath.SplitList(c.searchPath), func(folder string) bool {
		folder = filepath.Clean(folder)
		return folder == c.programs || c.system == "windows" && strings.EqualFold(folder, c.programs)
	})
}

func (c Computer) checkAccount() error {
	switch {
	case c.system == "windows" && !c.account.Privileged:
		return errors.New("open PowerShell with \"Run as administrator\" and try again. Windows asks for that to start a program with the computer. The node itself runs without those rights")
	case c.system != "windows" && c.account.Privileged:
		return errors.New("run this as your own user, without sudo, because tsynapse must not run as root. On a computer that has only root, make a user first: adduser ada")
	default:
		return nil
	}
}

func (c Computer) prepareFolder(ctx context.Context) error {
	if err := os.MkdirAll(c.folder(), folderMode); err != nil {
		return fmt.Errorf("create the settings folder: %w", err)
	}
	if c.system != "windows" {
		return nil
	}
	const everything = ":(OI)(CI)F"
	_, err := c.run(ctx, "icacls", c.folder(), "/inheritance:r",
		"/grant:r", "*"+c.account.ID+everything, "/grant:r", "*"+windowsSystemAccount+everything)
	return err
}

func (c Computer) confirmLink(ctx context.Context, settings config.Node, started time.Time, say reporter) error {
	seen := c.waitForLink(ctx, settings.LogFile, started)
	for _, missing := range seen.missing {
		say(wording.Say("%s is off: %s", missing.Capability, wording.Known(missing.Reason)))
	}
	if !seen.linked {
		return fmt.Errorf("the node is installed and keeps trying, but it is not linked to %s yet: %s\nits log is in %s", settings.HubURL, seen.reason, settings.LogFile)
	}
	say(wording.Say("linked to %s", settings.HubURL))
	c.explainTrust(ctx, settings, seen, say)
	return nil
}

func (c Computer) explainTrust(ctx context.Context, settings config.Node, seen progress, say reporter) {
	device, err := c.device(ctx, settings.TailscaleSocket)
	if err != nil || device == "" {
		return
	}
	var entries []string
	for _, capability := range settings.Capabilities {
		if config.NeedsTrust(capability) && !slices.ContainsFunc(seen.missing, func(off logEntry) bool { return off.Capability == capability }) {
			entries = append(entries, capability+":"+device)
		}
	}
	if len(entries) > 0 {
		say(wording.Say("the hub uses %s here only after you allow it. Open the app on your phone, then this computer under Devices, and press Allow. Or run this on the computer of the hub: ~/tsynapse/hub.sh trust %s", namesOf(entries), strings.Join(entries, ",")))
	}
}

func namesOf(entries []string) wording.Text {
	names := make([]wording.Text, 0, len(entries))
	for _, entry := range entries {
		name, _, _ := strings.Cut(entry, ":")
		names = append(names, wording.AsIs(name))
	}
	return wording.Listed(names)
}
