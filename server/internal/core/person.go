package core

import (
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/identity"
)

func ChangedByAPerson(parent huma.API, refusal string, openToAll ...string) huma.API {
	api := huma.NewGroup(parent)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		caller, _ := identity.FromContext(ctx.Context())
		if ctx.Method() == http.MethodGet || caller.IsPerson() || slices.Contains(openToAll, ctx.Operation().OperationID) {
			next(ctx)
			return
		}
		_ = huma.WriteErr(parent, ctx, http.StatusForbidden, refusal)
	})
	return api
}
