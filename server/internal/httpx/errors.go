package httpx

import (
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/xicko/tsynapse/server/internal/httperror"
)

func concealCauses(logger *slog.Logger) huma.Transformer {
	return func(ctx huma.Context, _ string, value any) (any, error) {
		problem, isProblem := value.(*huma.ErrorModel)
		if !isProblem || problem.Status < http.StatusInternalServerError || len(problem.Errors) == 0 {
			return value, nil
		}
		if ctx.Context().Err() == nil {
			logger.Error("request failed",
				"id", middleware.GetReqID(ctx.Context()),
				"operation", ctx.Operation().OperationID,
				"error", problem.Errors[0].Message,
			)
		}
		concealed := *problem
		concealed.Errors = nil
		return &concealed, nil
	}
}

func beginLarge(_ huma.Context, _ string, value any) (any, error) {
	problem, isProblem := value.(*huma.ErrorModel)
	if !isProblem {
		return value, nil
	}
	told := *problem
	told.Detail = httperror.BeginLarge(problem.Detail)
	return &told, nil
}
