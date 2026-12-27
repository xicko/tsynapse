package filerequests

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	pushCategory  = "files"
	keyPrefix     = "not-sent:"
	usefulFor     = 24 * time.Hour
	longestName   = 255
	longestReason = 300
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	tell := func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		return struct{}{}, s.tellNotSent(ctx, nodeID, body)
	}
	return map[string]nodelink.Handler{nodelink.MethodFileNotSent: tell, nodelink.MethodAgentFileNotSent: tell}
}

func (s *Service) tellNotSent(ctx context.Context, nodeID string, body json.RawMessage) error {
	var report nodelink.FileNotSent
	if err := json.Unmarshal(body, &report); err != nil || !isShort(report.Name, longestName) || !isShort(report.Reason, longestReason) {
		return nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	recipient := wording.Say("the hub")
	if report.RecipientID != "" {
		recipient = s.nameOf(ctx, report.RecipientID, wording.Say("the device"))
	}
	return s.dependencies.Push.Send(ctx, core.Message{
		Title:      wording.Say("%s did not send a file", s.nameOf(ctx, nodeID, wording.Say("A computer"))),
		Body:       wording.Say("%s did not reach %s: %s.", report.Name, recipient, report.Reason),
		Category:   pushCategory,
		Key:        keyPrefix + uuid.NewString(),
		OnlyPushed: true,
		ExpiresAt:  s.dependencies.Now().Add(usefulFor),
	})
}

func isShort(text string, longest int) bool {
	return text != "" && utf8.ValidString(text) && !strings.ContainsRune(text, 0) && utf8.RuneCountInString(text) <= longest
}

func (s *Service) nameOf(ctx context.Context, deviceID string, otherwise wording.Text) wording.Text {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if err != nil || device.DisplayName() == "" {
		return otherwise
	}
	return wording.AsIs(device.DisplayName())
}
