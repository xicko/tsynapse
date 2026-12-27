package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/running"
	"github.com/xicko/tsynapse/server/internal/node/send"
)

const (
	lastRecipientName = "send.last"
	everybody         = "every device"
	readFor           = 3 * time.Second
	interrupted       = 130
)

var errNoChoice = fmt.Errorf("%w, because no device was chosen", send.ErrNoRecipient)

func askAndSend(ctx context.Context, chosen sendOptions, input io.Reader, output io.Writer) error {
	answers := linesOf(ctx, input)
	err := sendFiles(ctx, chosen, input, output, func(ctx context.Context, sender *send.Sender) (send.Recipient, error) {
		takers, err := sender.Takers(ctx)
		if err != nil {
			return send.Recipient{}, err
		}
		return chooseRecipient(ctx, whatIsSent(chosen.files), takers, answers, output)
	})
	if err == nil {
		wait(ctx, readFor)
		return nil
	}
	if ctx.Err() == nil {
		_, _ = fmt.Fprintf(output, "\ntsyn: %v\n\nPress Enter to close this window ", err)
		_, _ = nextLine(ctx, answers)
	}
	if ctx.Err() != nil {
		_, _ = fmt.Fprintln(output)
		return running.EndedError{Code: interrupted}
	}
	return running.EndedError{Code: 1}
}

func linesOf(ctx context.Context, input io.Reader) <-chan string {
	lines := make(chan string)
	go func() {
		defer close(lines)
		for read := bufio.NewScanner(input); read.Scan(); {
			select {
			case lines <- read.Text():
			case <-ctx.Done():
				return
			}
		}
	}()
	return lines
}

func nextLine(ctx context.Context, lines <-chan string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case line, isLine := <-lines:
		if !isLine {
			return "", errNoChoice
		}
		return line, nil
	}
}

func wait(ctx context.Context, duration time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(duration):
	}
}

func whatIsSent(files []string) string {
	if len(files) == 1 {
		return filepath.Base(files[0])
	}
	return fmt.Sprintf("%d files and folders", len(files))
}

func chooseRecipient(ctx context.Context, what string, takers []send.Recipient, answers <-chan string, output io.Writer) (send.Recipient, error) {
	last := lastRecipient()
	usual := max(slices.IndexFunc(takers, func(one send.Recipient) bool { return one.ID == last }), 0) + 1
	if last == everybody {
		usual = len(takers) + 1
	}
	_, _ = fmt.Fprintf(output, "Send %s to\n\n", what)
	for index, one := range takers {
		note := ""
		if !one.Connected {
			note = "  (gets it when it is on)"
		}
		_, _ = fmt.Fprintf(output, "  %d  %s%s\n", index+1, one.Name, note)
	}
	_, _ = fmt.Fprintf(output, "  %d  %s\n\n", len(takers)+1, everybody)
	for {
		_, _ = fmt.Fprintf(output, "Number or name [%d]: ", usual)
		answer, err := nextLine(ctx, answers)
		if err != nil {
			return send.Recipient{}, err
		}
		found, isFound := meantBy(strings.TrimSpace(answer), usual, takers)
		if !isFound {
			_, _ = fmt.Fprintln(output, "There is no such device in the list.")
			continue
		}
		rememberRecipient(found)
		return found, nil
	}
}

func meantBy(answer string, usual int, takers []send.Recipient) (send.Recipient, bool) {
	number, err := strconv.Atoi(answer)
	if answer == "" {
		number, err = usual, nil
	}
	switch {
	case err == nil && number == len(takers)+1:
		return send.Recipient{}, true
	case err == nil && number >= 1 && number <= len(takers):
		return takers[number-1], true
	}
	named := send.Named(takers, answer)
	if len(named) != 1 {
		return send.Recipient{}, false
	}
	return named[0], true
}

func lastRecipient() string {
	folder, err := os.OpenRoot(configFolder())
	if err != nil {
		return ""
	}
	defer func() { _ = folder.Close() }()
	content, err := folder.ReadFile(lastRecipientName)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}

func rememberRecipient(chosen send.Recipient) {
	name := chosen.ID
	if name == "" {
		name = everybody
	}
	folder, err := os.OpenRoot(configFolder())
	if err != nil {
		return
	}
	err = errors.Join(folder.WriteFile(lastRecipientName, []byte(name), 0o600), folder.Close())
	if err != nil {
		say("the device is not remembered for the next time: %v", err)
	}
}
