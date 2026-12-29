//go:build darwin || linux

package agenttest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	hookWay = "hook"
	hostWay = "host"
)

type requester interface {
	requests(ways []string)
}

type claudeAsked struct {
	tool  string
	useID string
	input json.RawMessage

	helper, kind string
}

func requestThrough(actor actor, ways string) {
	asking, able := actor.(requester)
	if !able {
		must(errors.New("this agent asks in one way only"))
	}
	asking.requests(strings.Fields(ways))
}

func (c *fakeClaude) requests(ways []string) {
	c.ways = ways
}

func (c *fakeClaude) hook() *claudeHook {
	return c.hookFor("PermissionRequest")
}

func (c *fakeClaude) hookFor(event string) *claudeHook {
	if groups := c.settings.Hooks[event]; len(groups) > 0 && len(groups[0].Hooks) > 0 {
		return &groups[0].Hooks[0]
	}
	return nil
}

func (c *fakeClaude) consult(asked claudeAsked) claudeVerdict {
	ctx, cancel := context.WithCancel(c.turning.over)
	defer cancel()
	ways, oneByOne := c.ways, len(c.ways) > 1
	if ways == nil {
		ways = []string{hookWay, hostWay}
	}
	verdicts, deciders := make(chan claudeVerdict, len(ways)), 0
	for index, way := range ways {
		for index > 0 && oneByOne && !c.isInterrupted() && !isThere(goOnFile) {
			time.Sleep(pause)
		}
		if c.isInterrupted() {
			break
		}
		switch hook := c.hook(); {
		case way == hookWay && hook != nil:
			deciders++
			go func() { verdicts <- c.askHook(ctx, *hook, asked) }()
		case way == hostWay && c.hosted:
			deciders++
			c.askHost(ctx, asked, verdicts)
		}
		if oneByOne {
			c.tell("asked the " + way)
		}
	}
	for range deciders {
		if verdict := <-verdicts; verdict.Behavior != "" {
			if verdict.Interrupt {
				c.turning.stop("aborted_tools")
			}
			return verdict
		}
	}
	return claudeVerdict{Behavior: "deny", Message: "nobody can answer"}
}

func (c *fakeClaude) askHost(ctx context.Context, asked claudeAsked, verdicts chan<- claudeVerdict) {
	answer := make(chan claudeReplied, 1)
	c.mutex.Lock()
	c.used++
	id := "req_" + strconv.Itoa(c.used)
	c.replies[id] = answer
	c.mutex.Unlock()
	c.emit(map[string]any{"type": "control_request", "request_id": id, "request": map[string]any{
		"subtype": "can_use_tool", "tool_name": asked.tool, "input": asked.input, "tool_use_id": asked.useID, "permission_suggestions": []any{}, "blocked_path": nil,
	}})
	go func() {
		select {
		case replied := <-answer:
			if replied.Subtype != "success" || replied.Response.Behavior == "" {
				must(errors.New("the host gave no verdict"))
			}
			if replied.Response.Behavior == "allow" && len(replied.Response.Input) == 0 {
				must(fmt.Errorf("%s was allowed without its input", asked.tool))
			}
			verdicts <- replied.Response
		case <-ctx.Done():
			c.emit(map[string]any{"type": "control_cancel_request", "request_id": id})
			verdicts <- claudeVerdict{}
		}
	}()
}

func (c *fakeClaude) hears(line []byte) {
	var control struct {
		Response claudeReplied `json:"response"`
	}
	must(json.Unmarshal(line, &control))
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if waiting := c.replies[control.Response.ID]; waiting != nil {
		delete(c.replies, control.Response.ID)
		waiting <- control.Response
	}
}
