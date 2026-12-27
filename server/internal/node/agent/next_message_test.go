//go:build darwin || linux

package agent

import (
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) suggestions(id string) []string {
	var told []string
	for _, event := range b.hub.received(id) {
		if event.SuggestedMessage != "" {
			told = append(told, event.State+event.SuggestedMessage)
		}
	}
	return told
}

func (b *bench) startSuggesting(request nodelink.AgentStart) string {
	b.t.Helper()
	request.Suggests = true
	id := b.start(request)
	if opened := b.executor.find(id); opened == nil || !opened.suggests {
		b.t.Fatal("the agent started without suggestions, its program did not name the option in time")
	}
	return id
}

func TestAnAgentSuggestsTheNextMessageWhenAsked(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Folder("asked"), "say done\nsuggest Run the tests")
	id := b.startSuggesting(request)
	b.waitFor(id, "the suggestion", func(event nodelink.AgentEvent) bool { return event.SuggestedMessage != "" })
	b.say(id, "say again\nsuggest Commit this")
	b.waitFor(id, "the next suggestion", func(event nodelink.AgentEvent) bool { return event.SuggestedMessage == "Commit this" })
	if told := b.suggestions(id); !slices.Equal(told, []string{"Run the tests", "Commit this"}) {
		t.Fatalf("told %q", told)
	}
}

func TestAnAgentRestsBeforeItsSuggestionInEitherOrder(t *testing.T) {
	t.Parallel()
	const (
		suggests = `{"type":"prompt_suggestion","suggestion":"Run the tests"}`
		rests    = `{"type":"system","subtype":"session_state_changed","state":"idle"}`
	)
	for name, order := range map[string][]string{"before the word": {turnEnds, suggests, rests}, "after the word": {turnEnds, rests, suggests}} {
		report, talk, _ := converseWithClaude(t)
		for _, line := range order {
			talk.receive([]byte(line))
		}
		idle, suggested := slices.Index(report.noted, "idle"), slices.Index(report.noted, "suggested Run the tests")
		if idle < 0 || suggested < idle {
			t.Errorf("%s idle: %q", name, report.noted)
		}
	}
}

func TestNothingIsSuggestedWithoutTheWishOrTheOption(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.Outdate(claudeName)
	for _, provider := range []string{claudeName, codexName} {
		request := b.request(provider, b.computer.Folder(provider), "arguments\nsuggest Run the tests")
		request.Suggests = true
		id := b.start(request)
		b.waitForRests(id, 1)
		for _, event := range b.hub.received(id) {
			if event.SuggestedMessage != "" || strings.Contains(event.Text, claudeSuggests) {
				t.Errorf("%s was asked for suggestions: %+v", provider, event)
			}
		}
	}
	launched, err := claude{}.launch(run{policy: policyReadOnly})
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(launched.arguments, claudeSuggests) {
		t.Errorf("without the wish it starts with %q", launched.arguments)
	}
}

func TestASuggestionIsOnePlainLineOfAnAgentThatRests(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Folder("app"), "say done")
	id := b.startSuggesting(request)
	b.waitForRests(id, 1)
	opened := b.executor.find(id)
	for _, text := range []string{" \n ", strings.Repeat("a", suggestionLimit+1), " Run\n the \u202etests\u200b\x1b "} {
		opened.suggested(text)
	}
	b.say(id, "await")
	b.waitFor(id, "work", func(event nodelink.AgentEvent) bool { return event.State == stateWorking && event.Number > 3 })
	opened.suggested("Too late")
	if told := b.suggestions(id); !slices.Equal(told, []string{"Run the tests"}) {
		t.Fatalf("told %q", told)
	}
}

func (b *bench) letSuggest(id string, wanted bool) {
	b.t.Helper()
	if err := b.call(nodelink.MethodAgentCrewRole, nodelink.AgentCrewRole{SessionID: id, Run: 1, Role: nodelink.CrewNone, Suggests: wanted}, nil); err != nil && !nodelink.HasCode(err, nodelink.CodeNotFound) {
		b.t.Fatal(err)
	}
}

func TestARunningAgentSuggestsOnlyWhileTheOwnerWantsIt(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Folder("app"), "say done\nsuggest Run the tests")
	id := b.startSuggesting(request)
	b.waitFor(id, "the suggestion", func(event nodelink.AgentEvent) bool { return event.SuggestedMessage != "" })
	b.letSuggest(id, false)
	b.say(id, "say quiet\nsuggest Commit this")
	b.waitForRests(id, 2)
	b.letSuggest(id, true)
	b.say(id, "say again\nsuggest Push this")
	b.waitFor(id, "the next suggestion", func(event nodelink.AgentEvent) bool { return event.SuggestedMessage == "Push this" })
	if told := b.suggestions(id); !slices.Equal(told, []string{"Run the tests", "Push this"}) {
		t.Fatalf("told %q", told)
	}
}

func TestAProgramThatGoesOnSuggestingEndsWhenItRests(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for prompt, stillSuggests := range map[string]bool{"stiff": false, "say done": true} {
		request := b.request(claudeName, b.computer.Folder(strings.ReplaceAll(prompt, " ", "-")), prompt)
		id := b.startSuggesting(request)
		b.waitForRests(id, 1)
		opened := b.executor.find(id)
		b.letSuggest(id, false)
		if stillSuggests {
			opened.suggested("Run the tests")
		}
		until.Received(t, opened.done)
		if told := b.suggestions(id); len(told) > 0 || opened.reason != changedReason {
			t.Errorf("%s: told %q and ended with %q", prompt, told, opened.reason)
		}
	}
}
