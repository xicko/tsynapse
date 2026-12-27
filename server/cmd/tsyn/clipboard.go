package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/node/clipboard"
)

const (
	copyDescription = `Usage: tsyn copy [options] [text]

Shares a text with the clipboards of all your devices. Without a text it reads
the standard input. The hub forgets it after a day.

  tsyn copy < notes.txt
  git log -1 --format=%H | tsyn copy
  tsyn copy See you at six

A password, a key or a one-time code is not sent, unless --secret says that it
shall be. Then the hub forgets it after 10 minutes. Give such a text through the
standard input, because a shell remembers its command lines.

`
	pasteDescription = `Usage: tsyn paste [options]

Prints the text that was copied last on any of your devices.

  tsyn paste > notes.txt

`
	hubOption = "the `address` of the hub (default: the one of the node on this computer)"
)

var errOtherLetters = errors.New("only a text in UTF-8 can be shared, and this one would lose letters. \"tsyn send\" takes files of every kind")

func runCopy(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	options := newOptions("copy", output)
	hub := options.String("hub", "", hubOption)
	isSecret := options.Bool("secret", false, "send it although it is a password, a key or a one-time code")
	options.Usage = func() {
		_, _ = io.WriteString(output, copyDescription)
		options.PrintDefaults()
	}
	if err := options.Parse(arguments); err != nil {
		return err
	}
	text := strings.Join(options.Args(), " ")
	if options.NArg() == 0 {
		read, err := io.ReadAll(io.LimitReader(input, clipboard.LongestText+1))
		if err != nil {
			return fmt.Errorf("read the standard input: %w", err)
		}
		text = string(read)
	}
	if len(text) <= clipboard.LongestText && !utf8.ValidString(text) {
		return errOtherLetters
	}
	shared, err := sharedClipboard(*hub)
	if err != nil {
		return err
	}
	err = shared.Share(ctx, text, *isSecret)
	if _, ok := errors.AsType[clipboard.HeldError](err); ok {
		return fmt.Errorf("%w. It was not sent. --secret sends it", err)
	}
	return err
}

func runPaste(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	options := newOptions("paste", output)
	hub := options.String("hub", "", hubOption)
	options.Usage = func() {
		_, _ = io.WriteString(output, pasteDescription)
		options.PrintDefaults()
	}
	if err := parse(options, arguments); err != nil {
		return err
	}
	shared, err := sharedClipboard(*hub)
	if err != nil {
		return err
	}
	latest, err := shared.Latest(ctx, false)
	if err != nil {
		return err
	}
	if _, err = io.WriteString(output, latest.Text); err != nil {
		return err
	}
	if isTerminal(output) && !strings.HasSuffix(latest.Text, "\n") {
		_, err = fmt.Fprintln(os.Stderr)
	}
	return err
}

func sharedClipboard(hub string) (*clipboard.Hub, error) {
	settings, err := sendSettings(hub)
	if err != nil {
		return nil, err
	}
	return clipboard.NewHub(settings)
}
