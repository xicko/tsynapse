package install

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/wake"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const wakeQuestion = "tsynapse: change this now? It counts from the next restart of the computer. [y]es or [n]o? [n] "

var (
	aboutWaking = map[nodelink.WakeCheckName]string{
		nodelink.WakeCheckMagicPacket: "its network card does not listen for the wake packet",
		nodelink.WakeCheckMayWake:     "its network card may not wake the computer",
		nodelink.WakeCheckFastStartup: "Fast Startup is on, and a computer that it turned off does not hear the wake packet",
	}
	needsNoQuotes = regexp.MustCompile(`^[\w./:*-]+$`)
)

func (c Computer) offerToWake(ctx context.Context, output io.Writer, say reporter) {
	found := c.stopsWaking(ctx)
	if len(found) == 0 {
		return
	}
	say("your other devices cannot always wake this computer:")
	for _, obstacle := range found {
		say("- %s", aboutWaking[obstacle.Check])
	}
	agrees, isThere := c.agrees(ctx, output, wakeQuestion)
	switch {
	case !isThere:
		sayHowToRepair(found, say)
		return
	case !agrees:
		say("nothing of this was changed. The page of this computer in the app says how to change it later")
		return
	}
	for _, obstacle := range found {
		_, _ = c.run(ctx, obstacle.Repair[0], obstacle.Repair[1:]...)
	}
	left := c.stopsWaking(ctx)
	if len(left) == 0 {
		say("changed. Your other devices can wake this computer after its next restart")
		return
	}
	for _, obstacle := range left {
		say("this could not be changed: %s", aboutWaking[obstacle.Check])
	}
	sayHowToRepair(left, say)
}

func sayHowToRepair(obstacles []wake.Obstacle, say reporter) {
	say("to change it, run this in PowerShell with \"Run as administrator\", then restart the computer:")
	for _, obstacle := range obstacles {
		say("  %s", typed(obstacle.Repair))
	}
}

func typed(command []string) string {
	words := make([]string, 0, len(command))
	for _, word := range command {
		if !needsNoQuotes.MatchString(word) {
			word = "'" + strings.ReplaceAll(word, "'", "''") + "'"
		}
		words = append(words, word)
	}
	return strings.Join(words, " ")
}

func (c Computer) agrees(ctx context.Context, output io.Writer, question string) (agrees, isThere bool) {
	somebody, isThere := c.person(output)
	if !isThere {
		return false, false
	}
	defer func() { _ = somebody.Close() }()
	answers := make(chan string, mostQuestions)
	go listen(somebody, answers)
	for range mostQuestions {
		if _, err := fmt.Fprint(somebody, question); err != nil {
			return false, false
		}
		select {
		case <-ctx.Done():
			return false, true
		case answer := <-answers:
			switch strings.ToLower(strings.TrimSpace(answer)) {
			case "", "n", "no":
				return false, true
			case "y", "yes":
				return true, true
			}
		}
	}
	return false, true
}
