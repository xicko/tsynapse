package agents

import (
	"slices"
	"unicode/utf8"
)

const shortStep = 200

func (i StepsInput) apply(events []AgentEvent) []AgentEvent {
	if i.Steps != "short" {
		return events
	}
	for index := range events {
		event := &events[index]
		if !slices.Contains(stepKinds, event.Kind) {
			continue
		}
		text, detail := firstOf(event.Text), firstOf(event.Detail)
		event.Shortened = len(text) < len(event.Text) || len(detail) < len(event.Detail)
		event.Text, event.Detail = text, detail
	}
	return events
}

func firstOf(text string) string {
	if utf8.RuneCountInString(text) <= shortStep {
		return text
	}
	return string([]rune(text)[:shortStep])
}
