package devices

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Service struct {
	dependencies core.Dependencies
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies}
}

func (s *Service) Run(context.Context) error {
	return nil
}

func (s *Service) Find(context.Context, string) (core.Device, error) {
	return core.Device{}, core.ErrNotFound
}

func (s *Service) List(context.Context) ([]core.Device, error) {
	return nil, nil
}

func (s *Service) ReportBattery(context.Context, string, nodelink.BatteryReport) error {
	return nil
}

func (s *Service) LinkHandlers(string) map[string]nodelink.Handler {
	return nil
}
