package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	longestName = 255
	longestLine = 1_000
	longestBody = 10_000
)

var (
	computerPlatforms      = []string{"linux", "windows"}
	errInvalidNotification = nodelink.Errorf(nodelink.CodeInvalid, "the notification is not valid")
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{nodelink.MethodNotificationsMirror: s.mirrorHandler(nodeID)}
}

func (s *Service) mirrorHandler(nodeID string) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		content, err := contentOf(body)
		if err != nil {
			return nil, err
		}
		device, err := s.devices.Find(ctx, nodeID)
		if errors.Is(err, core.ErrNotFound) {
			return nil, nodelink.Errorf(nodelink.CodeNotFound, "this device is not known yet")
		}
		if err != nil {
			return nil, fmt.Errorf("find the computer that sent a notification: %w", err)
		}
		_, err = s.accept(ctx, identity.Caller{DeviceID: device.ID, DeviceName: device.Name}, content)
		var refused huma.StatusError
		if errors.As(err, &refused) {
			return nil, errInvalidNotification
		}
		if err != nil {
			return nil, err
		}
		return struct{}{}, nil
	}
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
