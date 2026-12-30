package install

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const mostQuestions = 3

type person interface {
	io.ReadWriteCloser
}

func whoeverSits(output io.Writer) (person, bool) {
	file, isFile := output.(*os.File)
	if !isFile || processes.OwnMark() != "" {
		return nil, false
	}
	about, err := file.Stat()
	if err != nil || about.Mode()&os.ModeCharDevice == 0 {
		return nil, false
	}
	return openKeyboard()
}

func (c Computer) ask(ctx context.Context, output io.Writer, mayWait bool, nobody error) (string, error) {
	somebody, isThere := c.person(output)
	if !isThere {
		return "", nobody
	}
	defer func() { _ = somebody.Close() }()
	question, usual := wording.Say("[w]ait until all of it is done, [e]nd it now, or [s]top here? [w] "), busyWait
	if !mayWait {
		question, usual = wording.Say("[e]nd it now, or [s]top here? [s] "), busyStop
	}
	answers := make(chan string, mostQuestions)
	go listen(somebody, answers)
	for range mostQuestions {
		if _, err := fmt.Fprint(somebody, "tsynapse: "+question.In(c.speaks)); err != nil {
			return "", nobody
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("%w: %w", ErrAtWork, ctx.Err())
		case answer, isAnswer := <-answers:
			if !isAnswer {
				return busyStop, nil
			}
			if how := meant(answer, usual, mayWait); how != "" {
				return how, nil
			}
		}
	}
	return busyStop, nil
}

func nobodyHere(mayWait bool) error {
	if mayWait {
		return errNobodyHere
	}
	return errOnlyEnd
}

func listen(from io.Reader, answers chan<- string) {
	defer close(answers)
	for lines := bufio.NewScanner(from); lines.Scan(); {
		answers <- lines.Text()
	}
}

func meant(answer, usual string, mayWait bool) string {
	answer = strings.ToLower(strings.TrimSpace(answer))
	if answer == "" {
		return usual
	}
	for _, how := range []string{busyWait, busyEnd, busyStop} {
		if strings.HasPrefix(how, answer) && (how != busyWait || mayWait) {
			return how
		}
	}
	return ""
}
