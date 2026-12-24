package agent

import (
	"encoding/json"
	"slices"
	"strconv"

	"github.com/xicko/tsynapse/server/internal/livetext"
)

var claudeKinds = map[string]string{"text": livetext.Message, "thinking": livetext.Thinking}

type claudeStream struct {
	Parent *string `json:"parent_tool_use_id"`
	Event  struct {
		Type    string        `json:"type"`
		Index   int           `json:"index"`
		Block   claudePiece   `json:"content_block"`
		Delta   claudePiece   `json:"delta"`
		Message claudeWriting `json:"message"`
	} `json:"event"`
}

type claudeWriting struct {
	ID string `json:"id"`
}

type claudePiece struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Thinking string `json:"thinking"`
}

type claudeDrafts struct {
	live      liveText
	messageID string
	open      []*draft
}

func (d *claudeDrafts) stream(line []byte) {
	var told claudeStream
	if json.Unmarshal(line, &told) != nil || told.Parent != nil {
		return
	}
	event := told.Event
	key := strconv.Itoa(event.Index)
	at := slices.IndexFunc(d.open, func(known *draft) bool { return known.key == key })
	switch {
	case event.Type == "message_start":
		d.begin(event.Message.ID)
	case event.Type == "content_block_start" && at < 0:
		d.start(key, event.Block)
	case event.Type == "content_block_delta" && at >= 0:
		d.open[at].write(d.live, event.Delta.Text+event.Delta.Thinking)
	case event.Type == "content_block_stop" && at >= 0 && d.open[at].kind == livetext.Thinking:
		d.open[at].drop(d.live)
		d.open = slices.Delete(d.open, at, at+1)
	}
}

func (d *claudeDrafts) begin(messageID string) {
	for _, abandoned := range d.open {
		abandoned.drop(d.live)
	}
	d.messageID, d.open = messageID, nil
}

func (d *claudeDrafts) start(key string, piece claudePiece) {
	kind := claudeKinds[piece.Type]
	if kind == "" {
		return
	}
	begun := &draft{key: key, kind: kind}
	if kind == livetext.Thinking {
		begun.block = d.live.opens(kind, "")
	}
	begun.write(d.live, piece.Text+piece.Thinking)
	d.open = append(d.open, begun)
}

func (d *claudeDrafts) take(messageID string) *draft {
	at := slices.IndexFunc(d.open, func(known *draft) bool { return known.kind == livetext.Message && known.block != "" })
	if at < 0 || messageID != d.messageID {
		return nil
	}
	taken := d.open[at]
	d.open = slices.Delete(d.open, at, at+1)
	return taken
}

func (d *claudeDrafts) leave() []*draft {
	left := d.open
	d.open = nil
	return left
}
