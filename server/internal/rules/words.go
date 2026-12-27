package rules

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/core"
)

func happens(trigger RuleTrigger, name string) string {
	switch trigger.Kind {
	case core.MomentHome:
		return name + " comes home"
	case core.MomentAway:
		return name + " leaves home"
	case core.MomentDeviceOn:
		return name + " goes on"
	case core.MomentDeviceOff:
		return name + " goes off"
	case core.MomentMessage:
		parts := []string{"a message"}
		if name != "" {
			parts = append(parts, "of "+name)
		}
		if trigger.Words != "" {
			parts = append(parts, "with “"+trigger.Words+"”")
		}
		return strings.Join(append(parts, "comes"), " ")
	case core.MomentProblem:
		if name == "" {
			return "there is a problem"
		}
		return withSmallStart(name)
	case core.MomentJobDone:
		return name + " is done"
	case core.MomentJobFailed:
		return name + " fails"
	case core.MomentAgentDone:
		if name == "" {
			return "an agent is done"
		}
		return "an agent on " + name + " is done"
	case core.MomentTag:
		return name + " is tapped"
	default:
		return ""
	}
}

func does(action core.Action, name string) string {
	switch action.Kind {
	case core.ActionWake:
		return "wake " + name
	case core.ActionRunJob:
		return "run " + name
	case core.ActionRing:
		return "ring " + name
	case core.ActionSendPage:
		return "send " + name
	case core.ActionStartAgent:
		return "ask an agent " + name
	case core.ActionPauseAgents:
		return "pause " + name
	case core.ActionResumeAgents:
		return "let " + name + " go on"
	case core.ActionMessage:
		return "send “" + name + "”"
	default:
		return ""
	}
}

func inOneSentence(happens string, deeds []string) string {
	last := len(deeds) - 1
	before := strings.Join(deeds[:last], ", ")
	if before != "" {
		before += " and "
	}
	return "When " + happens + ", " + before + deeds[last]
}

func withSmallStart(sentence string) string {
	first, size := utf8.DecodeRuneInString(sentence)
	return string(unicode.ToLower(first)) + sentence[size:]
}
