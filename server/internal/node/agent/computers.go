package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const computerLinks = "tsynapse://devices/"

var knownDevice = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

func (r run) aboutComputers() string {
	if !knownDevice.MatchString(r.deviceID) {
		return ""
	}
	return "The owner reads your answers in the tsynapse app, often on a phone and away from this computer. " +
		"When the owner has to do something at a computer, such as answer a dialog on its screen, put a link to it in your answer: " +
		"[this computer](" + computerLinks + r.deviceID + "). The app shows buttons below it that open its screen or a terminal. " +
		"For another computer of the owner, write its Tailscale name in place of " + r.deviceID + ". " +
		"Do not add such a link when the owner has nothing to do there."
}

func joined(paragraphs ...string) string {
	var said []string
	for _, paragraph := range paragraphs {
		if strings.TrimSpace(paragraph) != "" {
			said = append(said, paragraph)
		}
	}
	return strings.Join(said, "\n\n")
}

func (c *codexConversation) learnSettings(then func()) {
	about := joined(c.run.aboutComputers(), c.run.aboutHeavyWork())
	if about == "" && len(c.run.serversOff) == 0 {
		then()
		return
	}
	c.call(readCodexSettings, map[string]any{"includeLayers": false}, func(result json.RawMessage, failure error) {
		var answer struct {
			Config *struct {
				Own string `json:"developer_instructions"`
			} `json:"config"`
		}
		var settings codexMCPSettings
		if failure == nil {
			failure = errors.Join(json.Unmarshal(result, &answer), json.Unmarshal(result, &settings))
		}
		if failure != nil && len(c.run.serversOff) > 0 {
			c.run.report.fail(fmt.Sprintf("codex cannot leave out the MCP servers that are turned off: %s", failure))
			return
		}
		if failure == nil && answer.Config != nil {
			c.instructions = joined(answer.Config.Own, about)
		}
		c.withoutServers = settings.without(c.run.serversOff)
		then()
	})
}
