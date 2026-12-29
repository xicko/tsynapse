package agent

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	goalMessage   = "/goal"
	goalPause     = "pause"
	goalResume    = "resume"
	goalLongest   = 4000
	goalShown     = 120
	goalGap       = 5 * time.Second
	goalContinues = "Continue working toward the goal: "

	goalActive   = "active"
	goalPaused   = "paused"
	goalComplete = "complete"

	noGoalDetail = "no goal is set"
)

var (
	goalClears = []string{"clear", "stop", "off", "reset", "none", "cancel"}

	goalStates = map[string]string{
		goalActive:      "the goal is not reached yet: %s",
		goalPaused:      "the goal is paused: %s",
		goalComplete:    "the goal is reached: %s",
		"blocked":       "the agent needs your help to reach the goal: %s",
		"usageLimited":  "the usage limit stopped the work on the goal: %s",
		"budgetLimited": "the goal used all of its tokens: %s",
	}
)

type codexGoal struct {
	Objective string `json:"objective"`
	Status    string `json:"status"`
}

func (g *codexGoal) told(pattern string) string {
	return fmt.Sprintf(pattern, shorten.Line(g.Objective, goalShown))
}

type codexAim struct {
	goal    *codexGoal
	next    map[string]any
	asked   bool
	rests   bool
	waiting *time.Timer
}

func (a *codexAim) isActive() bool {
	return a.goal != nil && a.goal.Status == goalActive
}

func (a *codexAim) begins() {
	a.rests = false
	a.leave()
}

func (a *codexAim) leave() {
	if a.waiting != nil {
		a.waiting.Stop()
		a.waiting = nil
	}
}

func (p prompt) goal() (wish string, isGoal bool) {
	rest, isGoal := strings.CutPrefix(strings.TrimSpace(p.text), goalMessage)
	if !isGoal || rest != "" && !unicode.IsSpace([]rune(rest)[0]) {
		return "", false
	}
	wish = strings.TrimSpace(rest)
	return wish, wish != "" || len(p.attached) == 0
}

func (p prompt) beginsNoTurn() bool {
	wish, isGoal := p.goal()
	word := strings.ToLower(wish)
	return p.isCompaction() || isGoal && (wish == "" || word == goalPause || slices.Contains(goalClears, word))
}

func (c *codexConversation) direct(said prompt, wish string) {
	c.busy = true
	switch word := strings.ToLower(wish); {
	case wish == "":
		c.asksGoal(func(goal *codexGoal) {
			c.run.report.tells(goal.told(goalStates[goal.Status]))
			c.goesOn()
		})
	case slices.Contains(goalClears, word):
		c.clearsGoal()
	case word == goalPause:
		c.setsGoal(map[string]any{"status": goalPaused})
	case word == goalResume:
		c.asksGoal(func(goal *codexGoal) {
			c.pursues(said, prompt{text: goalContinues + goal.Objective}, map[string]any{"status": goalActive})
		})
	default:
		objective := withList(wish, filesHeading, said.attached)
		if utf8.RuneCountInString(objective) > goalLongest {
			c.run.report.problem(fmt.Sprintf("a goal has at most %d characters", goalLongest))
			c.goesOn()
			return
		}
		c.pursues(said, prompt{text: wish, attached: said.attached, preface: said.preface}, map[string]any{"objective": objective, "status": goalActive})
	}
}

func (c *codexConversation) goesOn() {
	c.busy = false
	c.advance()
	c.rest()
}

func (c *codexConversation) pursues(said, meant prompt, goal map[string]any) {
	if c.turnID != "" {
		c.setsGoal(goal)
		return
	}
	c.aim.next = goal
	c.starts(said, meant)
}

func (c *codexConversation) asksGoal(then func(goal *codexGoal)) {
	c.call("thread/goal/get", map[string]any{"threadId": c.threadID}, func(result json.RawMessage, failure error) {
		var answer struct {
			Goal *codexGoal `json:"goal"`
		}
		if failure == nil {
			failure = json.Unmarshal(result, &answer)
		}
		if failure != nil {
			c.missesGoal(failure)
			return
		}
		c.aim.goal = answer.Goal
		if answer.Goal == nil {
			c.run.report.tells(noGoalDetail)
			c.goesOn()
			return
		}
		then(answer.Goal)
	})
}

func (c *codexConversation) setsGoal(params map[string]any) {
	c.busy, c.aim.asked = true, true
	if _, isNew := params["objective"]; !isNew {
		c.tellsGoal(params)
		return
	}
	c.call("thread/goal/clear", map[string]any{"threadId": c.threadID, "origin": "user"}, func(json.RawMessage, error) {
		c.aim.goal = nil
		c.tellsGoal(params)
	})
}

func (c *codexConversation) tellsGoal(params map[string]any) {
	params["threadId"], params["origin"] = c.threadID, "user"
	c.call("thread/goal/set", params, func(result json.RawMessage, failure error) {
		c.aim.asked = false
		var answer struct {
			Goal *codexGoal `json:"goal"`
		}
		if failure == nil {
			failure = json.Unmarshal(result, &answer)
		}
		if failure != nil {
			c.missesGoal(failure)
			return
		}
		c.hears(answer.Goal, true)
		c.goesOn()
	})
}

func (c *codexConversation) clearsGoal() {
	c.call("thread/goal/clear", map[string]any{"threadId": c.threadID, "origin": "user"}, func(result json.RawMessage, failure error) {
		var answer struct {
			Cleared bool `json:"cleared"`
		}
		if failure == nil {
			failure = json.Unmarshal(result, &answer)
		}
		switch {
		case failure != nil:
			c.missesGoal(failure)
			return
		case !answer.Cleared:
			c.run.report.tells(noGoalDetail)
		default:
			c.hears(nil, true)
		}
		c.goesOn()
	})
}

func (c *codexConversation) missesGoal(failure error) {
	c.run.report.problem(fmt.Sprintf("codex did not take the goal. %s", shorten.Line(failure.Error(), nameLimit)))
	c.goesOn()
}

func (c *codexConversation) hears(goal *codexGoal, isNews bool) {
	previous := c.aim.goal
	c.aim.goal = goal
	switch {
	case goal == nil && previous == nil:
	case goal == nil:
		c.run.report.tells(previous.told("the goal is removed: %s"))
	case previous != nil && *previous == *goal:
	case goal.Status == goalActive:
		c.aim.rests = false
		isSame := previous != nil && previous.Objective == goal.Objective && previous.Status != goalComplete
		switch {
		case isSame:
			c.run.report.tells(goal.told("the agent continues with the goal: %s"))
		case isNews:
			c.run.report.tells(goal.told("the goal is set: %s"))
		}
	case previous != nil || isNews:
		if pattern := goalStates[goal.Status]; pattern != "" {
			c.run.report.tells(goal.told(pattern))
		}
	}
}

func (c *codexConversation) goalChanged(params json.RawMessage) {
	var told struct {
		TurnID string     `json:"turnId"`
		Goal   *codexGoal `json:"goal"`
	}
	if json.Unmarshal(params, &told) == nil && told.Goal != nil {
		c.hears(told.Goal, told.TurnID != "" || c.aim.asked)
	}
}

func (c *codexConversation) goalCleared() {
	if !c.aim.asked {
		c.hears(nil, true)
	}
}

func (c *codexConversation) awaitsTurn() bool {
	if !c.aim.isActive() || c.aim.rests || c.run.isPlanning() {
		c.aim.leave()
		return false
	}
	if c.aim.waiting != nil {
		return true
	}
	var waiting *time.Timer
	waiting = time.AfterFunc(goalGap*slowness, func() {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		if c.aim.waiting == waiting {
			c.aim.waiting, c.aim.rests = nil, true
			c.rest()
		}
	})
	c.aim.waiting = waiting
	return true
}
