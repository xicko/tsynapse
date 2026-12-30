package install

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/wake"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

var (
	aboutWaking = map[nodelink.WakeCheckName]wording.Text{
		nodelink.WakeCheckMagicPacket: wording.Say("its network card does not listen for the wake packet"),
		nodelink.WakeCheckMayWake:     wording.Say("its network card may not wake the computer"),
		nodelink.WakeCheckFastStartup: wording.Say("Fast Startup is on, and a computer that it turned off does not hear the wake packet"),
	}
	needsNoQuotes = regexp.MustCompile(`^[\w./:*=-]+$`)
)

func (c Computer) offerToWake(ctx context.Context, output io.Writer, say reporter) {
	found := c.stopsWaking(ctx)
	if len(found) == 0 {
		return
	}
	say(wording.Say("your other devices cannot always wake this computer:"))
	for _, obstacle := range found {
		say(inside(aboutWaking[obstacle.Check]))
	}
	agrees, isThere := c.agrees(ctx, output, wording.Say("change this now? It counts from the next restart of the computer. [y]es or [n]o? [n] "))
	switch {
	case !isThere:
		sayHowToRepair(found, say)
		return
	case !agrees:
		say(wording.Say("nothing of this was changed. The page of this computer in the app says how to change it later"))
		return
	}
	for _, obstacle := range found {
		_, _ = c.run(ctx, obstacle.Repair[0], obstacle.Repair[1:]...)
	}
	left := c.stopsWaking(ctx)
	if len(left) == 0 {
		say(wording.Say("changed. Your other devices can wake this computer after its next restart"))
		return
	}
	for _, obstacle := range left {
		say(wording.Say("this could not be changed: %s", aboutWaking[obstacle.Check]))
	}
	sayHowToRepair(left, say)
}

func sayHowToRepair(obstacles []wake.Obstacle, say reporter) {
	say(wording.Say("to change it, run this in PowerShell with \"Run as administrator\", then restart the computer:"))
	for _, found := range obstacles {
		say(wording.AsIs("  " + typed(found.Repair)))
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

func (c Computer) mayRun(ctx context.Context, at desk, reason wording.Text, command ...string) bool {
	question := wording.Say("%s. Run this now? It may ask for your password: %s\n[y]es or [n]o? [n] ", reason, typed(command))
	agrees, _ := c.agrees(ctx, at.output, question)
	if !agrees {
		return false
	}
	_, err := c.run(ctx, command[0], command[1:]...)
	return err == nil
}

func (c Computer) agrees(ctx context.Context, output io.Writer, question wording.Text) (agrees, isThere bool) {
	somebody, isThere := c.person(output)
	if !isThere {
		return false, false
	}
	defer func() { _ = somebody.Close() }()
	answers := make(chan string, mostQuestions)
	go listen(somebody, answers)
	for range mostQuestions {
		if _, err := fmt.Fprint(somebody, "tsynapse: "+question.In(c.speaks)); err != nil {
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

func (c Computer) offerToStayConnected(ctx context.Context, socket string, output io.Writer, say reporter) {
	if c.system != "windows" || !c.needsSomeoneIn(ctx, socket) {
		return
	}
	say(wording.Say("after a restart, Tailscale connects this computer only when somebody logs in. Until then nothing reaches it"))
	repair := []string{"tailscale", "set", "--unattended=true"}
	agrees, _ := c.agrees(ctx, output, wording.Say("let Tailscale connect without a login from now on? [y]es or [n]o? [n] "))
	if agrees {
		_, _ = c.run(ctx, repair[0], repair[1:]...)
		if !c.needsSomeoneIn(ctx, socket) {
			say(wording.Say("changed. This computer is reached after a restart, also before somebody logs in"))
			return
		}
	}
	say(wording.Say("to change it, run this in PowerShell: %s", typed(repair)))
}
