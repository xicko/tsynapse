package tmux

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	openPatience    = 10 * time.Second
	goodbyePatience = 2 * time.Second
	lineBuffer      = 64 << 10
	longestAnswer   = 64 << 20
	ofEachLine      = 32
)

var (
	outputLine = []byte("%extended-output ")
	outputData = []byte(" : ")
	pauseLine  = []byte("%pause ")
	beginLine  = []byte("%begin ")
	endLine    = []byte("%end ")
	errorLine  = []byte("%error ")

	errRefused = errors.New("tmux refused a command")
)

type fellBehindError struct {
	pane string
}

func (f fellBehindError) Error() string {
	return "tmux dropped the output of pane " + f.pane + ", because it waited too long"
}

type control struct {
	client  *exec.Cmd
	input   io.WriteCloser
	printed io.ReadCloser
	lines   *bufio.Reader
	paused  string
}

func startControl(program string, arguments []string, directory string, environment []string) (*control, error) {
	client := &exec.Cmd{Path: program, Args: arguments, Dir: directory, Env: environment}
	input, err := client.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open the input of tmux: %w", err)
	}
	printed, err := client.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open the output of tmux: %w", err)
	}
	if err := client.Start(); err != nil {
		return nil, fmt.Errorf("start tmux: %w", err)
	}
	return &control{client: client, input: input, printed: printed, lines: bufio.NewReaderSize(printed, lineBuffer)}, nil
}

func (c *control) tell(command string) {
	_, _ = io.WriteString(c.input, command+"\n")
}

func (c *control) leave() {
	_ = c.input.Close()
	time.AfterFunc(goodbyePatience, c.abandon)
}

func (c *control) abandon() {
	_ = c.client.Process.Kill()
	_ = c.printed.Close()
}

func (c *control) wait() {
	overdue := time.AfterFunc(goodbyePatience, c.abandon)
	defer overdue.Stop()
	_ = c.client.Wait()
}

func (c *control) giveUp() {
	_ = c.input.Close()
	c.abandon()
	_ = c.client.Wait()
}

func (c *control) within(limit time.Duration, work func() error) error {
	overdue := time.AfterFunc(limit, c.abandon)
	err := work()
	if !overdue.Stop() {
		return os.ErrDeadlineExceeded
	}
	return err
}

func (c *control) line() ([]byte, error) {
	var line []byte
	for {
		part, err := c.lines.ReadSlice('\n')
		if len(line)+len(part) > longestAnswer {
			return nil, fmt.Errorf("read from tmux: %w", printed.ErrTooMuch)
		}
		line = append(line, part...)
		if err == nil {
			return bytes.TrimSuffix(line, []byte("\n")), nil
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return nil, fmt.Errorf("read from tmux: %w", err)
		}
	}
}

func (c *control) answer() ([][]byte, error) {
	for {
		line, err := c.line()
		if err != nil {
			return nil, err
		}
		if number, begins := bytes.CutPrefix(line, beginLine); begins {
			return c.answerNumbered(number)
		}
		if pane, isPaused := bytes.CutPrefix(line, pauseLine); isPaused {
			c.paused = string(pane)
		}
	}
}

func (c *control) answerNumbered(number []byte) ([][]byte, error) {
	ends, fails := slices.Concat(endLine, number), slices.Concat(errorLine, number)
	var answered [][]byte
	length := 0
	for {
		line, err := c.line()
		switch {
		case err != nil:
			return nil, err
		case bytes.Equal(line, ends):
			return answered, nil
		case bytes.Equal(line, fails):
			return nil, errRefused
		}
		if length += len(line) + ofEachLine; length > longestAnswer {
			return nil, fmt.Errorf("read an answer of tmux: %w", printed.ErrTooMuch)
		}
		answered = append(answered, line)
	}
}

func (c *control) output() ([]byte, error) {
	for {
		if c.paused != "" {
			return nil, fellBehindError{pane: c.paused}
		}
		line, err := c.line()
		if err != nil {
			return nil, err
		}
		if number, begins := bytes.CutPrefix(line, beginLine); begins {
			if _, err := c.answerNumbered(number); err != nil && !errors.Is(err, errRefused) {
				return nil, err
			}
			continue
		}
		if pane, isPaused := bytes.CutPrefix(line, pauseLine); isPaused {
			c.paused = string(pane)
			continue
		}
		if printed, isOutput := bytes.CutPrefix(line, outputLine); isOutput {
			if _, data, isWhole := bytes.Cut(printed, outputData); isWhole {
				return unescaped(data), nil
			}
		}
	}
}

func unescaped(data []byte) []byte {
	read := data[:0]
	for place := 0; place < len(data); place++ {
		if data[place] == '\\' && place+3 < len(data) && isOctal(data[place+1:place+4]) {
			read = append(read, (data[place+1]-'0')<<6|(data[place+2]-'0')<<3|(data[place+3]-'0'))
			place += 3
			continue
		}
		read = append(read, data[place])
	}
	return read
}

func isOctal(digits []byte) bool {
	return !slices.ContainsFunc(digits, func(digit byte) bool { return digit < '0' || digit > '7' })
}

func hexadecimal(input []byte) string {
	const digits = "0123456789abcdef"
	var typed strings.Builder
	typed.Grow(3 * len(input))
	for _, letter := range input {
		typed.WriteByte(' ')
		typed.WriteByte(digits[letter>>4])
		typed.WriteByte(digits[letter&0xf])
	}
	return typed.String()
}
