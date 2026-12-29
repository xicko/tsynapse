//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"errors"
	"slices"
)

func ShortenConversation(conversation string) {
	claudeMemory(conversation).keep(remembered{Subtype: "compact_boundary"})
}

func (m memory) sinceItWasShortened() []remembered {
	lines := m.read()
	for index := range slices.Backward(lines) {
		if lines[index].Subtype != "" {
			return lines[index+1:]
		}
	}
	return lines
}

func (c *fakeClaude) rewinds(target string) map[string]any {
	lines := c.recalls().sinceItWasShortened()
	found := slices.IndexFunc(lines, func(line remembered) bool { return line.At == target })
	refused := func(reason string) map[string]any {
		return map[string]any{"rewound": false, "prefillText": nil, "error": reason, "reason": reason}
	}
	switch {
	case isMarked(elsewhereSuffix):
		return refused("open_elsewhere")
	case found < 0:
		return refused("target_not_found")
	case slices.ContainsFunc(lines[found+1:], func(line remembered) bool { return line.IsAsked }):
		return refused("stale_target")
	}
	c.recalls().keep(remembered{BackTo: target})
	return map[string]any{"rewound": true, "targetMessageUuid": target, "prefillText": lines[found].Text}
}

func withoutRewound(lines []remembered) []remembered {
	var left []remembered
	for _, line := range lines {
		if line.BackTo == "" {
			left = append(left, line)
			continue
		}
		left = left[:slices.IndexFunc(left, func(known remembered) bool { return known.At == line.BackTo })]
	}
	return left
}

func (c *fakeCodex) listTurns(frame codexFrame, params codexParams) {
	known := codexMemory(params.ThreadID)
	if !known.exists() {
		c.emit(codexRefusal(frame.ID, "thread not found"))
		return
	}
	turns := []map[string]any{}
	for _, line := range slices.Backward(known.read()) {
		if line.IsAsked {
			items := []map[string]any{{"type": "userMessage", "clientId": line.Client}}
			if line.Client == "" {
				items = []map[string]any{{"type": "agentMessage"}}
			}
			turns = append(turns, map[string]any{"id": line.At, "status": "completed", "startedAt": line.Began, "items": items})
		}
	}
	listed, next := turns, any(nil)
	if params.Cursor == "" && len(turns) > 1 {
		listed, next = turns[:1], "the rest"
	} else if params.Cursor != "" {
		listed = turns[1:]
	}
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"data": listed, "nextCursor": next}})
}

func (c *fakeCodex) revert(frame codexFrame, params codexParams) {
	if c.threadID != params.ThreadID {
		c.emit(codexRefusal(frame.ID, "thread not found"))
		return
	}
	if c.turnID != "" {
		must(errors.New("the conversation goes back while a turn runs"))
	}
	found := slices.IndexFunc(c.recalls().read(), func(line remembered) bool { return line.At == params.BeforeTurn })
	if found < 0 {
		c.emit(codexRefusal(frame.ID, "turn not found"))
		return
	}
	c.recalls().keep(remembered{BackTo: params.BeforeTurn})
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"thread": map[string]any{"id": c.threadID}}})
	c.emit(map[string]any{"method": "thread/reverted", "params": map[string]any{"threadId": c.threadID}})
}

func (c *fakeCodex) resumesOnly(frame codexFrame, params codexParams) bool {
	var asked map[string]json.RawMessage
	must(json.Unmarshal(frame.Params, &asked))
	if _, hasFolder := asked["cwd"]; hasFolder || frame.Method != "thread/resume" || !codexMemory(params.ThreadID).exists() {
		return false
	}
	c.threadID = params.ThreadID
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"thread": map[string]any{"id": c.threadID}}})
	c.goesTowardGoal()
	return true
}
