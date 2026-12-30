package devices

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	wirelessDebuggingKey = "wireless-debugging:"
	wantedFor            = time.Hour
)

func (s *Service) postWirelessDebugging(ctx context.Context, input *PathInput) (*core.Empty, error) {
	row, err := s.find(ctx, input.DeviceID)
	if err != nil {
		return nil, toProblem(err)
	}
	isReached, err := s.apps.ReachesApp(ctx, row.Device.ID)
	if err != nil {
		return nil, err
	}
	if !isReached {
		return nil, huma.Error409Conflict("this phone gets no messages of tsynapse. Turn on Wireless debugging in its Developer options")
	}
	caller, _ := identity.FromContext(ctx)
	return nil, s.dependencies.Push.Send(ctx, core.Message{
		Title:        wording.Say("Turn on Wireless debugging"),
		Body:         wording.Say("%s asks for it. Press to open the page of Android.", core.CallerName(ctx, s, caller)),
		Category:     core.CategoryDevices,
		Key:          wirelessDebuggingKey + row.Device.ID,
		Data:         map[string]string{"deviceId": row.Device.ID, "shows": core.ShowsWirelessDebugging},
		OnlyDeviceID: row.Device.ID,
		Urgent:       true,
		ExpiresAt:    s.dependencies.Now().Add(wantedFor),
	})
}
