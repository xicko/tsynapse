package files

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5/middleware"
)

func concealed[Input, Output any](s *Service, handle func(context.Context, *Input) (*Output, error)) func(context.Context, *Input) (*Output, error) {
	return func(ctx context.Context, input *Input) (*Output, error) {
		output, err := handle(ctx, input)
		if err == nil || isProblem(err) {
			return output, err
		}
		if ctx.Err() == nil {
			s.dependencies.Logger.Error("a files request failed", "id", middleware.GetReqID(ctx), "error", err)
		}
		return nil, errInternal
	}
}

func isProblem(err error) bool {
	_, found := errors.AsType[huma.StatusError](err)
	return found
}
