package cameras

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

func (s *Service) Run(ctx context.Context) error {
	<-ctx.Done()
	return nil
}
