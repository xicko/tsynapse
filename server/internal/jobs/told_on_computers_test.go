package jobs

import (
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (h *harness) wantTold(body string, announced bool) {
	h.t.Helper()
	h.sleep(time.Second)
	sent := h.push.kept()
	h.push.take()
	if len(sent) != 1 || sent[0].Body.String() != body || sent[0].OnlyPushed != announced {
		h.t.Fatalf("pushed %+v, want %q with OnlyPushed %t", sent, body, announced)
	}
}

func TestTheEndOfACommandIsAnnouncedAndAReminderIsNot(t *testing.T) {
	onCommands(t, func(hub *harness) {
		hub.shell.will(nodelink.TerminalRan{ExitCode: 3}, nil)
		hub.runNow(hub.create(command(nil, "")).ID)
		hub.wantTold("Failed on desk with code 3", true)
		hub.runNow(hub.create(reminder("Break", "0 9 * * *")).ID)
		hub.wantTold("Stand up", false)
	})
}

func TestTheEndOfAScheduleOfPromptsIsAnnounced(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.create(often("30 * * * *", newPrompt(nil), map[string]any{"mostRuns": 1}))
		hub.nextRuns(core.PromptFinished, 1)
		hub.wantTold("It does not run any more, because it ran once", true)
	})
}
