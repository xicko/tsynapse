package mocklocations

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/mocklocations/store"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies, queries: store.New(dependencies.Database)}
}

func (s *Service) Run(ctx context.Context) error {
	<-ctx.Done()
	return nil
}

func (s *Service) list(context.Context, *struct{}) (*core.Output[MockLocationList], error) {
	return &core.Output[MockLocationList]{Body: MockLocationList{Items: []MockLocationNote{}}}, nil
}

func (s *Service) get(context.Context, *PathInput) (*core.Output[MockLocation], error) {
	return nil, errComes
}

func (s *Service) start(context.Context, *StartInput) (*core.Output[MockLocation], error) {
	return nil, errComes
}

func (s *Service) change(context.Context, *ChangeInput) (*core.Output[MockLocation], error) {
	return nil, errComes
}

func (s *Service) stop(context.Context, *PathInput) (*core.Output[MockLocation], error) {
	return nil, errComes
}

func (s *Service) report(context.Context, *ReportInput) (*core.Output[MockLocation], error) {
	return nil, errComes
}

var errComes = huma.Error501NotImplemented("not implemented")
