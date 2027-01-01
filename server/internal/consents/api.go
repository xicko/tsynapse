package consents

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/consents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const tag = "consents"

type Consent struct {
	ID           string    `json:"id" format:"uuid"`
	DeviceID     string    `json:"deviceId" doc:"The computer that asks"`
	DeviceName   string    `json:"deviceName"`
	Says         string    `json:"says" doc:"What it wants to do, for a person to read"`
	Detail       string    `json:"detail,omitempty" doc:"The complete text that goes with it, such as the task of an agent"`
	State        string    `json:"state" enum:"waiting,allowed,denied,used,expired,over" doc:"allowed counts until expiresAt: for one more try of exactly the same, or with lastsSeconds as often as it is needed. over: it was allowed and does not count any more"`
	LastsSeconds int64     `json:"lastsSeconds,omitempty" doc:"How long an approval counts. Missing when it counts once"`
	OnlyPhone    bool      `json:"onlyPhone,omitempty" doc:"Only a phone or tablet can allow it, also where computers may approve"`
	DecidedBy    string    `json:"decidedBy,omitempty" doc:"The name of the device that answered"`
	CreatedAt    time.Time `json:"createdAt"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

type ConsentList struct {
	Items []Consent `json:"items" nullable:"false"`
}

type PathInput struct {
	ConsentID string `path:"consentId" format:"uuid"`
}

type DecideConsentInput struct {
	PathInput
	Body struct {
		Decision string `json:"decision" enum:"allow,deny"`
	}
}

func (s *Service) Register(parent huma.API, _ chi.Router) {
	api := core.ChangedByAPerson(parent, "only a person can approve this, and this device has no owner")
	huma.Register(api, core.Operation("list-consents", http.MethodGet, "/consents", tag, "List what the computers of the caller ask a phone for now, and the approvals that still count, the last first", http.StatusOK), s.list)
	huma.Register(api, core.Operation("get-consent", http.MethodGet, "/consents/{consentId}", tag, "Read what a computer asks a phone for, and the answer", http.StatusOK), s.get)
	huma.Register(api, core.Operation("decide-consent", http.MethodPost, "/consents/{consentId}/decision", tag, "Allow a computer exactly this once, or deny it. Only a device that may approve can allow it", http.StatusOK), s.decide)
	huma.Register(api, core.Operation("end-consent", http.MethodDelete, "/consents/{consentId}", tag, "End an approval that lasts. What it began goes on", http.StatusNoContent), s.end)
}

func (s *Service) list(ctx context.Context, _ *core.Empty) (*core.Output[ConsentList], error) {
	caller, _ := identity.FromContext(ctx)
	now := s.dependencies.Now()
	rows, err := s.queries.ListOpenConsents(ctx, store.ListOpenConsentsParams{Login: caller.Login, Now: now})
	if err != nil {
		return nil, fmt.Errorf("list the requests of computers: %w", err)
	}
	items := make([]Consent, 0, len(rows))
	for _, row := range rows {
		shown, err := toConsent(ctx, row, now)
		if err != nil {
			return nil, err
		}
		items = append(items, shown)
	}
	return &core.Output[ConsentList]{Body: ConsentList{Items: items}}, nil
}

func (s *Service) get(ctx context.Context, input *PathInput) (*core.Output[Consent], error) {
	row, err := s.find(ctx, input.ConsentID)
	if err != nil {
		return nil, err
	}
	return s.answer(ctx, row)
}

func (s *Service) decide(ctx context.Context, input *DecideConsentInput) (*core.Output[Consent], error) {
	row, err := s.find(ctx, input.ConsentID)
	if err != nil {
		return nil, err
	}
	caller, _ := identity.FromContext(ctx)
	isAllowed, action := input.Body.Decision == "allow", denyAction
	if isAllowed {
		action = allowAction
		refusal, _, err := s.whyNot(ctx, caller, row.OnlyPhone)
		if err != nil {
			return nil, err
		}
		if refusal != "" {
			s.record(ctx, action, row.ID, core.Refused)
			return nil, core.Problem(http.StatusForbidden, core.NeedsPhone, refusal)
		}
	}
	now := s.dependencies.Now()
	expiry := row.ExpiresAt
	switch {
	case isAllowed:
		expiry = now.Add(cmp.Or(time.Duration(row.LastsSeconds)*time.Second, countsFor))
	case caller.DeviceID == row.DeviceID:
		expiry = now
	}
	decided, err := s.queries.DecideConsent(ctx, store.DecideConsentParams{
		ID: row.ID, Login: caller.Login, Allowed: isAllowed, DecidedBy: core.CallerName(ctx, s.dependencies.Devices, caller), DecidedByID: caller.DeviceID, ExpiresAt: expiry, Now: now,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		s.record(ctx, action, row.ID, core.Refused)
		return nil, huma.Error409Conflict("this was answered already, or it is too late")
	}
	if err != nil {
		return nil, fmt.Errorf("answer a request of a computer: %w", err)
	}
	s.record(ctx, action, row.ID, core.Succeeded)
	s.dependencies.Push.Withdraw(keyOf(row.ID))
	s.publish()
	return s.answer(ctx, decided)
}

func (s *Service) end(ctx context.Context, input *PathInput) (*core.Empty, error) {
	row, err := s.find(ctx, input.ConsentID)
	if err != nil {
		return nil, err
	}
	ended, err := s.queries.EndConsent(ctx, store.EndConsentParams{ID: row.ID, Login: row.Login, Now: s.dependencies.Now()})
	if err != nil {
		return nil, fmt.Errorf("end an approval: %w", err)
	}
	if ended > 0 {
		s.record(ctx, endAction, row.ID, core.Succeeded)
		s.publish()
	}
	return nil, nil
}

func (s *Service) find(ctx context.Context, name string) (store.Consent, error) {
	caller, _ := identity.FromContext(ctx)
	id, err := uuid.Parse(name)
	if err != nil {
		return store.Consent{}, huma.Error404NotFound("the request does not exist")
	}
	row, err := s.queries.GetConsent(ctx, store.GetConsentParams{ID: id, Login: caller.Login})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Consent{}, huma.Error404NotFound("the request does not exist")
	}
	if err != nil {
		return store.Consent{}, fmt.Errorf("read a request of a computer: %w", err)
	}
	return row, nil
}

func (s *Service) answer(ctx context.Context, row store.Consent) (*core.Output[Consent], error) {
	shown, err := toConsent(ctx, row, s.dependencies.Now())
	if err != nil {
		return nil, err
	}
	return &core.Output[Consent]{Body: shown}, nil
}

func toConsent(ctx context.Context, row store.Consent, now time.Time) (Consent, error) {
	var says wording.Text
	if err := json.Unmarshal(row.Says, &says); err != nil {
		return Consent{}, fmt.Errorf("read what a computer asks for: %w", err)
	}
	return Consent{
		ID: row.ID.String(), DeviceID: row.DeviceID, DeviceName: row.DeviceName, Says: says.In(wording.OfReader(ctx)), Detail: row.Detail, LastsSeconds: row.LastsSeconds,
		State: stateOf(row, now), OnlyPhone: row.OnlyPhone, DecidedBy: row.DecidedBy, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt,
	}, nil
}

func stateOf(row store.Consent, now time.Time) string {
	switch {
	case row.UsedAt != nil:
		return "used"
	case row.Allowed != nil && !*row.Allowed:
		return "denied"
	case !now.Before(row.ExpiresAt) && row.Allowed != nil:
		return "over"
	case !now.Before(row.ExpiresAt):
		return "expired"
	case row.Allowed != nil:
		return "allowed"
	default:
		return "waiting"
	}
}
