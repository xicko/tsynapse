package agents

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/secrecy"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	momentLayout    = "2006-01-02 15:04 MST"
	commandLimit    = 200
	firstOfOutput   = 5
	lastOfOutput    = 10
	outputLineLimit = 200
)

type transcript struct {
	text    strings.Builder
	reader  wording.Language
	zone    *time.Location
	agent   string
	plans   map[int64]string
	title   string
	speaker string
	inSteps bool

	waiting     []doneStep
	keysLeftOut int
}

type doneStep struct {
	call, line, output string
	isCommand          bool
}

func (t *transcript) withoutKeys(text string) string {
	text, count := secrecy.WithoutKeys(text, t.told(wording.Say("[left out, looks like a key]")))
	t.keysLeftOut += count
	return text
}

func (t *transcript) told(text wording.Text) string {
	return text.In(t.reader)
}

func (t *transcript) moment(at time.Time) string {
	return at.In(t.zone).Format(momentLayout)
}

func (t *transcript) open(session store.AgentSession, computer wording.Text) {
	t.title = inOneLine(t.withoutKeys(session.Title))
	fmt.Fprintf(&t.text, "# %s\n\n", t.title)
	t.fact(t.told(wording.Say("Agent")), t.agent)
	t.fact(t.told(wording.Say("Computer")), t.told(computer))
	t.fact(t.told(wording.Say("Folder")), codeSpan(workFolder(session)))
	if session.WorktreeBranch != "" {
		t.fact(t.told(wording.Say("Branch")), codeSpan(session.WorktreeBranch))
	}
	t.fact(t.told(wording.Say("Began")), t.moment(session.CreatedAt))
	if session.RemovedThrough > 0 {
		t.paragraph("*" + t.told(wording.Say("The beginning is no longer on the hub.")) + "*")
	}
	if len(session.Rewound) > 0 {
		t.paragraph("*" + t.told(wording.Say("The session went back to an earlier message. What came after it then is left out.")) + "*")
	}
}

func (t *transcript) fact(name, value string) {
	fmt.Fprintf(&t.text, "- %s: %s\n", name, value)
	t.inSteps = true
}

func (t *transcript) paragraph(text string) {
	t.endSteps()
	text = closeFence(strings.Trim(text, "\n"))
	if strings.TrimSpace(text) == "" {
		return
	}
	if t.inSteps {
		t.text.WriteString("\n")
		t.inSteps = false
	}
	t.text.WriteString(text + "\n\n")
}

func (t *transcript) step(text string) {
	t.endSteps()
	t.line(text)
}

func (t *transcript) line(text string) {
	t.text.WriteString("- " + text + "\n")
	t.inSteps = true
}

func (t *transcript) endSteps() {
	for _, done := range t.waiting {
		t.line(done.line)
		if done.output != "" {
			mark := strings.Repeat("`", max(3, longestRun(done.output, '`')+1))
			block := mark + "\n" + done.output + "\n" + mark
			t.text.WriteString("\n  " + strings.ReplaceAll(block, "\n", "\n  ") + "\n\n")
			t.inSteps = false
		}
	}
	t.waiting = nil
}

func (t *transcript) ended(event AgentEvent) {
	for index := len(t.waiting) - 1; index >= 0; index-- {
		began := &t.waiting[index]
		if began.call != event.Call {
			continue
		}
		if began.isCommand {
			began.output = t.shortened(t.withoutKeys(event.Text))
		}
		return
	}
}

func (t *transcript) shortened(output string) string {
	output = strings.TrimRight(strings.ReplaceAll(ansi.Strip(output), "\r\n", "\n"), " \t\n")
	lines := strings.Split(strings.TrimLeft(output, "\n"), "\n")
	for index, line := range lines {
		lines[index] = shorten.To(line, outputLineLimit)
	}
	if missing := len(lines) - firstOfOutput - lastOfOutput; missing > 1 {
		lines = slices.Concat(lines[:firstOfOutput], []string{t.told(wording.Say("… %d more lines …", missing))}, lines[len(lines)-lastOfOutput:])
	}
	return strings.Join(lines, "\n")
}

func (t *transcript) speaks(who string, at time.Time) {
	if t.speaker == who {
		return
	}
	t.speaker = who
	t.paragraph(fmt.Sprintf("## %s, %s", who, t.moment(at)))
}

func (t *transcript) add(event AgentEvent) {
	if event.Kind == "result" {
		t.ended(event)
		return
	}
	event.Text, event.About = t.withoutKeys(event.Text), t.withoutKeys(event.About)
	switch event.Kind {
	case kindPrompt:
		t.speaker = ""
		t.speaks(t.asker(event.Detail), event.At)
		t.paragraph(quotedText(event.Text))
		t.files(event.Attachments)
	case kindMessage:
		t.speaks(t.agent, event.At)
		t.paragraph(event.Text)
	case kindTool:
		t.speaks(t.agent, event.At)
		t.waiting = append(t.waiting, doneStep{call: event.Call, line: t.did(event), isCommand: event.Action == "run"})
	case kindPage, kindPicture:
		t.speaks(t.agent, event.At)
		t.step(t.told(wording.Say("Showed %s", inOneLine(event.Text))))
	case kindError:
		t.paragraph(quotedText("**" + t.told(wording.Say("Error")) + ":** " + event.Text))
	case kindState:
		t.answered(event)
	}
}

func (t *transcript) asker(origin string) string {
	switch origin {
	case managerPrompt:
		return t.told(wording.Say("Manager"))
	case crewPrompt:
		return t.told(wording.Say("Workers"))
	case automaticPrompt, handOverPrompt, opinionPrompt, repairPrompt:
		return "tsynapse"
	default:
		return t.told(wording.Say("You"))
	}
}

func (t *transcript) files(attachments []AgentAttachment) {
	for _, attached := range attachments {
		t.step(t.told(wording.Say("File: %s", codeSpan(attached.Name))))
	}
}

func (t *transcript) did(event AgentEvent) string {
	about := codeSpan(shorten.To(cmp.Or(event.About, event.Tool), commandLimit))
	switch event.Action {
	case "run":
		return t.told(wording.Say("Ran %s", about))
	case "read":
		return t.told(wording.Say("Read %s", about))
	case "edit":
		return t.told(wording.Say("Edited %s", about))
	case "search":
		return t.told(wording.Say("Searched for %s", about))
	case "fetch":
		return t.told(wording.Say("Fetched %s", about))
	case "task":
		return t.told(wording.Say("Gave a task to a helper: %s", about))
	default:
		return t.told(wording.Say("Used %s", about))
	}
}

func (t *transcript) answered(event AgentEvent) {
	if event.Asked == nil {
		return
	}
	t.speaks(t.agent, event.At)
	if event.Asked.Kind == kindPlan {
		if plan := t.plans[event.At.UnixMicro()]; plan != "" {
			t.paragraph("**" + t.told(wording.Say("Plan")) + "**")
			t.paragraph(t.withoutKeys(plan))
		}
	}
	for index, question := range event.Asked.Questions {
		t.paragraph("**" + t.told(wording.Say("Question")) + ":** " + t.withoutKeys(question.Text))
		if index < len(event.Asked.Answers) {
			t.answer(question, event.Asked.Answers[index])
		}
	}
	t.paragraph(quotedText("**" + t.outcome(*event.Asked) + "**"))
	t.paragraph(quotedText(t.withoutKeys(event.Asked.Reason)))
	t.files(event.Attachments)
}

func (t *transcript) answer(question AgentQuestion, given AgentAnswer) {
	for _, choice := range given.Choices {
		if choice >= 0 && choice < int64(len(question.Choices)) {
			t.paragraph(quotedText(t.withoutKeys(question.Choices[choice].Label)))
		}
	}
	t.paragraph(quotedText(t.withoutKeys(given.Text)))
}

func (t *transcript) outcome(asked AgentAsked) string {
	isPlan := asked.Kind == kindPlan
	switch {
	case asked.Outcome == statusAllowed && isPlan:
		return t.told(wording.Say("You approved the plan."))
	case asked.Outcome == statusAllowed:
		return t.told(wording.Say("You answered."))
	case asked.Outcome == statusDenied && isPlan:
		return t.told(wording.Say("You did not approve the plan."))
	default:
		return t.told(wording.Say("It got no answer."))
	}
}

func inOneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func quotedText(text string) string {
	text = strings.Trim(text, "\n")
	if strings.TrimSpace(text) == "" {
		return ""
	}
	return "> " + strings.ReplaceAll(text, "\n", "\n> ")
}

func codeSpan(text string) string {
	text = inOneLine(text)
	mark := strings.Repeat("`", longestRun(text, '`')+1)
	if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") {
		text = " " + text + " "
	}
	return mark + text + mark
}

func longestRun(text string, letter rune) int {
	longest, run := 0, 0
	for _, one := range text {
		if one != letter {
			run = 0
			continue
		}
		run++
		longest = max(longest, run)
	}
	return longest
}

func closeFence(text string) string {
	open := ""
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		mark := line[:len(line)-len(strings.TrimLeft(line, "`"))]
		if mark == "" {
			mark = line[:len(line)-len(strings.TrimLeft(line, "~"))]
		}
		switch {
		case len(mark) < 3:
		case open == "":
			open = mark
		case strings.HasPrefix(mark, open) && line == mark:
			open = ""
		}
	}
	if open == "" {
		return text
	}
	return text + "\n" + open
}
