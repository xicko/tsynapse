package agent

import (
	"encoding/json"
	"slices"

	"github.com/xicko/tsynapse/server/internal/livetext"
)

const (
	codexAnswerPiece  = "item/agentMessage/delta"
	codexPlanPiece    = "item/plan/delta"
	codexSummaryPiece = "item/reasoning/summaryTextDelta"
	codexSummaryPart  = "item/reasoning/summaryPartAdded"
	codexThoughtPiece = "item/reasoning/textDelta"
	codexOutputPiece  = "item/commandExecution/outputDelta"
)

var codexPieces = map[string]string{
	codexAnswerPiece:  livetext.Message,
	codexPlanPiece:    livetext.Message,
	codexSummaryPiece: livetext.Thinking,
	codexSummaryPart:  livetext.Thinking,
	codexThoughtPiece: livetext.Thinking,
	codexOutputPiece:  livetext.Output,
}

type codexPiece struct {
	ThreadID string `json:"threadId"`
	ItemID   string `json:"itemId"`
	Delta    string `json:"delta"`
}

type codexDrafts struct {
	live   liveText
	open   []*draft
	source map[string]string
}

func (c *codexConversation) isOwnTurn(threadID string) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.turnID != "" && (threadID == "" || threadID == c.threadID)
}

func (c *codexConversation) streams(message codexMessage) bool {
	kind, known := codexPieces[message.Method]
	if !known {
		return false
	}
	var piece codexPiece
	if json.Unmarshal(message.Params, &piece) == nil && c.isOwnTurn(piece.ThreadID) {
		c.drafts.write(message.Method, kind, piece)
	}
	return true
}

func (d *codexDrafts) write(source, kind string, piece codexPiece) {
	known := d.find(piece.ItemID)
	if known == nil && kind == livetext.Message {
		known = d.add(piece.ItemID, kind, "")
	}
	if known == nil || known.kind != kind {
		return
	}
	if source == codexSummaryPart {
		if d.source[piece.ItemID] != codexSummaryPiece {
			return
		}
		source, piece.Delta = codexSummaryPiece, "\n\n"
	}
	if d.source == nil {
		d.source = map[string]string{}
	}
	if chosen := d.source[piece.ItemID]; chosen != "" && chosen != source {
		return
	}
	d.source[piece.ItemID] = source
	known.write(d.live, piece.Delta)
}

func (d *codexDrafts) find(itemID string) *draft {
	at := slices.IndexFunc(d.open, func(known *draft) bool { return known.key == itemID })
	if at < 0 {
		return nil
	}
	return d.open[at]
}

func (d *codexDrafts) add(itemID, kind, tool string) *draft {
	begun := &draft{key: itemID, kind: kind, tool: tool}
	d.open = append(d.open, begun)
	return begun
}

func (d *codexDrafts) begin(encoded json.RawMessage) {
	var item codexItem
	if json.Unmarshal(encoded, &item) != nil || d.find(item.ID) != nil {
		return
	}
	switch item.Type {
	case "commandExecution":
		d.add(item.ID, livetext.Output, codexCommand)
	case "reasoning":
		d.add(item.ID, livetext.Thinking, "").block = d.live.opens(livetext.Thinking, "")
	}
}

func (d *codexDrafts) take(encoded json.RawMessage) *draft {
	var item codexItem
	if json.Unmarshal(encoded, &item) != nil {
		return nil
	}
	taken := d.find(item.ID)
	d.open = slices.DeleteFunc(d.open, func(known *draft) bool { return known == taken })
	delete(d.source, item.ID)
	return taken
}

func (d *codexDrafts) leave() []*draft {
	left := d.open
	d.open, d.source = nil, nil
	return left
}
