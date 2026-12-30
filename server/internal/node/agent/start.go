package agent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) start(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentStart
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the start request is not valid")
	}
	if err := checkStart(request); err != nil {
		return nil, err
	}
	provider, program, err := e.providerFor(ctx, request.Provider)
	if err != nil {
		return nil, err
	}
	if err := e.checkMemory(ctx, provider, program, request.ResumeToken); err != nil {
		return nil, err
	}
	directory, worktree, err := e.workplace(ctx, request)
	if err != nil {
		return nil, err
	}
	attached, err := e.attachments.collect(ctx, request.SessionID, request.Attachments)
	if err != nil {
		return nil, err
	}
	started := nodelink.AgentStarted{Instance: e.instance, Worktree: worktree}
	if request.Question {
		started.Directory = directory
	} else {
		e.tracker.begin(ctx, request.SessionID, directory)
	}
	opened, err := e.reserve(ctx, request, directory)
	if err != nil {
		return nil, err
	}
	if opened == nil {
		return started, nil
	}
	e.equip(ctx, opened, provider, program, request, directory)
	if err := opened.open(provider, program, request, directory, attached); err != nil {
		e.logger.Error("start an agent", "session", request.SessionID, "provider", request.Provider, "error", err)
		e.release(opened)
		return nil, nodelink.Errorf(nodelink.CodeInternal, "the agent did not start")
	}
	e.logger.Info("an agent started", "session", request.SessionID, "run", request.Run, "provider", request.Provider)
	go func() {
		<-opened.done
		e.release(opened)
	}()
	return started, nil
}

func (e *Executor) equip(ctx context.Context, opened *session, provider provider, program string, request nodelink.AgentStart, directory string) {
	opened.attachments, opened.limits, opened.limit, opened.consent = e.attachments, e.limits, e.limit, e.consent
	if !request.Question {
		opened.copy = e.workingCopyOf(ctx, directory)
	}
	e.limit.tell(opened)
	opened.skills = e.giveSkills(ctx, provider, request.SkillsOff)
	opened.withoutAuto, opened.suggests = e.startsWith(ctx, provider, program, request)
	opened.lacksOption = provider.name() == codexName && e.codexLacksOption(ctx, program)
}

func (e *Executor) providerFor(ctx context.Context, name string) (provider, string, error) {
	index := slices.IndexFunc(e.providers, func(provider provider) bool { return provider.name() == name })
	if index < 0 {
		return nil, "", nodelink.Errorf(nodelink.CodeInvalid, "the agent %q is not known", name)
	}
	program, err := e.locate(ctx, name)
	if errors.Is(err, errNotInstalled) {
		return nil, "", nodelink.Errorf(nodelink.CodeNotFound, "%s is not installed on this computer", name)
	}
	if err != nil {
		return nil, "", nodelink.Errorf(nodelink.CodeNotFound, "%s", err)
	}
	return e.providers[index], program, nil
}

func checkStart(request nodelink.AgentStart) error {
	switch {
	case uuid.Validate(request.SessionID) != nil || request.Run < 1 || request.LastEvent < 0:
		return nodelink.Errorf(nodelink.CodeInvalid, "the session is not valid")
	case strings.TrimSpace(request.Prompt) == "" && len(request.Attachments) == 0:
		return nodelink.Errorf(nodelink.CodeInvalid, "the prompt is blank")
	case len(request.SkillsOff) > nodelink.MostSkillsTurnedOff:
		return errBadSkillChoice
	case len(request.MCPServersOff) > nodelink.MostMCPServersOff:
		return errBadServerChoice
	case request.Fork != nil && (request.ResumeToken != "" || !isForkable(*request.Fork)):
		return errBadFork
	case request.Question && request.Worktree != nil:
		return nodelink.Errorf(nodelink.CodeInvalid, "a question has no worktree")
	case request.Plans && request.ApprovalPolicy == policyReadOnly:
		return nodelink.Errorf(nodelink.CodeInvalid, "a session that may only read has no plan to approve")
	}
	return choices{model: request.Model, effort: request.Effort, policy: request.ApprovalPolicy}.check()
}
