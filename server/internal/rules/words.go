package rules

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func inOneSentence(trigger RuleTrigger, name, deeds wording.Text) wording.Text {
	switch trigger.Kind {
	case core.MomentHome:
		return wording.Say("When %s comes home, %s", name, deeds)
	case core.MomentAway:
		return wording.Say("When %s leaves home, %s", name, deeds)
	case core.MomentDeviceOn:
		return wording.Say("When %s turns on, %s", name, deeds)
	case core.MomentDeviceOff:
		return wording.Say("When %s turns off, %s", name, deeds)
	case core.MomentMessage:
		return whenAMessageComes(name, trigger.Words, deeds)
	case core.MomentProblem:
		if name.IsEmpty() {
			return wording.Say("When there is a problem, %s", deeds)
		}
		return wording.Say("When %s, %s", withSmallStart(name), deeds)
	case core.MomentJobDone:
		return wording.Say("When %s is done, %s", name, deeds)
	case core.MomentJobFailed:
		return wording.Say("When %s fails, %s", name, deeds)
	case core.MomentAgentDone:
		if name.IsEmpty() {
			return wording.Say("When an agent is done, %s", deeds)
		}
		return wording.Say("When an agent on %s is done, %s", name, deeds)
	case core.MomentTag:
		return wording.Say("When %s is tapped, %s", name, deeds)
	default:
		return wording.Text{}
	}
}

func whenAMessageComes(app wording.Text, words string, deeds wording.Text) wording.Text {
	switch {
	case app.IsEmpty() && words == "":
		return wording.Say("When a message comes, %s", deeds)
	case app.IsEmpty():
		return wording.Say("When a message with “%s” comes, %s", words, deeds)
	case words == "":
		return wording.Say("When a message of %s comes, %s", app, deeds)
	default:
		return wording.Say("When a message of %s with “%s” comes, %s", app, words, deeds)
	}
}

func happens(trigger RuleTrigger, name wording.Text) string {
	whole := inOneSentence(trigger, name, wording.Text{}).String()
	return strings.TrimSuffix(strings.TrimPrefix(whole, "When "), ", ")
}

func does(action core.Action, name wording.Text) wording.Text {
	switch action.Kind {
	case core.ActionWake:
		return wording.Say("wake %s", name)
	case core.ActionRunJob:
		return wording.Say("run %s", name)
	case core.ActionRing:
		return wording.Say("ring %s", name)
	case core.ActionSendPage:
		return wording.Say("send %s", name)
	case core.ActionStartAgent:
		return wording.Say("ask an agent %s", name)
	case core.ActionPauseAgents:
		return wording.Say("pause all agents")
	case core.ActionResumeAgents:
		return wording.Say("let all agents continue")
	case core.ActionMessage:
		return wording.Say("send “%s”", name)
	default:
		return wording.Text{}
	}
}

func withSmallStart(sentence wording.Text) wording.Text {
	return sentence.Changed(func(_ wording.Language, text string) string {
		first, size := utf8.DecodeRuneInString(text)
		return string(unicode.ToLower(first)) + text[size:]
	})
}
