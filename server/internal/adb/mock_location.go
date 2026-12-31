package adb

import (
	"context"
	"errors"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
)

const allowMockLocation = "appops set " + core.AndroidPackage + " android:mock_location allow"

func (s *Service) AllowMockLocation(ctx context.Context, deviceID string) error {
	device, err := s.findForAgent(ctx, deviceID)
	if err != nil {
		return err
	}
	_, result, err := s.perform(ctx, device, order{arguments: []string{"shell", allowMockLocation}})
	if err != nil {
		return err
	}
	if result.TimedOut || result.ExitCode != 0 || strings.TrimSpace(result.Output) != "" {
		return errors.New("the phone did not take the command")
	}
	return nil
}
