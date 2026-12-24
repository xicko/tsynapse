//go:build darwin || linux

package agenttest

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const goOnFile = "go-on"

type writer interface {
	think(pieces iter.Seq[string])
	write(pieces iter.Seq[string])
	print(pieces iter.Seq[string])
	abandon(pieces iter.Seq[string])
}

type turning struct {
	mutex  sync.Mutex
	over   context.Context
	cancel context.CancelFunc
	reason string
}

func (t *turning) begin() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.over, t.cancel = context.WithCancel(context.Background())
}

func (t *turning) stop(reason string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.cancel != nil && !defiant.Load() {
		t.reason = reason
		t.cancel()
	}
}

func (t *turning) isOver() bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.over != nil && t.over.Err() != nil
}

func GoOn(t *testing.T, folder string) {
	t.Helper()
	give(t, folder, goOnFile)
}

func dictate(actor actor, verb, text string) {
	dictated, able := actor.(writer)
	if !able {
		must(errors.New("this agent writes nothing"))
	}
	pieces := halves(text, actor.isInterrupted)
	switch verb {
	case "think":
		dictated.think(pieces)
	case "write":
		dictated.write(pieces)
	case "print":
		dictated.print(pieces)
	case "abandon":
		dictated.abandon(pieces)
	case "clock":
		count, err := strconv.Atoi(text)
		must(err)
		dictated.write(ticks(count))
	}
}

func words(text string) iter.Seq[string] {
	return strings.SplitAfterSeq(text, " ")
}

func halves(text string, isInterrupted func() bool) iter.Seq[string] {
	return func(yield func(string) bool) {
		before, after, waits := strings.Cut(text, "|")
		for piece := range words(strings.ReplaceAll(before, `\n`, "\n")) {
			if !yield(piece) {
				return
			}
		}
		if !waits {
			return
		}
		for !isInterrupted() && !isThere(goOnFile) {
			time.Sleep(pause)
		}
		for piece := range words(strings.ReplaceAll(after, `\n`, "\n")) {
			if !yield(piece) {
				return
			}
		}
	}
}

func ticks(count int) iter.Seq[string] {
	return func(yield func(string) bool) {
		for range count {
			if !yield(strconv.FormatInt(time.Now().UnixMicro(), 10) + " ") {
				return
			}
			time.Sleep(pause)
		}
	}
}

func (c *fakeClaude) isInterrupted() bool {
	return c.turning.isOver()
}

func (c *fakeClaude) messageID() string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return "msg_" + strconv.Itoa(c.spoken)
}

func (c *fakeClaude) obeys(line []byte) bool {
	var control struct {
		Type    string          `json:"type"`
		ID      string          `json:"request_id"`
		Request json.RawMessage `json:"request"`
	}
	var interruption struct {
		CancelQueued bool `json:"cancel_queued"`
	}
	must(json.Unmarshal(line, &control))
	if control.Type == "control_response" {
		c.hears(line)
		return true
	}
	if control.Type != "control_request" {
		return false
	}
	if control.ID == "" {
		must(errors.New("unexpected control request"))
	}
	if order := orderIn(control.Request); order.Subtype != "interrupt" {
		c.carryOut(control.ID, order)
		return true
	}
	must(json.Unmarshal(control.Request, &interruption))
	cancelled := []string{}
	for interruption.CancelQueued && len(c.input) > 0 {
		cancelled = append(cancelled, (<-c.input).UUID)
	}
	c.emit(map[string]any{"type": "control_response", "response": map[string]any{
		"subtype": "success", "request_id": control.ID, "response": map[string]any{"still_queued": []string{}, "cancelled": cancelled},
	}})
	c.turning.stop("aborted_streaming")
	return true
}

func (c *fakeClaude) event(event map[string]any) {
	if c.partial {
		c.emit(map[string]any{"type": "stream_event", "parent_tool_use_id": nil, "event": event})
	}
}

func (c *fakeClaude) dictate(kind string, pieces iter.Seq[string]) string {
	c.mutex.Lock()
	c.spoken++
	c.mutex.Unlock()
	c.event(map[string]any{"type": "message_start", "message": map[string]any{"id": c.messageID(), "role": "assistant", "content": []any{}}})
	c.event(map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": kind, kind: ""}})
	var whole strings.Builder
	for piece := range pieces {
		if c.isInterrupted() {
			break
		}
		whole.WriteString(piece)
		c.event(map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": kind + "_delta", kind: piece}})
	}
	return whole.String()
}

func (c *fakeClaude) finish(block map[string]any) {
	c.assistant(block)
	c.event(map[string]any{"type": "content_block_stop", "index": 0})
	c.event(map[string]any{"type": "message_stop"})
}

func (c *fakeClaude) think(pieces iter.Seq[string]) {
	c.finish(map[string]any{"type": "thinking", "thinking": c.dictate("thinking", pieces), "signature": "x"})
}

func (c *fakeClaude) write(pieces iter.Seq[string]) {
	c.finish(map[string]any{"type": "text", "text": c.dictate("text", pieces)})
}

func (c *fakeClaude) abandon(pieces iter.Seq[string]) {
	c.dictate("text", pieces)
}

func (c *fakeClaude) print(pieces iter.Seq[string]) {
	c.use("Read", json.RawMessage(`{"file_path":"log"}`))
	for range pieces {
		continue
	}
}

func (c *fakeCodex) isInterrupted() bool {
	return c.turning.isOver()
}

func (c *fakeCodex) obey(frame codexFrame, params codexParams) {
	if c.turnID == "" || params.TurnID != c.turnID || params.ThreadID != c.threadID {
		c.emit(map[string]any{"id": frame.ID, "error": map[string]any{"code": -32600, "message": "no active turn to interrupt"}})
		return
	}
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{}})
	c.turning.stop("")
}

func (c *fakeCodex) nextItem(name string) string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.count++
	return name + "_" + strconv.Itoa(c.count)
}

func (c *fakeCodex) dictate(method, itemID string, pieces iter.Seq[string]) (whole string, isWhole bool) {
	var written strings.Builder
	for piece := range pieces {
		if c.isInterrupted() {
			return written.String(), false
		}
		written.WriteString(piece)
		c.mutex.Lock()
		c.emit(map[string]any{"method": method, "params": map[string]any{"threadId": c.threadID, "turnId": c.turnID, "itemId": itemID, "delta": piece}})
		c.mutex.Unlock()
	}
	return written.String(), true
}

func (c *fakeCodex) think(pieces iter.Seq[string]) {
	id := c.nextItem("reasoning")
	c.item("item/started", map[string]any{"type": "reasoning", "id": id, "summary": []string{}, "content": []string{}})
	if text, isWhole := c.dictate("item/reasoning/summaryTextDelta", id, pieces); isWhole {
		c.item("item/completed", map[string]any{"type": "reasoning", "id": id, "summary": []string{text}, "content": []string{}})
	}
}

func (c *fakeCodex) write(pieces iter.Seq[string]) {
	id := c.nextItem("msg")
	c.item("item/started", map[string]any{"type": "agentMessage", "id": id, "text": ""})
	if text, isWhole := c.dictate("item/agentMessage/delta", id, pieces); isWhole {
		c.item("item/completed", map[string]any{"type": "agentMessage", "id": id, "text": text})
	}
}

func (c *fakeCodex) abandon(pieces iter.Seq[string]) {
	c.dictate("item/agentMessage/delta", c.nextItem("msg"), pieces)
}

func (c *fakeCodex) print(pieces iter.Seq[string]) {
	id := c.nextItem("item")
	item := map[string]any{"type": "commandExecution", "id": id, "command": "make", "cwd": c.limits.Folder, "status": "inProgress"}
	c.item("item/started", item)
	item["status"] = "completed"
	text, isWhole := c.dictate("item/commandExecution/outputDelta", id, pieces)
	if !isWhole {
		item["status"] = "failed"
	}
	item["aggregatedOutput"] = text
	c.item("item/completed", item)
}
