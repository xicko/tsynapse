package maps

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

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

func (s *Service) serveTiles(response http.ResponseWriter, _ *http.Request) {
	response.WriteHeader(http.StatusNotImplemented)
}

var errComes = huma.Error501NotImplemented("not implemented")
