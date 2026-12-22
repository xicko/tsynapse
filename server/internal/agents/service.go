package agents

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

func (s *Service) LinkHandlers(string) map[string]nodelink.Handler {
	return nil
}
