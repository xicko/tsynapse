package agents

import (
	"slices"

	"github.com/xicko/tsynapse/server/internal/shorten"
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
		text, detail := shorten.First(event.Text, shortStep), shorten.First(event.Detail, shortStep)
		event.Shortened = len(text) < len(event.Text) || len(detail) < len(event.Detail)
		event.Text, event.Detail = text, detail
	}
	return events
}
