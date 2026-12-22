package push

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/core"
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

func (s *Service) Send(context.Context, core.Message) error {
	return nil
}
