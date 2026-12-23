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
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	longestName = 255
	longestLine = 1_000
	longestBody = 10_000

	mostAtOnce   = 60
	betweenTurns = 2 * time.Second
)

var (
	computerPlatforms      = []string{"linux", "windows"}
	passingFailures        = []string{"08", "40", "53", "57", "58"}
	errInvalidNotification = nodelink.Errorf(nodelink.CodeInvalid, "the notification is not valid")
	errTooOften            = nodelink.Errorf(nodelink.CodeUnavailable, "this computer sends too many notifications, try again later")
	errStorageAway         = nodelink.Errorf(nodelink.CodeUnavailable, "the hub cannot store notifications now, try again later")
)

type turns struct {
	mutex     sync.Mutex
	computers map[string]*rate.Limiter
}

func (t *turns) take(nodeID string, now time.Time) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.computers == nil {
		t.computers = map[string]*rate.Limiter{}
	}
	if t.computers[nodeID] == nil {
		t.computers[nodeID] = rate.NewLimiter(rate.Every(betweenTurns), mostAtOnce)
	}
	return t.computers[nodeID].AllowN(now, 1)
}

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{nodelink.MethodNotificationsMirror: s.mirrorHandler(nodeID)}
}

func (s *Service) mirrorHandler(nodeID string) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		if !s.turns.take(nodeID, s.now()) {
			return nil, errTooOften
		}
		content, err := contentOf(body)
		if err != nil {
			return nil, err
		}
		device, err := s.devices.Find(ctx, nodeID)
		if errors.Is(err, core.ErrNotFound) {
			return nil, nodelink.Errorf(nodelink.CodeNotFound, "this device is not known yet")
		}
		if err != nil {
			return nil, s.untilLater(fmt.Errorf("find the computer that sent a notification: %w", err))
		}
		_, err = s.accept(ctx, identity.Caller{DeviceID: device.ID, DeviceName: device.Name}, content)
		var refused huma.StatusError
		if errors.As(err, &refused) {
			return nil, errInvalidNotification
		}
		if err != nil {
			return nil, s.untilLater(err)
		}
		return struct{}{}, nil
	}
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

func contentOf(body json.RawMessage) (NotificationContent, error) {
	var sent nodelink.MirroredNotification
	if err := json.Unmarshal(body, &sent); err != nil {
		return NotificationContent{}, errInvalidNotification
	}
	if !slices.Contains(computerPlatforms, sent.Platform) || sent.PostedAt.IsZero() {
		return NotificationContent{}, errInvalidNotification
	}
	return NotificationContent{
		Platform:     sent.Platform,
		AppID:        shortened(sent.AppID, longestName),
		AppName:      shortened(sent.AppName, longestName),
		Title:        shortened(sent.Title, longestLine),
		Body:         shortened(sent.Body, longestBody),
		Conversation: shortened(sent.Conversation, longestLine),
		PostedAt:     sent.PostedAt,
	}, nil
}
