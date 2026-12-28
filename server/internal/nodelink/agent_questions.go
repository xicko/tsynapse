package nodelink

import (
	"strconv"
	"strings"
)

const (
	AgentAsksQuestion = "question"
	AgentAsksPlan     = "plan"

	endNotShown = " characters at the end of this request are not shown."
)

func CutRequest(missing int, shown string) string {
	return strconv.Itoa(missing) + endNotShown + "\n" + shown
}

func IsCutRequest(summary string) bool {
	first, _, _ := strings.Cut(summary, "\n")
	missing, isNotice := strings.CutSuffix(first, endNotShown)
	if !isNotice {
		return false
	}
	_, err := strconv.ParseUint(missing, 10, 64)
	return err == nil
}

type AgentQuestion struct {
	Title    string        `json:"title,omitempty"`
	Text     string        `json:"text"`
	Choices  []AgentChoice `json:"choices,omitempty"`
	Multiple bool          `json:"multiple,omitempty"`

	TakesAttachments bool `json:"takesAttachments,omitempty"`
}

type AgentChoice struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type AgentAnswer struct {
	Choices []int64 `json:"choices,omitempty"`
	Text    string  `json:"text,omitempty"`

	Attachments []AgentAttachment `json:"attachments,omitempty"`
}
