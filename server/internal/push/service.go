package push

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies, queries: store.New(dependencies.Database)}
}

func (s *Service) Run(context.Context) error {
	return nil
}

func (s *Service) Send(context.Context, core.Message) error {
	return nil
}
