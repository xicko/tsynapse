package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	kindPermission = "permission"
	kindQuestion   = nodelink.AgentAsksQuestion
	kindPlan       = nodelink.AgentAsksPlan

	readOnlyPolicy = "read_only"

	planWanted   = "wanted"
	planApproved = "approved"

	answerAction      = "agent.answer"
	approvePlanAction = "agent.approve_plan"

	withdrawnOutcome = "withdrawn"

	questionsAtMost = 10
	choicesAtMost   = 20
	questionLimit   = 5000
	choiceLimit     = 3000
)

var (
	errNeedsAnswers  = errors.New("the agent asks a question: answer each part of it, or say no")
	errCutRequest    = errors.New("the request is too long to show in full, so it can only be denied")
	errWrongAnswers  = errors.New("the answers do not fit the question")
	errOnlyWords     = errors.New(core.TooOld(core.ThisComputer, "take pictures and files in an answer"))
	errNothingToPlan = errors.New("a session that may only read changes nothing, so it cannot start with a plan")
	errCannotPlan    = errors.New(core.TooOld(core.ThisComputer, "start with a plan"))
)

type AgentQuestion struct {
	Title    string        `json:"title,omitempty" doc:"A word or two about the question"`
	Text     string        `json:"text"`
	Choices  []AgentChoice `json:"choices" nullable:"false"`
	Multiple bool          `json:"multiple" doc:"True when several choices can be taken"`

	TakesAttachments bool `json:"takesAttachments,omitempty" doc:"True when pictures and files can go with the answer. An older node does not take them"`
}

type AgentChoice struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type AgentAnswer struct {
	Choices []int64 `json:"choices,omitempty" nullable:"false" maxItems:"20" uniqueItems:"true" doc:"The positions of the taken choices. The first is 0"`
	Text    string  `json:"text,omitempty" maxLength:"4000" doc:"An answer in own words, in place of a choice, or together with choices when several can be taken"`

	Attachments []string `json:"attachments,omitempty" nullable:"false" maxItems:"20" uniqueItems:"true" doc:"The ids of uploaded pictures and files that belong to this answer, at most 20 for all answers together. They may go with a choice, with a text or alone. The event of the answer describes them"`
}

type AgentAsked struct {
	Kind      string          `json:"kind" enum:"question,plan"`
	Outcome   string          `json:"outcome" enum:"allowed,denied,expired,withdrawn" doc:"Allowed means answered, or an approved plan"`
	Reason    string          `json:"reason,omitempty" doc:"What was said instead of an answer, or how the plan should change" translate:"no"`
	Questions []AgentQuestion `json:"questions,omitempty" nullable:"false"`
	Answers   []AgentAnswer   `json:"answers,omitempty" nullable:"false" doc:"One for each question"`
}

func questionsOf(asked nodelink.AgentApproval) (kind string, encoded []byte, err error) {
	invalid := nodelink.Errorf(nodelink.CodeInvalid, "the question of the agent is not valid")
	switch asked.Kind {
	case "":
		return kindPermission, nil, nil
	case kindPlan:
		return kindPlan, nil, nil
	case kindQuestion:
	default:
		return "", nil, invalid
	}
	if len(asked.Questions) == 0 || len(asked.Questions) > questionsAtMost {
		return "", nil, invalid
	}
	questions := make([]AgentQuestion, 0, len(asked.Questions))
	for _, given := range asked.Questions {
		question := AgentQuestion{
			Title:    shorten.Line(given.Title, toolLimit),
			Text:     shorten.To(storable(given.Text), questionLimit),
			Choices:  make([]AgentChoice, 0, len(given.Choices)),
			Multiple: given.Multiple,

			TakesAttachments: given.TakesAttachments,
		}
		for _, choice := range given.Choices {
			question.Choices = append(question.Choices, AgentChoice{
				Label:       shorten.To(storable(choice.Label), choiceLimit),
				Description: shorten.To(storable(choice.Description), choiceLimit),
			})
		}
		if strings.TrimSpace(question.Text) == "" || len(question.Choices) > choicesAtMost {
			return "", nil, invalid
		}
		questions = append(questions, question)
	}
	encoded, err = json.Marshal(questions)
	if err != nil {
		return "", nil, fmt.Errorf("encode the questions of an agent: %w", err)
	}
	return kindQuestion, encoded, nil
}

func read[Item any](encoded []byte) ([]Item, error) {
	if encoded == nil {
		return nil, nil
	}
	var items []Item
	if err := json.Unmarshal(encoded, &items); err != nil {
		return nil, fmt.Errorf("read what an agent asked: %w", err)
	}
	return items, nil
}

func (a answer) fits(asked store.AgentApproval) error {
	if a.allow && asked.Kind != kindQuestion && nodelink.IsCutRequest(asked.Summary) {
		return errCutRequest
	}
	if a.forSession && (!a.allow || !asked.Repeatable) {
		return errNotRepeatable
	}
	if len(a.always) > 0 && (!a.allow || a.forSession || asked.Kind != kindPermission || len(asked.Dangers) > 0) {
		return errNeverAlways
	}
	if asked.Kind != kindQuestion || !a.allow {
		if len(a.answers) > 0 {
			return errWrongAnswers
		}
		return nil
	}
	questions, err := read[AgentQuestion](asked.Questions)
	if err != nil {
		return err
	}
	if len(a.answers) == 0 {
		return errNeedsAnswers
	}
	if len(a.answers) != len(questions) {
		return errWrongAnswers
	}
	for index, given := range a.answers {
		if err := given.fits(questions[index]); err != nil {
			return err
		}
	}
	if len(attachmentsIn(a.answers)) > attachmentsAtMost {
		return errWrongAnswers
	}
	return nil
}

func attachmentsIn(answers []AgentAnswer) []uuid.UUID {
	var attachments []uuid.UUID
	for _, answer := range answers {
		for _, text := range answer.Attachments {
			if id, err := uuid.Parse(text); err == nil {
				attachments = append(attachments, id)
			}
		}
	}
	return attachments
}

func (a AgentAnswer) fits(question AgentQuestion) error {
	count := len(a.Choices)
	if a.Text != "" {
		count++
	}
	isUnknown := func(choice int64) bool { return choice < 0 || choice >= int64(len(question.Choices)) }
	switch {
	case count == 0 && len(a.Attachments) == 0:
		return errNeedsAnswers
	case len(a.Attachments) > 0 && !question.TakesAttachments:
		return errOnlyWords
	case count > 1 && !question.Multiple, slices.ContainsFunc(a.Choices, isUnknown):
		return errWrongAnswers
	}
	return nil
}

func (a answer) repeats(current store.AgentApproval) (bool, error) {
	if current.Status != a.status() || (a.forSession && !current.ForSession) || (len(a.always) > 0 && current.RuleID == nil) {
		return false, nil
	}
	answers, err := read[AgentAnswer](current.Answers)
	if err != nil {
		return false, err
	}
	return len(answers) == len(a.answers) && (len(answers) == 0 || reflect.DeepEqual(answers, a.answers)), nil
}

func (a answer) encoded() ([]byte, error) {
	if len(a.answers) == 0 {
		return nil, nil
	}
	encoded, err := json.Marshal(a.answers)
	if err != nil {
		return nil, fmt.Errorf("encode the answers to an agent: %w", err)
	}
	return encoded, nil
}

func answersFrom(given []AgentAnswer) ([]AgentAnswer, error) {
	answers := make([]AgentAnswer, 0, len(given))
	for index, answer := range given {
		attachments, err := core.ParseIDs(fmt.Sprintf("body.answers[%d].attachments", index), answer.Attachments)
		if err != nil {
			return nil, err
		}
		kept := AgentAnswer{Choices: slices.Sorted(slices.Values(answer.Choices)), Text: strings.TrimSpace(storable(answer.Text))}
		for _, id := range attachments {
			kept.Attachments = append(kept.Attachments, id.String())
		}
		answers = append(answers, kept)
	}
	return answers, nil
}

func (s *Service) carryAnswers(ctx context.Context, approval store.AgentApproval) ([]nodelink.AgentAnswer, error) {
	given, err := read[AgentAnswer](approval.Answers)
	if err != nil {
		return nil, err
	}
	var answers []nodelink.AgentAnswer
	for index, answer := range given {
		carrying, err := s.carry(ctx, request{attachments: attachmentsIn(given[index : index+1])})
		if err != nil {
			return nil, err
		}
		answers = append(answers, nodelink.AgentAnswer{Choices: answer.Choices, Text: answer.Text, Attachments: carrying.carried})
	}
	return answers, nil
}

func (s *Service) decisionOf(ctx context.Context, approval store.AgentApproval) (nodelink.AgentDecision, error) {
	answers, err := s.carryAnswers(ctx, approval)
	return nodelink.AgentDecision{
		Allowed:    approval.Status == statusAllowed,
		Reason:     approval.Reason,
		Expired:    approval.Status == statusExpired,
		ForSession: approval.ForSession,
		Answers:    answers,
	}, err
}

func (c *change) told(settled store.AgentApproval) ([]byte, error) {
	if settled.Kind == kindPermission || settled.Status == statusPending {
		return nil, nil
	}
	asked := AgentAsked{Kind: settled.Kind, Outcome: settled.Status}
	switch {
	case settled.Status == statusDenied && settled.DecidedBy == "":
		asked.Outcome = withdrawnOutcome
	case settled.Status == statusDenied:
		asked.Reason = settled.Reason
	}
	var err error
	if asked.Questions, err = read[AgentQuestion](settled.Questions); err != nil {
		return nil, err
	}
	if asked.Answers, err = read[AgentAnswer](settled.Answers); err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(asked)
	if err != nil {
		return nil, fmt.Errorf("encode what an agent asked: %w", err)
	}
	return encoded, nil
}

func (a answer) detailOf(kind string) string {
	switch {
	case kind == kindQuestion && a.allow:
		return fmt.Sprintf("answered from %s", a.by)
	case kind == kindQuestion:
		return quoting(fmt.Sprintf("left without an answer from %s", a.by), a.reason)
	case kind == kindPlan && a.allow:
		return fmt.Sprintf("the plan was approved from %s", a.by)
	case kind == kindPlan && a.reason != "":
		return quoting(fmt.Sprintf("a change of the plan was asked for from %s", a.by), a.reason)
	case kind == kindPlan:
		return fmt.Sprintf("the plan was not approved from %s", a.by)
	default:
		return a.detail()
	}
}
