package agents

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

type order struct {
	caller  identity.Caller
	prompt  string
	title   string
	titleBy string
	policy  string
	targets []AgentTarget
	key     string

	attachments []uuid.UUID
	planFirst   bool
	asManager   bool
	begunBy     string
	allowance   AgentAllowance
	runID       *uuid.UUID
	manager     *uuid.UUID
	fork        forkOrder
	judges      *uuid.UUID
	about       subject
}

type forkOrder struct {
	source       *uuid.UUID
	sequence     int64
	conversation string
	project      *uuid.UUID
	wish         *nodelink.AgentFork
}

func (o order) sessionFor(target AgentTarget) store.CreateAgentSessionParams {
	begun := store.CreateAgentSessionParams{
		NodeID:       storable(target.NodeID),
		Provider:     storable(target.Provider),
		Directory:    storable(target.Directory),
		Title:        o.titleAt(target),
		TitleBy:      writerOfTitle(o.title, o.titleBy),
		Prompt:       o.prompt,
		Model:        storable(target.Model),
		Effort:       target.Effort,
		CreatedBy:    o.caller.DeviceID,
		Attachments:  o.attachments,
		WorktreeFrom: storable(target.WorktreeFrom),
		BegunBy:      o.begunBy,

		ProjectID:        o.fork.project,
		ProjectChosen:    o.fork.project != nil,
		ForkedFrom:       o.fork.source,
		ForkedAt:         o.fork.sequence,
		ConversationFrom: o.fork.conversation,
		IsQuestion:       target.Question,
		AskedLogin:       o.caller.Login,
		AskedTags:        append([]string{}, o.caller.Tags...),
		OpinionOf:        o.judges,
		OpinionAt:        o.about.sequence,
		OpinionOn:        o.about.approval,
		OpinionChanges:   o.about.changes,
	}
	if o.key != "" {
		begun.RequestKey = &o.key
	}
	if o.planFirst {
		begun.Plan = planWanted
	}
	return begun
}

func (o order) isAnsweredBy(session store.AgentSession, target AgentTarget) bool {
	if session.Prompt != o.prompt || !slices.Equal(session.Attachments, o.attachments) || (session.ForkedFrom == nil) != (o.fork.source == nil) || (session.OpinionOf == nil) != (o.judges == nil) ||
		session.ConversationFrom != o.fork.conversation {
		return false
	}
	if session.OpinionOf != nil {
		return *session.OpinionOf == *o.judges && o.about.is(subjectOf(session)) && session.Provider == target.Provider
	}
	if session.ForkedFrom != nil {
		return *session.ForkedFrom == *o.fork.source && session.ForkedAt == o.fork.sequence
	}
	if session.IsQuestion != target.Question || !target.Question && session.Directory != storable(target.Directory) {
		return false
	}
	return (o.policy == "" || session.BegunPolicy == o.policy) && (session.Plan != "") == o.planFirst && session.NodeID == storable(target.NodeID) &&
		session.Provider == storable(target.Provider) && session.BegunModel == storable(target.Model) &&
		session.BegunEffort == target.Effort && session.WorktreeFrom == storable(target.WorktreeFrom)
}

func (o order) compare(sessions []store.AgentSession) error {
	if !slices.EqualFunc(sessions, o.targets, o.isAnsweredBy) {
		return errReused
	}
	return nil
}

func (s *Service) earlier(ctx context.Context, order order) ([]store.AgentSession, error) {
	sessions, err := s.queries.ListRepeatedAgentSessions(ctx, store.ListRepeatedAgentSessionsParams{CreatedBy: order.caller.DeviceID, RequestKey: order.key})
	if err != nil {
		return nil, fmt.Errorf("look for sessions of the same request: %w", err)
	}
	return sessions, nil
}

func (s *Service) repeated(ctx context.Context, order order) ([]store.AgentSession, error) {
	sessions, err := s.earlier(ctx, order)
	if err != nil {
		return nil, err
	}
	return sessions, order.compare(sessions)
}

func titleFor(chosen, provider, directory string) string {
	if title := shorten.Line(chosen, titleLimit); title != "" {
		return title
	}
	folder := path.Base(strings.ReplaceAll(directory, `\`, "/"))
	return shorten.Line(provider+" in "+folder, titleLimit)
}
