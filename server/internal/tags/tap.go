package tags

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/tags/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	tapAction  = "tag.tap"
	unknownTag = "unknown"

	codeBytes  = 16
	tapRest    = 2 * time.Second
	tapTimeout = 20 * time.Second

	stateDone     = "done"
	stateRepeated = "repeated"
	stateLocked   = "locked"
)

func (s *Service) tap(ctx context.Context, input *TapInput) (*core.Output[TagTap], error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), tapTimeout)
	defer cancel()
	row, err := s.queries.FindTagByCode(ctx, hashOf(input.Body.Code))
	if errors.Is(err, pgx.ErrNoRows) {
		s.record(ctx, unknownTag, core.Refused)
		return nil, core.Problem(http.StatusNotFound, "unknown-tag", "the hub does not know this tag")
	}
	if err != nil {
		return nil, fmt.Errorf("look for the tag with a code: %w", err)
	}
	answer, err := s.act(ctx, row, input.Body.Locked)
	if err != nil {
		s.record(ctx, row.ID.String(), outcomeOf(err))
		return nil, err
	}
	if answer.State == stateDone {
		s.record(ctx, row.ID.String(), core.Succeeded)
	}
	return &core.Output[TagTap]{Body: answer}, nil
}

func (s *Service) act(ctx context.Context, row store.Tag, locked bool) (TagTap, error) {
	action, err := actionOf(row)
	if err != nil {
		return TagTap{}, err
	}
	target, err := s.targetOf(ctx, action)
	if err != nil {
		return TagTap{}, inWords(err)
	}
	if locked && target.StartsAgent {
		return TagTap{State: stateLocked, Message: unlockToStart(action, target).In(wording.OfReader(ctx))}, nil
	}
	moment := core.Moment{Kind: core.MomentTag, TagID: row.ID.String(), IsLocked: locked}
	if action == startRules {
		if waiting, err := s.rules.CountStartedBy(ctx, moment); err != nil {
			return TagTap{}, err
		} else if waiting == 0 {
			return TagTap{}, core.Problem(http.StatusConflict, "tag-without-rules", "no rule that is on starts with this tag")
		}
	}
	now := s.now()
	claimed, err := s.queries.ClaimTap(ctx, store.ClaimTapParams{ID: row.ID, TappedAt: now, RestedAt: now.Add(-tapRest)})
	if err != nil {
		return TagTap{}, fmt.Errorf("claim a tap: %w", err)
	}
	if claimed == 0 {
		return TagTap{State: stateRepeated, Message: wording.Say("Tapped twice, this counts once").In(wording.OfReader(ctx))}, nil
	}
	s.events.Publish(events.TagsUpdated, nil)
	s.rules.Note(moment)
	if action == startRules {
		return TagTap{State: stateDone, Message: wording.Say("Started its rules").In(wording.OfReader(ctx))}, nil
	}
	done, err := s.actions.Run(ctx, core.ActionSource{Kind: core.SourceTag, Key: "tag:" + row.ID.String(), Name: nameOf(row, action, target.Name)}, action)
	if err != nil {
		s.release(ctx, row, moment, now)
		return TagTap{}, inWords(err)
	}
	return TagTap{State: stateDone, Message: done.Said.In(wording.OfReader(ctx))}, nil
}

func (s *Service) release(ctx context.Context, row store.Tag, moment core.Moment, tappedAt time.Time) {
	if ctx.Err() != nil {
		return
	}
	started, err := s.rules.CountStartedBy(ctx, moment)
	if err == nil && started == 0 {
		err = s.queries.ReleaseTap(ctx, store.ReleaseTapParams{ID: row.ID, Before: row.LastTappedAt, TappedAt: tappedAt})
	}
	if err != nil {
		s.logger.Error("release a failed tap", "tag", row.ID.String(), "error", err)
		return
	}
	s.events.Publish(events.TagsUpdated, nil)
}

func unlockToStart(action core.Action, target core.ActionTarget) wording.Text {
	if action == startRules {
		return wording.Say("Unlock tsynapse to start its rules")
	}
	return wording.Say("Unlock tsynapse to start %s", target.Name)
}

func inWords(err error) error {
	if errors.Is(err, core.ErrNotFound) {
		return core.Problem(http.StatusConflict, "tag-target-gone", "what this tag needs is gone")
	}
	return err
}

func outcomeOf(err error) core.Outcome {
	var status huma.StatusError
	if errors.As(err, &status) && status.GetStatus() < http.StatusInternalServerError {
		return core.Refused
	}
	return core.Failed
}

func (s *Service) record(ctx context.Context, target string, outcome core.Outcome) {
	if err := s.audit.Record(ctx, tapAction, target, outcome); err != nil {
		s.logger.Error("record a tap", "tag", target, "error", err)
	}
}

func newCode() string {
	code := make([]byte, codeBytes)
	_, _ = rand.Read(code)
	return base64.RawURLEncoding.EncodeToString(code)
}

func hashOf(code string) []byte {
	hash := sha256.Sum256([]byte(code))
	return hash[:]
}
