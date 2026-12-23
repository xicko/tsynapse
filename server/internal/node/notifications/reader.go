package notifications

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

const (
	readCommand   = "read-notifications"
	readerGrace   = 3 * time.Second
	longestReport = 1 << 20
	longestStderr = 4 << 10
	longestReason = 300
)

var errReaderGarbled = errors.New("the program that reads notifications sent something else")

type reader struct {
	path string
}

type report struct {
	Ready    bool     `json:"ready"`
	AppID    string   `json:"appId"`
	AppName  string   `json:"appName"`
	Texts    []string `json:"texts"`
	PostedAt int64    `json:"postedAt"`
}

func (r reader) watch(ctx context.Context, ready func(), post func(posted)) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	command := readerCommand(ctx, r.path)
	complaint := &lastLine{}
	command.Stderr = complaint
	input, err := command.StdinPipe()
	if err != nil {
		return fmt.Errorf("prepare the program that reads notifications: %w", err)
	}
	command.Cancel = input.Close
	output, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("prepare the program that reads notifications: %w", err)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start the program that reads notifications: %w", err)
	}
	unreadable := forwardReports(output, ready, post)
	if unreadable != nil {
		stop()
	}
	impatience := time.AfterFunc(readerGrace, stop)
	defer impatience.Stop()
	ended := command.Wait()
	switch {
	case unreadable != nil:
		return unreadable
	case complaint.text() != "":
		return errors.New(complaint.text())
	case ended != nil:
		return fmt.Errorf("the program that reads notifications ended: %w", ended)
	default:
		return errors.New("the program that reads notifications ended")
	}
}

func readerCommand(ctx context.Context, program string) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, readCommand)
	command.WaitDelay = readerGrace
	return command
}

func forwardReports(output io.Reader, ready func(), post func(posted)) error {
	lines := bufio.NewScanner(output)
	lines.Buffer(nil, longestReport)
	for lines.Scan() {
		var received report
		if err := json.Unmarshal(lines.Bytes(), &received); err != nil {
			return errReaderGarbled
		}
		if received.Ready {
			ready()
			continue
		}
		post(received.posted())
	}
	if errors.Is(lines.Err(), bufio.ErrTooLong) {
		return errReaderGarbled
	}
	return nil
}

func (r report) posted() posted {
	post := posted{appID: r.AppID, appName: r.AppName, at: time.UnixMilli(r.PostedAt)}
	texts := r.Texts
	if last := len(texts) - 1; last >= 2 {
		if post.site = siteIn(texts[last]); post.site != "" {
			texts = texts[:last]
		}
	}
	if len(texts) > 0 {
		post.title = texts[0]
		post.body = strings.Join(texts[1:], "\n")
	}
	return post
}

type lastLine struct {
	line []byte
}

func (l *lastLine) Write(output []byte) (int, error) {
	l.line = append(l.line, output...)
	if excess := len(l.line) - longestStderr; excess > 0 {
		l.line = l.line[excess:]
	}
	return len(output), nil
}

func (l *lastLine) text() string {
	lines := strings.Split(strings.TrimSpace(strings.ToValidUTF8(string(l.line), "")), "\n")
	return shortened(strings.TrimSpace(lines[len(lines)-1]), longestReason)
}
