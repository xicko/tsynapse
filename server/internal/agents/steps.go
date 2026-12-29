package agents

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	callLimit   = 200
	aboutLimit  = 1000
	pathLimit   = 1100
	diffLimit   = 17 << 10
	diffsLimit  = 50 << 10
	mostChanges = 200

	besideIt = ": "
	belowIt  = ":\n"

	otherAction = "other"
	otherChange = "change"
)

var (
	stepKinds   = []string{kindTool, "result"}
	stepActions = []string{"run", "read", "edit", "search", "fetch", "task", otherAction}
	changeKinds = []string{"create", otherChange, "delete", "move"}
)

type AgentChange struct {
	Kind    string `json:"kind" enum:"create,change,delete,move"`
	Path    string `json:"path" doc:"Relative to the folder of the session when the file is in it"`
	From    string `json:"from,omitempty" doc:"The path before the file was moved"`
	Added   int64  `json:"added" doc:"Lines in the whole change, also when the diff is cut"`
	Removed int64  `json:"removed"`
	Diff    string `json:"diff,omitempty" doc:"The hunks of a unified diff, without file names. A hunk that starts with @@ @@ has no known line numbers"`
	Omitted int64  `json:"omitted,omitempty" doc:"How many lines at the end of the diff are left out"`
}

type diffLimits struct {
	one int
	all int
}

func describeStep(entry *store.CreateAgentEventsParams, event nodelink.AgentEvent, limits diffLimits) (holdsEdit bool, err error) {
	if !slices.Contains(stepKinds, event.Kind) {
		return false, nil
	}
	if len(event.Call) <= callLimit {
		entry.Call = storable(event.Call)
	}
	entry.Action = known(event.Action, stepActions, otherAction)
	about, _, _ := strings.Cut(storable(event.About), "\n")
	entry.About = shorten.To(about, aboutLimit)
	if len(event.Changes) == 0 {
		return false, nil
	}
	changes := boundedChanges(event.Changes, limits)
	if entry.Changes, err = json.Marshal(changes); err != nil {
		return false, fmt.Errorf("encode the changes of an agent: %w", err)
	}
	return event.Kind == "result" && holdTheEdit(changes), nil
}

func known(name string, names []string, other string) string {
	if name == "" || slices.Contains(names, name) {
		return name
	}
	return other
}

func boundedChanges(changes []nodelink.AgentChange, limits diffLimits) []AgentChange {
	changes = changes[:min(len(changes), mostChanges)]
	bounded := make([]AgentChange, 0, len(changes))
	room := limits.all
	for _, change := range changes {
		kept := toChange(change, min(limits.one, room))
		room -= len(kept.Diff)
		bounded = append(bounded, kept)
	}
	return bounded
}

func toChange(change nodelink.AgentChange, limit int) AgentChange {
	diff, omitted := storable(change.Diff), max(change.Omitted, 0)
	if len(diff) > limit {
		omitted += int64(strings.Count(diff, "\n")) + 1
		diff = ""
	}
	return AgentChange{
		Kind:    changeKind(change.Kind),
		Path:    shorten.To(storable(change.Path), pathLimit),
		From:    shorten.To(storable(change.From), pathLimit),
		Added:   max(change.Added, 0),
		Removed: max(change.Removed, 0),
		Diff:    diff,
		Omitted: omitted,
	}
}

func changeKind(name string) string {
	return cmp.Or(known(name, changeKinds, otherChange), otherChange)
}

func toEvent(row store.AgentEvent) (AgentEvent, error) {
	event := AgentEvent{
		Sequence: row.Sequence,
		Kind:     row.Kind,
		Text:     row.Body,
		Tool:     row.Tool,
		Detail:   row.Detail,
		Call:     row.Call,
		Action:   row.Action,
		About:    row.About,
		At:       row.At,
		Forkable: row.Kind == kindState && row.Place != "",

		Rewindable: row.Kind == kindPrompt && row.Detail == "" && row.Place != "" && row.Begins,
	}
	if row.Kind == kindPrompt && row.Detail == crewPrompt {
		event.News = newsIn(row.Body)
	}
	if row.Starts != nil {
		event.HelperID = row.Starts.String()
	}
	if row.LeftOut != nil {
		event.LeftOut = *row.LeftOut
	}
	if row.Asked != nil {
		if err := json.Unmarshal(row.Asked, &event.Asked); err != nil {
			return AgentEvent{}, fmt.Errorf("read what an agent asked: %w", err)
		}
	}
	if row.Changes == nil {
		return event, nil
	}
	if err := json.Unmarshal(row.Changes, &event.Changes); err != nil {
		return AgentEvent{}, fmt.Errorf("read the changes of an agent: %w", err)
	}
	return event, nil
}

func quoting(ours, theirs string) string {
	if theirs == "" {
		return ours
	}
	return ours + besideIt + theirs
}

func (e AgentEvent) ToldIn(reader wording.Language) any {
	switch {
	case e.Kind == kindError:
		e.Text = toldBefore(belowIt, e.Text, reader)
	case e.Kind == kindState && e.Tool != "":
		e.Detail = toldBefore(besideIt, e.Detail, reader)
	case e.Kind == kindState:
		e.Detail = wording.Known(e.Detail).In(reader)
	case len(e.News) > 0:
		e.News = slices.Clone(e.News)
		for index, news := range e.News {
			e.News[index].Reason = wording.Known(news.Reason).In(reader)
		}
	}
	return e
}

func (a AgentApproval) ToldIn(reader wording.Language) any {
	if a.DecidedBy == "" {
		a.Reason = wording.Known(a.Reason).In(reader)
	}
	return a
}

func toldBefore(theirs, text string, reader wording.Language) string {
	ours, quoted, isQuoting := strings.Cut(text, theirs)
	ours = wording.Known(ours).In(reader)
	if !isQuoting {
		return ours
	}
	return ours + theirs + quoted
}
