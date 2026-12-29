package core

import (
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/identity"
)

func OnlyForAPerson(parent huma.API, refusal string) huma.API {
	return refusingOthers(parent, refusal, func(huma.Context) bool { return false })
}

func ChangedByAPerson(parent huma.API, refusal string, openToAll ...string) huma.API {
	return refusingOthers(parent, refusal, func(ctx huma.Context) bool {
		return ctx.Method() == http.MethodGet || slices.Contains(openToAll, ctx.Operation().OperationID)
	})
}

func refusingOthers(parent huma.API, refusal string, isOpen func(huma.Context) bool) huma.API {
	api := huma.NewGroup(parent)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		if caller, _ := identity.FromContext(ctx.Context()); caller.IsPerson() || isOpen(ctx) {
			next(ctx)
			return
		}
		_ = huma.WriteErr(parent, ctx, http.StatusForbidden, refusal)
	})
	return api
}
