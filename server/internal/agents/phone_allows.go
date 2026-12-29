package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	startConsent        = "agent.start"
	policyConsent       = "agent.policy"
	managerConsent      = "agent.manager"
	instructionsConsent = "agent.instructions"
	repairConsent       = "agent.repair"
	scheduleConsent     = "agent.schedule"
)

func (s *Service) startOnce(ctx context.Context, wanted order) ([]store.AgentSession, error) {
	if wanted.key != "" {
		if made, err := s.earlier(ctx, wanted); err != nil || len(made) > 0 {
			return made, errors.Join(err, wanted.compare(made))
		}
	}
	if err := s.needPhoneToStart(ctx, wanted); err != nil {
		return nil, err
	}
	return s.start(ctx, wanted)
}

func (s *Service) needPhoneToStart(ctx context.Context, wanted order) error {
	return s.needPhoneFor(ctx, startConsent, wanted)
}

func (s *Service) needPhoneFor(ctx context.Context, kind string, wanted order) error {
	usual := wanted
	usual.policy = ""
	within, policies := s.policiesFor(ctx, usual), s.policiesFor(ctx, wanted)
	isWithin := !wanted.asManager
	starts := make([]wording.Text, 0, len(wanted.targets))
	for index, target := range wanted.targets {
		if target.NodeID != wanted.caller.DeviceID || core.ReachOf(policies[index]) > core.ReachOf(within[index]) {
			isWithin = false
		}
		agent, computer, does := nameOf(target.Provider), core.NameOf(ctx, s.devices, target.NodeID), core.WhatItDoes(policies[index])
		if target.Directory == "" {
			starts = append(starts, wording.Say("%s on %s, and %s", agent, computer, does))
		} else {
			starts = append(starts, wording.Say("%s on %s, in %s, and %s", agent, computer, target.Directory, does))
		}
	}
	if isWithin {
		return nil
	}
	says := wording.Say("Start %s", wording.Join(starts, "; "))
	switch {
	case kind == scheduleConsent:
		says = wording.Say("Start by itself, on a schedule: %s", wording.Join(starts, "; "))
	case kind == repairConsent:
		says = wording.Say("Repair a pull request by itself: %s", wording.Join(starts, "; "))
	case wanted.asManager:
		says = wording.Say("%s. It may start other agents on your computers", says)
	}
	if wanted.fork.conversation != "" {
		says = wording.Say("%s. It goes on with the conversation “%s”", says, shorten.Line(wanted.title, questionTitleLimit))
	}
	if count := len(wanted.attachments); count > 0 {
		says = wording.Counted(count, wording.Say("%s, with a file", says), wording.Say("%s, with %d files", says, count))
	}
	return s.consents.Need(ctx, core.Consent{
		Kind: kind, Says: says, Detail: wanted.prompt,
		Subject: []any{wanted.prompt, wanted.title, wanted.targets, policies, wanted.planFirst, wanted.asManager, wanted.attachments, wanted.fork.conversation},
	})
}

func (s *Service) needPhoneToLoosen(ctx context.Context, sessionID uuid.UUID, policy string) error {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	if policy == "" || core.ReachOf(policy) <= core.ReachOf(session.ApprovalPolicy) {
		return nil
	}
	return s.consents.Need(ctx, core.Consent{
		Kind: policyConsent, Subject: []any{sessionID, policy},
		Says: wording.Say("Let “%s” do more: %s", shorten.Line(session.Title, questionTitleLimit), core.WhatItDoes(policy)),
	})
}

func (s *Service) needPhoneToLead(ctx context.Context, sessionID uuid.UUID) error {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	return s.consents.Need(ctx, core.Consent{
		Kind: managerConsent, Subject: sessionID,
		Says: wording.Say("Let “%s” start other agents on your computers", shorten.Line(session.Title, questionTitleLimit)),
	})
}

func (s *Service) needPhoneToTakeOver(ctx context.Context, sessionID uuid.UUID) error {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	managers, err := s.queries.ListAgentManagers(ctx, []uuid.UUID{sessionID})
	if err != nil {
		return fmt.Errorf("look for the manager of a project: %w", err)
	}
	if len(managers) > 0 && !session.WasWorker {
		return nil
	}
	return s.needPhoneToLead(ctx, sessionID)
}

func (s *Service) mayChooseManagers(ctx context.Context) (bool, error) {
	err := s.consents.Need(ctx, core.Consent{Kind: managerConsent, Quiet: true})
	if core.HasProblem(err, core.NeedsPhone) {
		return false, nil
	}
	return err == nil, err
}

func (s *Service) needPhoneToInstruct(ctx context.Context, wanted *SaveAgentInstructionsInput) error {
	caller, _ := identity.FromContext(ctx)
	file := wanted.Body
	if file.NodeID == caller.DeviceID {
		return nil
	}
	return s.consents.Need(ctx, core.Consent{
		Kind: instructionsConsent, Subject: file, Detail: file.Text,
		Says: wording.Say("Save %s on %s, in %s. Every agent there follows it", file.Name, core.NameOf(ctx, s.devices, file.NodeID), cmp.Or(file.Directory, "~")),
	})
}

func (s *Service) NeedPhoneToSchedule(ctx context.Context, wanted core.ScheduledPrompt) error {
	if wanted.SessionID != "" {
		return nil
	}
	return s.needPhoneFor(ctx, scheduleConsent, order{
		caller: wanted.Maker, prompt: wanted.Text, policy: wanted.ApprovalPolicy, planFirst: wanted.PlanFirst,
		targets: []AgentTarget{{
			NodeID: wanted.NodeID, Provider: wanted.Provider, Directory: wanted.Directory, Model: wanted.Model, Effort: wanted.Effort, WorktreeFrom: wanted.WorktreeFrom,
		}},
	})
}
