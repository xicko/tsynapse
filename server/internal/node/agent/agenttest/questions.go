//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const changing = "changing "

type asker interface {
	ask(questions json.RawMessage)
	plan(text, after string)
}

func consult(actor actor, verb, text, after string) {
	asking, able := actor.(asker)
	if !able {
		must(errors.New("this agent asks nothing"))
	}
	if verb == "ask" {
		asking.ask(json.RawMessage(text))
		return
	}
	asking.plan(strings.ReplaceAll(text, `\n`, "\n"), after)
}

func answersLine(answers map[string]string) string {
	encoded, err := json.Marshal(answers)
	must(err)
	return "answers " + string(encoded)
}

type claudeVerdict struct {
	Behavior    string          `json:"behavior"`
	Message     string          `json:"message"`
	Interrupt   bool            `json:"interrupt"`
	Input       json.RawMessage `json:"updatedInput"`
	Permissions []struct {
		Type        string `json:"type"`
		Mode        string `json:"mode"`
		Destination string `json:"destination"`
	} `json:"updatedPermissions"`
}

type claudeReplied struct {
	Subtype  string        `json:"subtype"`
	ID       string        `json:"request_id"`
	Response claudeVerdict `json:"response"`
}

func (c *fakeClaude) interact(tool string, input map[string]any) (verdict claudeVerdict, isOffered bool) {
	if !c.hosted || !c.offers(tool) {
		c.say(tool + " does not exist")
		return claudeVerdict{}, false
	}
	encoded, err := json.Marshal(input)
	must(err)
	c.mutex.Lock()
	c.used++
	id := fmt.Sprintf("toolu_%d", c.used)
	c.mutex.Unlock()
	c.assistant(map[string]any{"type": "tool_use", "id": id, "name": tool, "input": input})
	verdict = c.consult(claudeAsked{tool: tool, useID: id, input: encoded})
	c.emit(map[string]any{"type": "user", "parent_tool_use_id": nil, "message": map[string]any{"role": "user", "content": []any{
		map[string]any{"type": "tool_result", "tool_use_id": id, "content": tool + " finished", "is_error": verdict.Behavior != "allow"},
	}}})
	return verdict, true
}

func (c *fakeClaude) ask(questions json.RawMessage) {
	verdict, isOffered := c.interact("AskUserQuestion", map[string]any{"questions": questions})
	switch {
	case !isOffered || c.isInterrupted():
	case verdict.Behavior == "allow":
		var input struct {
			Questions json.RawMessage   `json:"questions"`
			Answers   map[string]string `json:"answers"`
		}
		must(json.Unmarshal(verdict.Input, &input))
		if string(input.Questions) != string(questions) {
			must(errors.New("the questions came back changed"))
		}
		c.say(answersLine(input.Answers))
	default:
		c.say("unanswered " + verdict.Message)
	}
}

func (c *fakeClaude) plan(text, after string) {
	for !c.isInterrupted() {
		verdict, isOffered := c.interact("ExitPlanMode", map[string]any{"plan": text, "planFilePath": "/plans/plan.md"})
		switch {
		case !isOffered || c.isInterrupted():
			return
		case verdict.Behavior == "allow":
			c.mode = "default"
			for _, permission := range verdict.Permissions {
				if permission.Type == "setMode" && permission.Destination == "session" {
					c.mode = permission.Mode
				}
			}
			perform(c, after)
			return
		}
		c.say(changing + strings.ReplaceAll(verdict.Message, "\n", " "))
		text += " again"
		if len(c.input) > 0 {
			text = c.await()
		}
	}
}

type codexGuidance struct {
	Capabilities struct {
		Experimental bool `json:"experimentalApi"`
	} `json:"capabilities"`
	Config        map[string]json.RawMessage `json:"config"`
	Collaboration *struct {
		Mode     string `json:"mode"`
		Settings struct {
			Model string `json:"model"`
		} `json:"settings"`
	} `json:"collaborationMode"`
	Policy *struct {
		Type string `json:"type"`
	} `json:"sandboxPolicy"`
}

type codexPlanning struct {
	experimental bool
	asks         bool
	mode         string
	text         string
	after        string
}

var codexSandboxes = map[string]string{"read-only": "readOnly", "workspace-write": "workspaceWrite"}

func (c *fakeCodex) guided(params codexParams) error {
	if params.Collaboration != nil {
		if !c.planning.experimental {
			return errors.New("turn/start.collaborationMode requires experimentalApi capability")
		}
		if params.Collaboration.Settings.Model == "" {
			return errors.New("the settings have no model")
		}
		c.planning.mode = params.Collaboration.Mode
	}
	if params.Policy != nil {
		for sandbox, policy := range codexSandboxes {
			if policy == params.Policy.Type {
				c.limits.Sandbox = sandbox
			}
		}
	}
	return nil
}

func (c *fakeCodex) follows(script string) {
	planned := c.planning
	switch {
	case planned.text == "", script == compactPrompt:
		perform(c, script)
	case planned.mode == "plan":
		c.say(changing + strings.ReplaceAll(script, "\n", " "))
		c.plan(planned.text+" again", planned.after)
	default:
		c.planning.text = ""
		perform(c, planned.after)
	}
}

func (c *fakeCodex) plan(text, after string) {
	if c.planning.mode != "plan" {
		c.say("this is not plan mode")
		return
	}
	c.planning.text, c.planning.after = text, after
	c.item("item/completed", map[string]any{"type": "plan", "id": c.nextItem("plan"), "text": text})
}

func (c *fakeCodex) ask(questions json.RawMessage) {
	if c.planning.mode != "plan" && !c.planning.asks {
		c.say("request_user_input is unavailable")
		return
	}
	var asked []map[string]any
	must(json.Unmarshal(questions, &asked))
	texts := map[string]string{}
	for index, question := range asked {
		id := "q" + strconv.Itoa(index+1)
		text, _ := question["question"].(string)
		question["id"], question["isOther"], texts[id] = id, true, text
		delete(question, "multiSelect")
		if question["isSecret"] == nil {
			question["isSecret"] = false
		}
	}
	reply := c.request("item/tool/requestUserInput", map[string]any{
		"itemId": c.nextItem("call"), "threadId": c.threadID, "turnId": c.turnID, "isBlocking": true, "autoResolutionMs": nil, "questions": asked,
	})
	if reply == nil {
		return
	}
	var answered struct {
		Answers map[string]struct {
			Answers []string `json:"answers"`
		} `json:"answers"`
	}
	must(json.Unmarshal(reply, &answered))
	answers := map[string]string{}
	for id, answer := range answered.Answers {
		answers[texts[id]] = strings.Join(answer.Answers, ", ")
	}
	c.say(answersLine(answers))
}
