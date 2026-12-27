package agent

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	planLimit        = 48 << 10
	questionLimit    = 4 << 10
	labelLimit       = 500
	descriptionLimit = 2 << 10
	questionsAtMost  = 10
	choicesAtMost    = 20

	unplanned    = "the plan is not approved yet, so nothing may be changed or run. Finish the plan and present it"
	planApproved = "The user approved the plan. Carry it out."
	onlyReads    = "this session may only read"
	unreadable   = "the request cannot be read"
	superseded   = "The user did not approve the plan and wrote a message instead, which follows."
)

var errUnclearQuestion = errors.New("the question cannot be shown")

type inquiry struct {
	ID       string          `json:"id"`
	Title    string          `json:"header"`
	Text     string          `json:"question"`
	Choices  []offeredChoice `json:"options"`
	Multiple bool            `json:"multiSelect"`
	Secret   bool            `json:"isSecret"`
}

type offeredChoice struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

func inquiriesIn(input json.RawMessage) ([]inquiry, error) {
	var asked struct {
		Questions []inquiry `json:"questions"`
	}
	if err := json.Unmarshal(input, &asked); err != nil {
		return nil, errUnclearQuestion
	}
	if len(asked.Questions) == 0 || len(asked.Questions) > questionsAtMost {
		return nil, errUnclearQuestion
	}
	for _, question := range asked.Questions {
		if strings.TrimSpace(readable(question.Text)) == "" || len(question.Choices) > choicesAtMost {
			return nil, errUnclearQuestion
		}
		for _, choice := range question.Choices {
			if strings.TrimSpace(readable(choice.Label)) == "" {
				return nil, errUnclearQuestion
			}
		}
	}
	return asked.Questions, nil
}

func questionAsking(inquiries []inquiry) asking {
	asked := asking{tool: nodelink.AgentAsksQuestion, kind: nodelink.AgentAsksQuestion}
	var summary []string
	for _, inquiry := range inquiries {
		question := nodelink.AgentQuestion{
			Title:    shorten.Counted(readable(inquiry.Title), labelLimit),
			Text:     shorten.Counted(readable(inquiry.Text), questionLimit),
			Multiple: inquiry.Multiple,

			TakesAttachments: true,
		}
		lines := []string{question.Text}
		for _, offered := range inquiry.Choices {
			choice := nodelink.AgentChoice{
				Label:       shorten.Counted(readable(offered.Label), labelLimit),
				Description: shorten.Counted(readable(offered.Description), descriptionLimit),
			}
			question.Choices = append(question.Choices, choice)
			line := "- " + choice.Label
			if choice.Description != "" {
				line += ": " + choice.Description
			}
			lines = append(lines, line)
		}
		asked.questions = append(asked.questions, question)
		summary = append(summary, strings.Join(lines, "\n"))
	}
	asked.summary = shortened(strings.Join(summary, "\n\n"), summaryLimit)
	return asked
}

func planAsking(plan string) asking {
	return asking{tool: nodelink.AgentAsksPlan, kind: nodelink.AgentAsksPlan, summary: shortened(readable(plan), planLimit)}
}

func repliesTo(inquiries []inquiry, decision nodelink.AgentDecision) [][]string {
	if !decision.Allowed || len(decision.Answers) != len(inquiries) {
		return nil
	}
	replies := make([][]string, 0, len(inquiries))
	for index, answer := range decision.Answers {
		var reply []string
		for _, choice := range answer.Choices {
			if choice < 0 || choice >= int64(len(inquiries[index].Choices)) {
				return nil
			}
			reply = append(reply, inquiries[index].Choices[choice].Label)
		}
		if words := strings.TrimSpace(answer.Text); words != "" {
			reply = append(reply, words)
		}
		if len(reply) == 0 {
			return nil
		}
		replies = append(replies, reply)
	}
	return replies
}

func undecided(decision nodelink.AgentDecision) string {
	if decision.Reason == "" {
		return "This question was not answered. Decide yourself, and say what you assumed."
	}
	return "This question was not answered: " + decision.Reason + ". Decide yourself, and say what you assumed."
}

func replan(reason string) string {
	return "The user did not approve the plan and wants it changed: " + reason + "\nChange nothing yet. Work the plan over and present it again."
}

func readable(text string) string {
	return strings.Map(func(character rune) rune {
		isLayout := character == '\n' || character == '\t'
		if (unicode.IsControl(character) && !isLayout) || unicode.Is(unicode.Bidi_Control, character) {
			return -1
		}
		return character
	}, strings.ToValidUTF8(text, "\uFFFD"))
}
