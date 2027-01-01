package consents

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/consents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	waitsFor       = 10 * time.Minute
	countsFor      = 2 * time.Minute
	keptFor        = 7 * 24 * time.Hour
	pushedAgain    = 20 * time.Second
	mostUnanswered = 6
	forgetEvery    = time.Hour

	refuseAction = "consent.ask"
	allowAction  = "consent.allow"
	denyAction   = "consent.deny"
	endAction    = "consent.end"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	approvers    core.Approvers
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies, queries: store.New(dependencies.Database)}
}

func (s *Service) UseApprovers(approvers core.Approvers) {
	s.approvers = approvers
}

func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(forgetEvery)
	defer ticker.Stop()
	for {
		if err := s.forget(ctx); err != nil && ctx.Err() == nil {
			s.dependencies.Logger.Error("forget old requests of computers", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (s *Service) forget(ctx context.Context) error {
	return s.queries.ForgetConsents(ctx, s.dependencies.Now().Add(-keptFor))
}

func (s *Service) Need(ctx context.Context, wanted core.Consent) error {
	caller, _ := identity.FromContext(ctx)
	refusal, canAsk, err := s.whyNot(ctx, caller, wanted.OnlyPhone)
	if err != nil {
		return err
	}
	if refusal == "" {
		return nil
	}
	subject, err := json.Marshal([]any{wanted.Kind, wanted.Subject})
	if err != nil {
		return fmt.Errorf("write down what a computer asks for: %w", err)
	}
	digest := sha256.Sum256(subject)
	if wanted.LastsFor > 0 {
		isCounting, err := s.queries.IsConsentCounting(ctx, store.IsConsentCountingParams{DeviceID: caller.DeviceID, Login: caller.Login, Digest: digest[:], Now: s.dependencies.Now()})
		if err != nil {
			return fmt.Errorf("look for an approval that lasts: %w", err)
		}
		if isCounting {
			return nil
		}
	}
	if !canAsk || wanted.Quiet || !caller.IsPerson() || caller.DeviceID == "" {
		return core.Problem(http.StatusForbidden, core.NeedsPhone, refusal)
	}
	asked, isGiven, err := s.ask(ctx, caller, wanted, digest[:])
	switch {
	case err != nil:
		return err
	case isGiven:
		return nil
	case asked.Allowed != nil:
		return core.Problem(http.StatusForbidden, "consents:denied", "your phone said no to this")
	}
	return core.ProblemAt(http.StatusForbidden, core.NeedsPhone, refusal, httpx.BasePath+"/consents/"+asked.ID.String())
}

func (s *Service) whyNot(ctx context.Context, caller identity.Caller, onlyPhone bool) (refusal string, canAsk bool, err error) {
	if onlyPhone {
		refusal, canAsk, err = s.approvers.WhyNotPhone(ctx, caller)
	} else {
		refusal, err = s.approvers.WhyNotApprover(ctx, caller)
		canAsk = true
	}
	if err != nil {
		return "", false, fmt.Errorf("find out who may approve: %w", err)
	}
	return refusal, canAsk, nil
}

func (s *Service) ask(ctx context.Context, caller identity.Caller, wanted core.Consent, digest []byte) (asked store.Consent, isGiven bool, err error) {
	now := s.dependencies.Now()
	isNew := false
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.LockConsentsOf(ctx, caller.DeviceID); err != nil {
			return fmt.Errorf("wait for another request of a computer: %w", err)
		}
		used, err := queries.UseConsent(ctx, store.UseConsentParams{Now: now, DeviceID: caller.DeviceID, Login: caller.Login, Digest: digest, Attempt: wanted.Attempt})
		if err != nil {
			return fmt.Errorf("use an approval of a phone: %w", err)
		}
		if isGiven = used > 0; isGiven {
			return nil
		}
		asked, err = queries.FindOpenConsent(ctx, store.FindOpenConsentParams{DeviceID: caller.DeviceID, Login: caller.Login, Digest: digest, Attempt: wanted.Attempt, Now: now})
		if err == nil {
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("find a request of a computer: %w", err)
		}
		waiting, err := queries.CountUnansweredConsents(ctx, store.CountUnansweredConsentsParams{DeviceID: caller.DeviceID, Since: now.Add(-waitsFor)})
		if err != nil {
			return fmt.Errorf("count the requests of a computer: %w", err)
		}
		if waiting >= mostUnanswered {
			return core.Problem(http.StatusTooManyRequests, "consents:many", "this computer asked your phone too often. Try again in 10 minutes")
		}
		says, err := json.Marshal(wanted.Says)
		if err != nil {
			return fmt.Errorf("write down what a computer asks for: %w", err)
		}
		isNew = true
		asked, err = queries.CreateConsent(ctx, store.CreateConsentParams{
			Login: caller.Login, DeviceID: caller.DeviceID, DeviceName: core.CallerName(ctx, s.dependencies.Devices, caller),
			Digest: digest, Says: says, Detail: wanted.Detail, LastsSeconds: int64(wanted.LastsFor / time.Second), OnlyPhone: wanted.OnlyPhone, Attempt: wanted.Attempt, CreatedAt: now, ExpiresAt: now.Add(waitsFor),
		})
		if err != nil {
			return fmt.Errorf("store a request of a computer: %w", err)
		}
		return nil
	})
	if err != nil || isGiven || asked.Allowed != nil {
		return asked, isGiven, err
	}
	if !isNew {
		pushed, err := s.queries.NotePushedConsent(ctx, store.NotePushedConsentParams{ID: asked.ID, Now: now, Before: now.Add(-pushedAgain)})
		if err != nil {
			return asked, false, fmt.Errorf("note a repeated request: %w", err)
		}
		isNew = pushed > 0
	}
	if isNew {
		s.tellPhone(ctx, asked, wanted.Says)
	}
	return asked, false, nil
}

func (s *Service) tellPhone(ctx context.Context, asked store.Consent, says wording.Text) {
	ctx = context.WithoutCancel(ctx)
	s.record(ctx, refuseAction, asked.ID, core.Refused)
	s.publish()
	err := s.dependencies.Push.Send(ctx, core.Message{
		Title:           wording.Say("%s asks you", asked.DeviceName),
		Body:            says,
		Category:        core.CategoryConsents,
		Key:             keyOf(asked.ID),
		Urgent:          true,
		OnlyPushed:      true,
		EndsAt:          asked.ExpiresAt,
		ExpiresAt:       asked.ExpiresAt,
		ExcludeDeviceID: asked.DeviceID,
		Data:            map[string]string{"approvalId": asked.ID.String()},
	})
	if err != nil {
		s.dependencies.Logger.Error("ask a phone for a computer", "request", asked.ID, "error", err)
	}
}

func keyOf(id uuid.UUID) string {
	return "consent:" + id.String()
}

func (s *Service) publish() {
	s.dependencies.Events.Publish(events.ConsentsUpdated, nil)
}

func (s *Service) record(ctx context.Context, action string, id uuid.UUID, outcome core.Outcome) {
	if err := s.dependencies.Audit.Record(ctx, action, id.String(), outcome); err != nil {
		s.dependencies.Logger.Error("record a request of a computer", "request", id, "action", action, "error", err)
	}
}
