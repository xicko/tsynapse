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

	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	readCommand   = "read-notifications"
	longestReport = 1 << 20
	longestStderr = 4 << 10
	longestReason = 300
)

var errReaderGarbled = errors.New("the program that reads notifications sent something else")

type reader struct {
	path    string
	grace   time.Duration
	handled *handled
}

type report struct {
	Ready    bool     `json:"ready"`
	AppID    string   `json:"appId"`
	AppName  string   `json:"appName"`
	Texts    []string `json:"texts"`
	Replaces bool     `json:"replaces"`
	Earlier  bool     `json:"earlier"`
	PostedAt int64    `json:"postedAt"`
}

func (r reader) watch(ctx context.Context, ready func(), post func(posted)) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	command := readerCommand(ctx, r.path, r.grace)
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
	begin := func() {
		r.handled.begin()
		ready()
	}
	unreadable := forwardReports(output, begin, r.handled.forward(post))
	if unreadable != nil {
		stop()
	}
	impatience := time.AfterFunc(r.grace, stop)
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

func readerCommand(ctx context.Context, program string, grace time.Duration) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, readCommand)
	command.WaitDelay = grace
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
	post := posted{appID: r.AppID, appName: r.AppName, replaces: r.Replaces, earlier: r.Earlier, at: time.UnixMilli(r.PostedAt)}
	return post.withTexts(r.Texts)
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
	return shorten.To(strings.TrimSpace(lines[len(lines)-1]), longestReason)
}
