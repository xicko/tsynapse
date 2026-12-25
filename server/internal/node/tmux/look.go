package tmux

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func (c *control) leaderAfter(mark string) (leader int, err error) {
	err = c.within(openPatience, func() error {
		for {
			printed, err := c.answer()
			if err != nil {
				return err
			}
			for _, line := range printed {
				if process, isMarked := strings.CutPrefix(string(line), mark); isMarked {
					leader, err = strconv.Atoi(process)
					return err
				}
			}
		}
	})
	if err != nil {
		return 0, fmt.Errorf("open a shell in tmux: %w", err)
	}
	return leader, nil
}

func (c *control) look(name string) (shown paneScreen, err error) {
	marks, target := newMarks(), exactly(name)
	capture := "capture-pane -p -e -J -t " + target
	c.tell(strings.Join([]string{
		"display-message -p -t " + target + " " + quoted(marks.format("screen", screenFields)),
		capture + " -S - -E -1",
		capture + " -q -a",
		capture,
	}, " ; "))
	err = c.within(openPatience, func() error {
		for shown.state == nil {
			printed, err := c.answer()
			if err != nil {
				return err
			}
			shown.state = marks.screenIn(printed)
		}
		for _, part := range []*[][]byte{&shown.history, &shown.covered, &shown.shown} {
			printed, err := c.answer()
			if err != nil && !errors.Is(err, errRefused) {
				return err
			}
			*part = printed
		}
		return nil
	})
	if err != nil {
		return paneScreen{}, fmt.Errorf("read a shell in tmux: %w", err)
	}
	return shown, nil
}

func (m marks) screenIn(printed [][]byte) record {
	for _, line := range printed {
		if found := m.records(string(line), "screen", screenFields); len(found) == 1 {
			return found[0]
		}
	}
	return nil
}

func quoted(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
