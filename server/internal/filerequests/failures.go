package filerequests

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	pushCategory  = "files"
	keyPrefix     = "not-sent:"
	usefulFor     = 24 * time.Hour
	longestName   = 255
	longestReason = 300
	unknownDevice = "the device"
	someComputer  = "A computer"
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodFileNotSent: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return struct{}{}, s.tellNotSent(ctx, nodeID, body)
		},
	}
}

func (s *Service) tellNotSent(ctx context.Context, nodeID string, body json.RawMessage) error {
	var report nodelink.FileNotSent
	if err := json.Unmarshal(body, &report); err != nil || !isShort(report.Name, longestName) || !isShort(report.Reason, longestReason) {
		return nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	recipient := "the hub"
	if report.RecipientID != "" {
		recipient = s.nameOf(ctx, report.RecipientID, unknownDevice)
	}
	return s.dependencies.Push.Send(ctx, core.Message{
		Title:      s.nameOf(ctx, nodeID, someComputer) + " did not send a file",
		Body:       fmt.Sprintf("%s did not reach %s: %s.", report.Name, recipient, report.Reason),
		Category:   pushCategory,
		Key:        keyPrefix + uuid.NewString(),
		OnlyPushed: true,
		ExpiresAt:  s.dependencies.Now().Add(usefulFor),
	})
}

func isShort(text string, longest int) bool {
	return text != "" && utf8.ValidString(text) && !strings.ContainsRune(text, 0) && utf8.RuneCountInString(text) <= longest
}

func (s *Service) nameOf(ctx context.Context, deviceID, otherwise string) string {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if err != nil {
		return otherwise
	}
	return cmp.Or(device.DisplayName(), otherwise)
}
