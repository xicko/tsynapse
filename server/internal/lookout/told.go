package lookout

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	backCategory = "hub-back"
	backKey      = "hub-back"

	longestReport = 16 << 10
	mostPhones    = 50
	longestAway   = 366 * 24 * time.Hour
	hoursFrom     = 2 * time.Hour
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodLookoutTold: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return struct{}{}, s.wasAway(ctx, nodeID, body)
		},
	}
}

func (s *Service) wasAway(ctx context.Context, nodeID string, body json.RawMessage) error {
	var told nodelink.LookoutTold
	if len(body) > longestReport || json.Unmarshal(body, &told) != nil || len(told.DeviceIDs) > mostPhones || told.AwaySeconds < 0 {
		return nodelink.Errorf(nodelink.CodeInvalid, "the report about the hub is not valid")
	}
	row, err := s.queries.GetLookout(ctx)
	if err != nil {
		return fmt.Errorf("read who watches over the hub: %w", err)
	}
	if valueOf(row.EntrustedID) != nodeID {
		return nodelink.Errorf(nodelink.CodeForbidden, "this computer does not watch over the hub")
	}
	away := time.Duration(min(told.AwaySeconds, int64(longestAway/time.Second))) * time.Second
	for _, deviceID := range told.DeviceIDs {
		if deviceID == "" {
			continue
		}
		err := s.dependencies.Push.Send(ctx, core.Message{
			Title:        wording.Say("The hub is back"),
			Body:         wording.Say("It did not answer for %s.", inWords(away)),
			Category:     backCategory,
			Key:          backKey,
			OnlyDeviceID: deviceID,
		})
		if err != nil {
			return fmt.Errorf("tell a phone that the hub is back: %w", err)
		}
	}
	return nil
}

func inWords(span time.Duration) wording.Text {
	if span >= hoursFrom {
		return wording.Say("%d hours", span.Round(time.Hour)/time.Hour)
	}
	minutes := max(1, span.Round(time.Minute)/time.Minute)
	if minutes == 1 {
		return wording.Say("a minute")
	}
	return wording.Say("%d minutes", minutes)
}
