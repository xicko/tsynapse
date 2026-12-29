package care

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/care/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const tag = "problems"

type Problem struct {
	Kind     string     `json:"kind"`
	Subject  string     `json:"subject" doc:"What the problem is about. Together with the kind it names the problem"`
	DeviceID string     `json:"deviceId,omitempty" doc:"The device that has the problem"`
	Title    string     `json:"title"`
	Detail   string     `json:"detail"`
	Action   string     `json:"action" doc:"What to do about it"`
	Urgent   bool       `json:"urgent"`
	Muted    bool       `json:"muted" doc:"Problems of this kind are listed, and no message is sent about them"`
	Since    time.Time  `json:"since"`
	ToldAt   *time.Time `json:"toldAt,omitempty" doc:"When the last push message about it was sent"`

	EndsByHand bool `json:"endsByHand,omitempty" doc:"It is over when a person says so, not by itself"`
}

type ProblemKind struct {
	Kind  string `json:"kind"`
	Label string `json:"label" doc:"For a person to read"`
	Muted bool   `json:"muted"`
}

type ProblemList struct {
	Items []Problem     `json:"items" nullable:"false" doc:"What needs attention now, the urgent ones first"`
	Kinds []ProblemKind `json:"kinds" nullable:"false" doc:"Everything the hub looks for"`
}

type UpdateProblemKindInput struct {
	Kind string `path:"kind" maxLength:"64"`
	Body struct {
		Muted bool `json:"muted"`
	}
}

func (s *Service) Register(parent huma.API, _ chi.Router) {
	api := core.ChangedByAPerson(parent, "only a person can change the alerts, and this device has no owner")
	huma.Register(api, core.Operation("list-problems", http.MethodGet, "/problems", tag, "List what the hub found that needs attention", http.StatusOK), s.list)
	huma.Register(api, core.Operation("update-problem-kind", http.MethodPatch, "/problem-kinds/{kind}", tag, "Choose whether the hub sends messages about a kind of problem", http.StatusOK), s.update)
	huma.Register(api, core.Operation("settle-problem", http.MethodPut, "/problem-kinds/{kind}/settled", tag, "Say that you looked at a problem that ends by hand", http.StatusNoContent), s.settle)
}

func (s *Service) list(ctx context.Context, _ *core.Empty) (*core.Output[ProblemList], error) {
	open, err := s.queries.ListOpenProblems(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the problems: %w", err)
	}
	muted, err := s.queries.ListMutedKinds(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which problems are muted: %w", err)
	}
	listed := ProblemList{Items: []Problem{}, Kinds: []ProblemKind{}}
	for _, check := range s.checks {
		listed.Kinds = append(listed.Kinds, ProblemKind{Kind: check.Kind, Label: check.Label.In(wording.OfReader(ctx)), Muted: slices.Contains(muted, check.Kind)})
	}
	for _, problem := range open {
		if check, isKnown := s.find(problem.Kind); isKnown {
			shown := toProblem(problem, wording.OfReader(ctx), slices.Contains(muted, problem.Kind))
			shown.EndsByHand = check.Settle != nil
			listed.Items = append(listed.Items, shown)
		}
	}
	return &core.Output[ProblemList]{Body: listed}, nil
}

func toProblem(problem store.Problem, reader wording.Language, isMuted bool) Problem {
	texts := textsOf(problem)
	return Problem{
		Kind:     problem.Kind,
		Subject:  problem.Subject,
		DeviceID: problem.DeviceID,
		Title:    texts.Title.In(reader),
		Detail:   texts.Detail.In(reader),
		Action:   texts.Action.In(reader),
		Urgent:   problem.Urgent,
		Muted:    isMuted,
		Since:    problem.Since,
		ToldAt:   problem.ToldAt,
	}
}

func (s *Service) update(ctx context.Context, input *UpdateProblemKindInput) (*core.Output[ProblemKind], error) {
	check, isKnown := s.find(input.Kind)
	if !isKnown {
		return nil, huma.Error404NotFound("the hub does not look for this kind of problem")
	}
	action, change := talkAction, func() error { return s.queries.UnmuteKind(ctx, check.Kind) }
	if input.Body.Muted {
		action, change = muteAction, func() error {
			return s.queries.MuteKind(ctx, store.MuteKindParams{Kind: check.Kind, MutedAt: s.dependencies.Now()})
		}
	}
	if err := change(); err != nil {
		return nil, fmt.Errorf("change which problems are muted: %w", err)
	}
	if err := s.dependencies.Audit.Record(ctx, action, check.Kind, core.Succeeded); err != nil {
		s.dependencies.Logger.Error("record a change of what is muted", "error", err)
	}
	s.publish()
	return &core.Output[ProblemKind]{Body: ProblemKind{Kind: check.Kind, Label: check.Label.In(wording.OfReader(ctx)), Muted: input.Body.Muted}}, nil
}
