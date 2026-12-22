package push

import "github.com/danielgtaylor/huma/v2"

type discreetAPI struct {
	*huma.Group
}

func (d discreetAPI) Transform(ctx huma.Context, status string, answer any) (any, error) {
	if problem, isProblem := answer.(*huma.ErrorModel); isProblem {
		answer = withoutValues(*problem)
	}
	return d.Group.Transform(ctx, status, answer)
}

func withoutValues(problem huma.ErrorModel) *huma.ErrorModel {
	details := make([]*huma.ErrorDetail, 0, len(problem.Errors))
	for _, detail := range problem.Errors {
		details = append(details, &huma.ErrorDetail{Message: detail.Message, Location: detail.Location})
	}
	problem.Errors = details
	return &problem
}
