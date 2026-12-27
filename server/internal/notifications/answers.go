package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

const (
	answerAction = "notification.answer"
	pressAction  = "notification.press"

	untilTaken   = 20 * time.Second
	untilSettled = 15 * time.Second

	mostButtons   = 5
	longestButton = 100
)

type NotificationButton struct {
	Title    string `json:"title" maxLength:"100"`
	Harmless bool   `json:"harmless,omitempty" doc:"True when its app says that it only marks, files or mutes. Any other one needs a question first"`
}

type NotificationOffer struct {
	Answerable bool                 `json:"answerable,omitempty" doc:"True when it has a field for an answer on its device"`
	Buttons    []NotificationButton `json:"buttons,omitempty" nullable:"false" doc:"Its own buttons on its device, such as the one to mark a chat as read"`
}

type AnswerInput struct {
	NotificationID string `path:"notificationId" format:"uuid"`
	IdempotencyKey string `header:"Idempotency-Key" required:"true" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one answer. The same request sent again with it says how the first one ended, and sends nothing twice"`
	Body           struct {
		Text   string `json:"text,omitempty" maxLength:"4000" doc:"The answer. The hub keeps it in memory until the device fetched it"`
		Button string `json:"button,omitempty" maxLength:"100" doc:"The title of the button to press instead"`
	}
}

type AnswerResult struct {
	Outcome string `json:"outcome" enum:"done,gone,changed,off,failed,unreachable,unknown" doc:"done: the device gave it to the app. gone: the device does not show the notification any more. changed: it shows another chat there now. off: the owner did not turn it on there. failed: Android or the app refused it. unreachable: the device did not fetch it in time, and never will. unknown: the device fetched it and did not say how it ended. Only done and unknown can have sent something"`
}

type WaitingAnswer struct {
	ID           string `json:"id"`
	ShownAs      string `json:"shownAs" doc:"What the device called the notification when it sent it"`
	Title        string `json:"title,omitempty" doc:"The title that somebody saw while answering"`
	Conversation string `json:"conversation,omitempty"`
	Text         string `json:"text,omitempty"`
	Button       string `json:"button,omitempty"`
}

type WaitingAnswers struct {
	Items []WaitingAnswer `json:"items" nullable:"false" doc:"Each one is handed over once"`
}

type TakeAnswersInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

type SettleAnswerInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	AnswerID string `path:"answerId" pattern:"^[0-9A-Za-z_-]{8,64}$"`
	Body     struct {
		Outcome string `json:"outcome" enum:"done,gone,changed,off,failed"`
	}
}

func allows(offer NotificationOffer, button string) bool {
	if button == "" {
		return offer.Answerable
	}
	return slices.ContainsFunc(offer.Buttons, func(one NotificationButton) bool { return one.Title == button })
}

func storedButtons(buttons []NotificationButton) ([]byte, error) {
	if len(buttons) == 0 {
		return nil, nil
	}
	return json.Marshal(buttons)
}

func offerFrom(answerable bool, stored []byte) (NotificationOffer, error) {
	offer := NotificationOffer{Answerable: answerable}
	if stored == nil {
		return offer, nil
	}
	if err := json.Unmarshal(stored, &offer.Buttons); err != nil {
		return NotificationOffer{}, fmt.Errorf("read the buttons of a notification: %w", err)
	}
	return offer, nil
}

func (s *Service) answer(ctx context.Context, input *AnswerInput) (*core.Output[AnswerResult], error) {
	caller, found := identity.FromContext(ctx)
	if !found || caller.Login == "" {
		return nil, huma.Error403Forbidden("only a person can answer a notification")
	}
	text := strings.TrimSpace(input.Body.Text)
	if (text == "") == (input.Body.Button == "") {
		return nil, huma.Error422UnprocessableEntity("either a text or a button is needed")
	}
	id, err := uuid.Parse(input.NotificationID)
	if err != nil {
		return nil, huma.Error404NotFound("the notification does not exist")
	}
	asked := WaitingAnswer{ID: input.IdempotencyKey, Text: text, Button: input.Body.Button}
	known, err := s.endOf(ctx, id, asked)
	if err != nil {
		return nil, asProblem(err)
	}
	if known != "" {
		return &core.Output[AnswerResult]{Body: AnswerResult{Outcome: known}}, nil
	}
	row, err := s.queries.FindToAnswer(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error404NotFound("the notification does not exist")
	}
	if err != nil {
		return nil, fmt.Errorf("read the notification to answer: %w", err)
	}
	offer, err := offerFrom(row.Answerable, row.Buttons)
	if err != nil {
		return nil, err
	}
	if row.ShownAs == "" || !allows(offer, input.Body.Button) {
		return nil, huma.Error422UnprocessableEntity("the notification does not offer this")
	}
	if row.DismissedAt != nil {
		return &core.Output[AnswerResult]{Body: AnswerResult{Outcome: outcomeGone}}, nil
	}
	asked.ShownAs, asked.Title, asked.Conversation = row.ShownAs, row.Title, row.Conversation
	held, isNew, err := s.answers.put(row.DeviceID, id.String(), asked, s.now())
	if err != nil {
		return nil, asProblem(err)
	}
	if isNew {
		s.push.Nudge(row.DeviceID, core.NudgeAnswers)
	}
	outcome := s.outcomeOf(held)
	if isNew {
		s.recordAnswer(ctx, input.Body.Button != "", row.DeviceID, outcome)
	}
	return &core.Output[AnswerResult]{Body: AnswerResult{Outcome: outcome}}, nil
}

func asProblem(err error) error {
	switch {
	case errors.Is(err, errDeskFull):
		return huma.Error429TooManyRequests("too many answers wait for this device")
	case errors.Is(err, errOtherAnswer):
		return huma.Error409Conflict("this Idempotency-Key belongs to another answer")
	default:
		return err
	}
}

func (s *Service) endOf(ctx context.Context, notificationID uuid.UUID, asked WaitingAnswer) (string, error) {
	held, err := s.answers.find(notificationID.String(), asked, s.now())
	if err != nil {
		return "", err
	}
	if held != nil {
		return s.outcomeOf(held), nil
	}
	before, err := s.queries.FindHandedOver(ctx, store.FindHandedOverParams{Key: asked.ID, Since: s.now().Add(-rememberOutcomesFor)})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("look for an earlier answer with the same key: %w", err)
	}
	if before.NotificationID != notificationID {
		return "", errOtherAnswer
	}
	return before.Outcome, nil
}

func (s *Service) outcomeOf(held *heldAnswer) string {
	select {
	case <-held.settled:
	case <-held.taken:
	case <-time.After(s.untilTaken):
	}
	outcome, isTaken := s.answers.giveUp(held, s.now())
	if outcome != "" || !isTaken {
		return outcome
	}
	select {
	case <-held.settled:
	case <-time.After(s.untilSettled):
	}
	return s.answers.stopWaiting(held, s.now())
}

func (s *Service) endAnswers() {
	s.answers.endAll(s.now())
}

func (s *Service) recordAnswer(ctx context.Context, isPress bool, deviceID, outcome string) {
	action := answerAction
	if isPress {
		action = pressAction
	}
	recorded := core.Failed
	switch outcome {
	case outcomeDone:
		recorded = core.Succeeded
	case "off":
		recorded = core.Refused
	}
	if err := s.audit.Record(context.WithoutCancel(ctx), action, deviceID, recorded); err != nil {
		s.logger.Error("record an answer to a notification", "error", err)
	}
}

func (s *Service) takeAnswers(ctx context.Context, input *TakeAnswersInput) (*core.Output[WaitingAnswers], error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	items, err := s.handOver(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	return &core.Output[WaitingAnswers]{Body: WaitingAnswers{Items: items}}, nil
}

func (s *Service) handOver(ctx context.Context, deviceID string) ([]WaitingAnswer, error) {
	taken := s.answers.take(deviceID)
	items := make([]WaitingAnswer, 0, len(taken))
	if len(taken) == 0 {
		return items, nil
	}
	noted := store.NoteHandedOverParams{DeviceID: deviceID, At: s.now()}
	for _, one := range taken {
		items = append(items, one.content)
		noted.Keys = append(noted.Keys, one.content.ID)
		noted.NotificationIds = append(noted.NotificationIds, uuid.MustParse(one.notificationID))
	}
	if err := s.queries.NoteHandedOver(ctx, noted); err != nil {
		for _, item := range items {
			err = errors.Join(err, s.answers.settle(deviceID, item.ID, outcomeUnreachable, s.now()))
		}
		return nil, fmt.Errorf("note the answers that the device takes: %w", err)
	}
	return items, nil
}

func (s *Service) settleAnswer(ctx context.Context, input *SettleAnswerInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	settling := s.answers.settle(input.DeviceID, input.AnswerID, input.Body.Outcome, s.now())
	ended, err := s.queries.EndHandedOver(ctx, store.EndHandedOverParams{
		Outcome:  input.Body.Outcome,
		Key:      input.AnswerID,
		DeviceID: input.DeviceID,
		Since:    s.now().Add(-rememberOutcomesFor),
	})
	if err != nil {
		return nil, fmt.Errorf("note how an answer ended: %w", err)
	}
	if settling != nil && ended == 0 {
		return nil, huma.Error404NotFound("nobody waits for this answer")
	}
	return nil, nil
}

func (s *Service) registerAnswers(api huma.API) {
	huma.Register(api, core.Operation("answer-notification", http.MethodPost, "/notifications/{notificationId}/answers", tag, "Answer a notification on its device, or press one of its buttons there", http.StatusOK), s.answer)
	huma.Register(api, core.Operation("take-notification-answers", http.MethodPost, "/devices/{deviceId}/notification-answers", tag, "Take what the calling device has to answer or press", http.StatusOK), s.takeAnswers)
	huma.Register(api, core.Operation("settle-notification-answer", http.MethodPut, "/devices/{deviceId}/notification-answers/{answerId}", tag, "Say how an answer ended on the calling device", http.StatusNoContent), s.settleAnswer)
}
