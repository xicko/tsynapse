package agent

import (
	"encoding/json"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (c *codexConversation) advance() {
	if c.threadID == "" || c.busy || len(c.queue) == 0 {
		return
	}
	if _, isGoal := c.queue[0].goal(); c.turnID != "" && !c.steering && !isGoal {
		return
	}
	said := c.queue[0]
	if said.isCompaction() && c.turnID != "" {
		return
	}
	c.queue = c.queue[1:]
	if said.asksForNoLoop() {
		c.run.report.tells(loopUsage)
		c.goesOn()
		return
	}
	if wish, isGoal := said.goal(); isGoal {
		c.direct(said, wish)
		return
	}
	if said.isCompaction() {
		c.compact()
		return
	}
	if c.turnID == "" {
		c.starts(said, said)
		return
	}
	c.busy = true
	params := map[string]any{"threadId": c.threadID, "input": codexInputs(said), "expectedTurnId": c.turnID}
	c.names(said, params)
	stops := c.stops
	c.call("turn/steer", params, func(_ json.RawMessage, failure error) { c.steered(said, stops, failure) })
}

func (c *codexConversation) starts(said, meant prompt) {
	c.busy = true
	params := map[string]any{"threadId": c.threadID, "input": codexInputs(meant)}
	c.choose(params)
	c.guide(params)
	c.expects(params)
	c.names(said, params)
	c.begin(said, params)
}

func (c *codexConversation) started(result json.RawMessage, failure error) {
	c.busy = false
	var answer struct {
		Turn codexTurn `json:"turn"`
	}
	if failure == nil {
		failure = json.Unmarshal(result, &answer)
	}
	if failure != nil {
		c.run.report.fail(fmt.Sprintf("codex did not start the turn: %s", failure))
		return
	}
	c.tellsRunning()
	if c.aim.next == nil && c.aim.goal != nil && c.aim.goal.Status == goalLimited {
		c.aim.next = map[string]any{"status": goalActive}
	}
	if goal := c.aim.next; goal != nil {
		c.aim.next = nil
		c.setsGoal(goal)
	}
	c.follow(answer.Turn.ID)
}

func (c *codexConversation) steered(said prompt, stops int, failure error) {
	c.busy = false
	if failure != nil {
		c.putBack(said, stops)
		c.steering = false
	}
	c.advance()
	c.rest()
}

func (c *codexConversation) follow(turnID string) {
	if turnID == "" || turnID == c.finished {
		return
	}
	if c.turnID != turnID {
		c.steering = true
	}
	c.turnID = turnID
	c.aim.begins()
	c.run.report.working()
	c.advance()
}

func (c *codexConversation) complete(turn codexTurn) {
	c.finished = turn.ID
	c.turnID = ""
	c.steering = true
	halted := c.halting || c.stopping
	c.halting, c.stopping = false, false
	c.aim.rests = turn.Status != "completed"
	c.leaveDrafts(turn.Status == "interrupted")
	if turn.Status == "failed" {
		reason := "codex ended the turn with an error"
		if turn.Error != nil && turn.Error.Message != "" {
			reason = turn.Error.Message
		}
		if c.isLimited(turn) {
			c.restUntilReset(reason)
			return
		}
		if turn.Error != nil && string(turn.Error.Info) == overloadedInCodex {
			c.run.report.failOverloaded(reason)
			return
		}
		c.run.report.fail(reason)
		return
	}
	if turn.Status == "interrupted" && !halted {
		c.run.report.problem("the turn was interrupted")
	}
	if halted && c.awaitsTurn() {
		c.stopping = true
		return
	}
	if halted {
		c.run.report.idle()
	}
	if turn.Status == "completed" && !halted {
		c.run.report.answered(&nodelink.AgentAnswerPlace{Conversation: c.threadID, At: turn.ID})
		c.presents()
		c.haltsGoal()
	}
	c.advance()
	c.rest()
}

func (c *codexConversation) rest() {
	if c.turnID == "" && !c.busy && len(c.queue) == 0 && c.plan.withdraw == nil && !c.awaitsTurn() {
		c.stopping = false
		c.tellsBehind()
		c.run.report.idle()
	}
}
