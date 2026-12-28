package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/send"
)

const (
	hubSetting      = "TSYN_HUB_URL"
	installedName   = "node.env"
	standardInput   = "-"
	usualPatience   = 10 * time.Minute
	longestKeep     = 3650 * day
	day             = 24 * time.Hour
	redrawEvery     = 200 * time.Millisecond
	eraseLine       = "\r\x1b[K"
	sendDescription = `Usage: tsyn send [options] file or folder...

Sends files to one device with --to, or to every device without it. A file goes
straight to an Android phone or to a computer that is on, and otherwise waits on
the hub. The same command goes on where it was interrupted. A folder keeps its
structure and is one entry on the hub, and so are more than 3 files. "-" sends
the standard input and needs --name.

  tsyn send report.pdf --to desk
  tsyn send holiday/ --to desk
  pg_dump notes | tsyn send - --name notes.sql --keep 7d

`
)

var errInterrupted = errors.New("interrupted. Run the same command again to continue")

type sendOptions struct {
	hub      string
	to       string
	name     string
	keep     time.Duration
	patience time.Duration
	again    bool
	asks     bool
	files    []string
}

func runSend(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	chosen, err := readSendOptions(arguments, output)
	if err != nil {
		return err
	}
	if chosen.asks {
		return askAndSend(ctx, chosen, input, output)
	}
	return sendFiles(ctx, chosen, input, output, func(ctx context.Context, sender *send.Sender) (send.Recipient, error) {
		if chosen.to == "" {
			return send.Recipient{}, nil
		}
		return sender.FindRecipient(ctx, chosen.to)
	})
}

type choice func(ctx context.Context, sender *send.Sender) (send.Recipient, error)

func sendFiles(ctx context.Context, chosen sendOptions, input io.Reader, output io.Writer, choose choice) error {
	settings, err := sendSettings(chosen.hub)
	if err != nil {
		return err
	}
	line := &progressLine{output: os.Stderr, visible: isTerminal(os.Stderr)}
	defer line.clear()
	sender, err := send.New(send.Options{Settings: settings, Patience: chosen.patience, Report: line.show, Wait: line.wait})
	if err != nil {
		return err
	}
	parcel := send.Parcel{Name: chosen.name, Keep: chosen.keep, Again: chosen.again}
	if parcel.Recipient, err = choose(ctx, sender); err != nil {
		return err
	}
	bundles, err := send.Pack(chosen.files, parcel)
	if err != nil {
		return err
	}
	for _, bundle := range bundles {
		if bundle.IsGroup() {
			err = sendGroup(ctx, sender, bundle, output, line)
		} else {
			err = sendOne(ctx, sender, bundle.Parcels[0], input, output, line)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func sendGroup(ctx context.Context, sender *send.Sender, bundle send.Bundle, output io.Writer, line *progressLine) error {
	defer func() { line.before = "" }()
	total := len(bundle.Parcels)
	way, err := sender.SendBundle(ctx, bundle, func(index int) {
		line.before = fmt.Sprintf("%s  %d of %d  ", bundle.Name, index+1, total)
	})
	line.clear()
	if ctx.Err() != nil {
		return fmt.Errorf("%s: %w", bundle.Name, errInterrupted)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(output, resultOf(fmt.Sprintf("%s (%s)", bundle.Name, filesIn(total)), way, bundle.Parcels[0].Recipient, sender))
	if bundle.LeftOut > 0 {
		_, _ = fmt.Fprintf(os.Stderr, "tsyn: %s in %s stayed here. A link goes only when it is named itself\n", linksIn(bundle.LeftOut), bundle.Name)
	}
	return err
}

func linksIn(count int) string {
	if count == 1 {
		return "1 link or special file"
	}
	return fmt.Sprintf("%d links or special files", count)
}

func filesIn(count int) string {
	if count == 1 {
		return "1 file"
	}
	return fmt.Sprintf("%d files", count)
}

func sendOne(ctx context.Context, sender *send.Sender, parcel send.Parcel, input io.Reader, output io.Writer, line *progressLine) (err error) {
	name := parcel.Name
	if name == "" {
		name = filepath.Base(parcel.Path)
	}
	if parcel.Path == standardInput {
		spooled, err := spool(input)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, os.Remove(spooled)) }()
		parcel.Path = spooled
	}
	way, err := sender.Send(ctx, parcel)
	line.clear()
	if ctx.Err() != nil {
		return fmt.Errorf("%s: %w", name, errInterrupted)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	_, err = fmt.Fprintln(output, resultOf(name, way, parcel.Recipient, sender))
	return err
}

type asker interface {
	WhyNotTaken(deviceID string) string
}

func resultOf(name string, way send.Way, recipient send.Recipient, asked asker) string {
	to, reason := recipient.Name, asked.WhyNotTaken(recipient.ID)
	switch {
	case way == send.Earlier:
		return name + " was sent before and did not change. --again sends it once more"
	case way == send.Direct:
		return name + " is on " + to
	case to == "":
		return name + " is on the hub for every device"
	case reason != "":
		return name + " is on the hub. " + to + " cannot take it now: " + reason
	case recipient.Connected:
		return name + " is on the hub, " + to + " fetches it now"
	default:
		return name + " is on the hub, " + to + " fetches it when it is on"
	}
}

func readSendOptions(arguments []string, output io.Writer) (sendOptions, error) {
	chosen := sendOptions{patience: usualPatience}
	options := newOptions("send", output)
	options.Usage = func() {
		_, _ = io.WriteString(output, sendDescription)
		options.PrintDefaults()
	}
	options.StringVar(&chosen.to, "to", "", "the `name` of the device that shall get the files, or its first letters")
	options.BoolVar(&chosen.asks, "ask", false, "list the devices and ask which one shall get the files. The entry in \"Send to\" of the Explorer uses it")
	options.StringVar(&chosen.name, "name", "", "the `name` that the file or the folder gets there")
	options.Func("keep", "delete it from the hub after this `time`, such as 12h or 7d (default: keep it)", func(text string) (err error) {
		chosen.keep, err = readKeep(text)
		return err
	})
	options.BoolVar(&chosen.again, "again", false, "send it although the same file was sent before")
	options.DurationVar(&chosen.patience, "patience", usualPatience, "how `long` to try again while nothing moves")
	options.StringVar(&chosen.hub, "hub", "", "the `address` of the hub (default: the one of the node on this computer)")
	for rest := arguments; ; {
		if err := options.Parse(rest); err != nil {
			return sendOptions{}, err
		}
		if options.NArg() == 0 {
			break
		}
		chosen.files = append(chosen.files, options.Arg(0))
		rest = options.Args()[1:]
	}
	return chosen, chosen.check(options)
}

func (o sendOptions) check(options *flag.FlagSet) error {
	if len(o.files) == 0 {
		options.Usage()
		return errors.New("name a file to send")
	}
	if o.asks && (o.to != "" || slices.Contains(o.files, standardInput)) {
		return errors.New("--ask goes neither with --to nor with the standard input")
	}
	if o.name != "" && len(o.files) > 1 {
		return errors.New("--name is for one file or folder")
	}
	for _, path := range o.files {
		if path == standardInput && o.name == "" {
			return errors.New("the standard input has no name. Add one: --name notes.sql")
		}
	}
	return nil
}

func readKeep(text string) (time.Duration, error) {
	kept, err := time.ParseDuration(text)
	if days, isDays := strings.CutSuffix(text, "d"); isDays {
		var count int
		count, err = strconv.Atoi(days)
		kept = time.Duration(min(count, int(longestKeep/day)+1)) * day
	}
	if err != nil || kept < time.Second || kept > longestKeep {
		return 0, errors.New("write it like 12h or 7d")
	}
	return kept, nil
}

func tailscaleSocket() string {
	return cmp.Or(os.Getenv("TSYN_TAILSCALE_SOCKET"), os.Getenv("TAILSCALE_SOCKET"))
}

func sendSettings(hub string) (config.Node, error) {
	installed := filepath.Join(configFolder(), installedName)
	values, err := config.ReadFile(installed)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrPermission) {
		return config.Node{}, err
	}
	chosen := config.Node{HubURL: hub, TailscaleSocket: tailscaleSocket()}
	if chosen.HubURL == "" {
		chosen.HubURL = os.Getenv(hubSetting)
	}
	if err == nil && (chosen.HubURL == "" || chosen.HubURL == values[hubSetting]) {
		node, err := config.LoadNodeFrom(values)
		if err != nil {
			return config.Node{}, fmt.Errorf("%s: %w", installed, err)
		}
		chosen.HubURL, chosen.HubDevice, chosen.StateDir, chosen.ReceivePort = node.HubURL, node.HubDevice, configFolder(), node.ReceivePort
		if node.TailscaleSocket != "" {
			chosen.TailscaleSocket = node.TailscaleSocket
		}
	}
	if chosen.HubURL == "" {
		return config.Node{}, errors.New("there is no node on this computer that knows the hub. Name it with --hub http://hub.example.ts.net:7420. \"tsyn find-hub\" looks for it")
	}
	return chosen, nil
}

func spool(input io.Reader) (_ string, err error) {
	file, err := os.CreateTemp("", "tsyn-send-*")
	if err != nil {
		return "", fmt.Errorf("keep the standard input: %w", err)
	}
	_, err = io.Copy(file, input)
	if err = errors.Join(err, file.Close()); err != nil {
		return "", errors.Join(fmt.Errorf("read the standard input: %w", err), os.Remove(file.Name()))
	}
	return file.Name(), nil
}

type progressLine struct {
	output  io.Writer
	visible bool
	drawn   time.Time
	before  string
}

func (l *progressLine) show(progress send.Progress) {
	if !l.visible || clock.AwakeSince(l.drawn) < redrawEvery {
		return
	}
	l.drawn = time.Now()
	share := int64(100)
	if progress.Size > 0 {
		share = 100 * progress.Done / progress.Size
	}
	state := "through the hub"
	if progress.Way == send.Direct {
		state = "straight"
	}
	if progress.Reading {
		state = "reading"
	}
	_, _ = fmt.Fprintf(l.output, "%s%s%s  %d %%  %s", eraseLine, l.before, progress.Name, share, state)
}

func (l *progressLine) wait(cause error) {
	l.clear()
	_, _ = fmt.Fprintf(l.output, "tsyn: trying again: %v\n", cause)
}

func (l *progressLine) clear() {
	if l.visible && !l.drawn.IsZero() {
		_, _ = io.WriteString(l.output, eraseLine)
		l.drawn = time.Time{}
	}
}
