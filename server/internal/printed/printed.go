package printed

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
)

const (
	longestAnswer = 8 << 20
	longestEnd    = 32 << 10
	gap           = "\n…\n"
)

var ErrTooMuch = errors.New("the program printed more than expected")

func Answer(command *exec.Cmd) ([]byte, error) {
	said := &Whole{Limit: longestAnswer}
	command.Stdout = said
	err := Ended(command.Run())
	if said.IsCut() {
		return nil, ErrTooMuch
	}
	return said.Bytes(), err
}

func Ended(problem error) error {
	if errors.Is(problem, exec.ErrWaitDelay) {
		return nil
	}
	return problem
}

func Words(command *exec.Cmd) (string, error) {
	said := &Ends{}
	command.Stdout, command.Stderr = said, said
	err := Ended(command.Run())
	return said.String(), err
}

type Whole struct {
	Limit int

	kept  bytes.Buffer
	isCut bool
}

func (w *Whole) Write(data []byte) (int, error) {
	if w.isCut || w.kept.Len()+len(data) > w.Limit {
		w.isCut = true
		return 0, ErrTooMuch
	}
	return w.kept.Write(data)
}

func (w *Whole) IsCut() bool { return w.isCut }

func (w *Whole) Bytes() []byte { return w.kept.Bytes() }

func (w *Whole) String() string { return w.kept.String() }

type Ends struct {
	first []byte
	last  []byte
	isCut bool
}

func (e *Ends) Write(data []byte) (int, error) {
	written := len(data)
	fitting := min(len(data), longestEnd-len(e.first))
	e.first = append(e.first, data[:fitting]...)
	data = data[fitting:]
	if above := len(data) - longestEnd; above > 0 {
		e.isCut, e.last, data = true, e.last[:0], data[above:]
	}
	e.last = append(e.last, data...)
	if len(e.last) > 2*longestEnd {
		e.isCut, e.last = true, append(e.last[:0], e.last[len(e.last)-longestEnd:]...)
	}
	return written, nil
}

func (e *Ends) String() string {
	last := e.last[max(0, len(e.last)-longestEnd):]
	if !e.isCut && len(last) == len(e.last) {
		return string(e.first) + string(last)
	}
	return strings.ToValidUTF8(string(e.first), "") + gap + strings.ToValidUTF8(string(last), "")
}
