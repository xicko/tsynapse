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

func TestAnAgentSuggestsTheNextMessageWhenAsked(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Folder("asked"), "say done\nsuggest Run the tests")
	request.Suggests = true
	id := b.start(request)
	b.waitFor(id, "the suggestion", func(event nodelink.AgentEvent) bool { return event.SuggestedMessage != "" })
	b.say(id, "say again\nsuggest Commit this")
	b.waitFor(id, "the next suggestion", func(event nodelink.AgentEvent) bool { return event.SuggestedMessage == "Commit this" })
	if told := b.suggestions(id); !slices.Equal(told, []string{"Run the tests", "Commit this"}) {
		t.Fatalf("told %q", told)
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
	request.Suggests = true
	id := b.start(request)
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
	request.Suggests = true
	id := b.start(request)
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
		request.Suggests = true
		id := b.start(request)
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
