package httpx

import (
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	unknownRoute     = "unknown-route"
	unknownProperty  = "unknown-property"
	unknownParameter = "unknown-parameter"

	noSuchParameter = "unknown query parameter"
)

func nameWhatIsUnknown(_ huma.Context, _ string, value any) (any, error) {
	problem, isProblem := value.(*huma.ErrorModel)
	if !isProblem || problem.Type != "" {
		return value, nil
	}
	named := *problem
	for _, wrong := range problem.Errors {
		switch wrong.Message {
		case validation.MsgUnexpectedProperty:
			named.Type = core.ProblemType(unknownProperty)
		case noSuchParameter:
			named.Type = core.ProblemType(unknownParameter)
		}
	}
	return &named, nil
}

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

func concealSecrets(ctx huma.Context, _ string, value any) (any, error) {
	problem, isProblem := value.(*huma.ErrorModel)
	if !isProblem || !core.HoldsSecrets(ctx.Operation()) {
		return value, nil
	}
	told := *problem
	told.Errors = make([]*huma.ErrorDetail, 0, len(problem.Errors))
	for _, wrong := range problem.Errors {
		told.Errors = append(told.Errors, &huma.ErrorDetail{Message: wrong.Message, Location: wrong.Location})
	}
	return &told, nil
}

func inTheLanguageOfTheReader(ctx huma.Context, _ string, value any) (any, error) {
	problem, isProblem := value.(*huma.ErrorModel)
	reader := wording.OfReader(ctx.Context())
	if !isProblem || reader == wording.English {
		return value, nil
	}
	told := *problem
	told.Detail = wording.Known(problem.Detail).In(reader)
	told.Errors = make([]*huma.ErrorDetail, 0, len(problem.Errors))
	for _, wrong := range problem.Errors {
		said := *wrong
		said.Message = wording.Known(wrong.Message).In(reader)
		told.Errors = append(told.Errors, &said)
	}
	return &told, nil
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
