package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	longestName = 255
	longestLine = 1_000
	longestBody = 10_000

	mostAtOnce   = 60
	betweenTurns = 2 * time.Second

	mostBatchedAtOnce = 10_000
	betweenBatched    = 200 * time.Millisecond
)

var (
	computerPlatforms      = []string{"linux", "windows"}
	passingFailures        = []string{"08", "40", "53", "57", "58"}
	errInvalidNotification = nodelink.Errorf(nodelink.CodeInvalid, "the notification is not valid")
	errInvalidBatch        = nodelink.Errorf(nodelink.CodeInvalid, "the batch of notifications is not valid")
	errTooOften            = nodelink.Errorf(nodelink.CodeUnavailable, "this computer sends too many notifications, try again later")
	errStorageAway         = nodelink.Errorf(nodelink.CodeUnavailable, "the hub cannot store notifications now, try again later")
)

type turns struct {
	every  time.Duration
	atOnce int

	mutex     sync.Mutex
	computers map[string]*rate.Limiter
}

func newTurns(every time.Duration, atOnce int) *turns {
	return &turns{every: every, atOnce: atOnce, computers: map[string]*rate.Limiter{}}
}

func (t *turns) take(nodeID string, now time.Time, count int) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.computers[nodeID] == nil {
		t.computers[nodeID] = rate.NewLimiter(rate.Every(t.every), t.atOnce)
	}
	return t.computers[nodeID].AllowN(now, count)
}

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodNotificationsMirror:      s.mirrorHandler(nodeID),
		nodelink.MethodNotificationsMirrorBatch: s.batchHandler(nodeID),
	}
}

func (s *Service) mirrorHandler(nodeID string) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		if !s.singles.take(nodeID, s.now(), 1) {
			return nil, errTooOften
		}
		content, _, err := contentOf(body)
		if err != nil {
			return nil, err
		}
		sender, err := s.computer(ctx, nodeID)
		if err != nil {
			return nil, err
		}
		_, err = s.accept(ctx, sender, content)
		if _, ok := errors.AsType[huma.StatusError](err); ok {
			return nil, errInvalidNotification
		}
		if err != nil {
			return nil, s.untilLater(err)
		}
		return struct{}{}, nil
	}
}

func (s *Service) batchHandler(nodeID string) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		batch, err := batchOf(body)
		if err != nil {
			return nil, err
		}
		if !s.batched.take(nodeID, s.now(), len(batch.items)) {
			return nil, errTooOften
		}
		sender, err := s.computer(ctx, nodeID)
		if err != nil {
			return nil, err
		}
		result, err := s.settle(ctx, sender, batch)
		if err != nil {
			return nil, s.untilLater(err)
		}
		receipt := nodelink.MirrorReceipt{LastSequence: result.LastSequence}
		for _, item := range result.Results {
			if item.Outcome == outcomeRefused {
				receipt.Refused++
			}
		}
		return receipt, nil
	}
}

func (s *Service) computer(ctx context.Context, nodeID string) (identity.Caller, error) {
	device, err := s.devices.Find(ctx, nodeID)
	if errors.Is(err, core.ErrNotFound) {
		return identity.Caller{}, nodelink.Errorf(nodelink.CodeNotFound, "this device is not known yet")
	}
	if err != nil {
		return identity.Caller{}, s.untilLater(fmt.Errorf("find the computer that sent a notification: %w", err))
	}
	return identity.Caller{DeviceID: device.ID, DeviceName: device.Name}, nil
}

func (s *Service) untilLater(err error) error {
	var answer *pgconn.PgError
	aboutThisOne := errors.As(err, &answer) && !slices.Contains(passingFailures, answer.Code[:min(2, len(answer.Code))])
	if aboutThisOne || errors.Is(err, context.Canceled) {
		return err
	}
	s.logger.Error("a computer has to send a notification again", "error", err)
	return errStorageAway
}

func contentOf(body json.RawMessage) (NotificationContent, appearance, error) {
	var sent nodelink.MirroredNotification
	if err := json.Unmarshal(body, &sent); err != nil {
		return NotificationContent{}, appearance{}, errInvalidNotification
	}
	if !slices.Contains(computerPlatforms, sent.Platform) || sent.PostedAt.IsZero() {
		return NotificationContent{}, appearance{}, errInvalidNotification
	}
	return NotificationContent{
		Platform:     sent.Platform,
		AppID:        shorten.To(sent.AppID, longestName),
		AppName:      shorten.To(sent.AppName, longestName),
		Title:        shorten.To(sent.Title, longestLine),
		Body:         shorten.To(sent.Body, longestBody),
		Conversation: shorten.To(sent.Conversation, longestLine),
		PostedAt:     sent.PostedAt,
	}, appearance{silent: sent.Silent}, nil
}

func batchOf(body json.RawMessage) (sentBatch, error) {
	var sent struct {
		QueueID   uuid.UUID `json:"queueId"`
		SentAt    time.Time `json:"sentAt"`
		Remaining int       `json:"remaining"`
		nodelink.MirrorReport
		Items []struct {
			Sequence int64           `json:"sequence"`
			Content  json.RawMessage `json:"content"`
		} `json:"items"`
	}
	err := json.Unmarshal(body, &sent)
	if err != nil || sent.QueueID == uuid.Nil || sent.SentAt.IsZero() || len(sent.Items) > mostInBatch {
		return sentBatch{}, errInvalidBatch
	}
	batch := sentBatch{queueID: sent.QueueID, sentAt: sent.SentAt, remaining: max(sent.Remaining, 0)}
	batch.report = senderReport{state: sent.State, leftOut: sent.LeftOut, waitingSince: sent.WaitingSince}
	for _, item := range sent.Items {
		if item.Sequence < 1 {
			return sentBatch{}, errInvalidBatch
		}
		content, shown, err := contentOf(item.Content)
		if err == nil {
			content, err = normalized(content)
		}
		batch.items = append(batch.items, sentItem{appearance: shown, sequence: item.Sequence, content: content, problem: err})
	}
	return batch, nil
}
