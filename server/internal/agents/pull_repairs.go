package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	repairByItselfAction = "agent.pull.repair_by_itself"
	repairByHandAction   = "agent.pull.repair_by_hand"

	mostRepairs = 3
	mayNotWrite = "no_right"
)

var errOlderRepair = core.Problem(http.StatusConflict, olderNode, "tsynapse on this computer is too old to tell what a pull request needs. Update it under Devices.")

type AgentRepairByItself struct {
	On        bool       `json:"on"`
	By        string     `json:"by,omitempty" doc:"The name of the device that turned it on"`
	Since     *time.Time `json:"since,omitempty"`
	Repairs   int32      `json:"repairs" doc:"How many repairs an agent began since it was turned on"`
	Most      int32      `json:"most" doc:"After so many repairs it turns itself off and says so"`
	Running   bool       `json:"running,omitempty" doc:"A repair is on its way or an agent works on it"`
	SessionID string     `json:"sessionId,omitempty" format:"uuid" doc:"The session of the last repair"`
}

type RepairPullRequestInput struct {
	PullRequestPathInput

	Body struct {
		PullRequestPlace

		Provider       string `json:"provider" minLength:"1" maxLength:"40" doc:"The agent that repairs when the one that made the pull request cannot go on"`
		Model          string `json:"model,omitempty" maxLength:"100"`
		Effort         string `json:"effort,omitempty" pattern:"^[a-z][a-z0-9_-]{0,39}$"`
		ApprovalPolicy string `json:"approvalPolicy,omitempty" enum:"ask,edit,auto" doc:"What a new agent may do without a question. Without it the setting for this computer holds"`
	}
}

func (s *Service) registerRepairs(api huma.API) {
	huma.Register(api, core.Operation("repair-agent-project-pull-request-by-itself", http.MethodPut, "/agent-projects/{projectId}/pull-requests/{number}/repair-by-itself", tag, "Send failed checks and new comments of a pull request to an agent, without another press", http.StatusNoContent), s.repairByItself)
	huma.Register(api, core.Operation("repair-agent-project-pull-request-by-hand", http.MethodDelete, "/agent-projects/{projectId}/pull-requests/{number}/repair-by-itself", tag, "No longer repair a pull request by itself", http.StatusNoContent), s.repairByHand)
}

func (s *Service) repairOf(ctx context.Context, input *PullRequestPathInput, found *nodelink.AgentWholePullRequest) (*AgentRepairByItself, error) {
	if found.State != nodelink.PullRequestOpen || found.Fork || found.Merge.OpenDiscussions == nil || found.Merge.Hindrance == mayNotWrite {
		return nil, nil
	}
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	row, isOn, err := s.findRepair(ctx, projectID, input.Number)
	if err != nil || !isOn {
		return &AgentRepairByItself{Most: mostRepairs}, err
	}
	return &AgentRepairByItself{
		On: true, By: row.TurnedOnBy, Since: &row.TurnedOnAt, Repairs: row.Repairs, Most: mostRepairs, Running: row.RunID != nil, SessionID: idText(row.SessionID),
	}, nil
}

func idText(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

func (s *Service) findRepair(ctx context.Context, projectID uuid.UUID, number int64) (row store.AgentPullRepair, isOn bool, err error) {
	row, err = s.queries.GetAgentPullRepair(ctx, store.GetAgentPullRepairParams{ProjectID: projectID, Number: number})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentPullRepair{}, false, nil
	}
	if err != nil {
		return store.AgentPullRepair{}, false, fmt.Errorf("find out if a pull request is repaired by itself: %w", err)
	}
	return row, true, nil
}

type repairStanding int

const (
	nothingToRepair repairStanding = iota
	notReadYet
	repairRuns
)

func (s *Service) repairStandingOf(ctx context.Context, projectID uuid.UUID, found *nodelink.AgentWholePullRequest) (repairStanding, error) {
	row, isOn, err := s.findRepair(ctx, projectID, found.Number)
	switch {
	case err != nil || !isOn:
		return nothingToRepair, err
	case row.RunID != nil, slices.Contains([]string{row.RepairedHead, row.AnsweredHead}, found.Head):
		return repairRuns, nil
	case row.ReadThrough.Before(found.ChangedAt):
		return notReadYet, nil
	default:
		return nothingToRepair, nil
	}
}

func (s *Service) repairByItself(ctx context.Context, input *RepairPullRequestInput) (*core.Empty, error) {
	asked := input.Body
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	if caller.Login == "" {
		return nil, huma.Error403Forbidden("only a person can turn this on")
	}
	projectID, err := s.placeOfPull(ctx, &input.PullRequestPathInput, asked.PullRequestPlace)
	if err != nil {
		return nil, err
	}
	release, err := s.holdPull(ctx, projectID, input.Number)
	if err != nil {
		return nil, err
	}
	defer release()
	read, err := s.lookAtPull(ctx, asked.NodeID, asked.Directory, input.Number)
	switch {
	case err != nil:
		return nil, core.NodeError(err)
	case read.PullRequest == nil:
		return nil, huma.Error502BadGateway("GitHub did not answer this computer. Try again")
	case read.PullRequest.State != nodelink.PullRequestOpen:
		return nil, huma.Error409Conflict("it was merged or closed in the meantime")
	case read.PullRequest.Fork:
		return nil, huma.Error409Conflict("it comes from another repository, where agents cannot push")
	case read.PullRequest.Merge.Hindrance == mayNotWrite:
		return nil, huma.Error409Conflict("the account of the GitHub CLI on this computer may not write to the repository")
	}
	_, err = s.wishesOf(ctx, asked.NodeID, asked.Directory, read.PullRequest, s.now())
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errOlderRepair
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	policy := s.policiesFor(ctx, order{policy: asked.ApprovalPolicy, targets: []AgentTarget{{NodeID: asked.NodeID, Provider: asked.Provider}}})[0]
	if policy == readOnlyPolicy {
		policy = askPolicy
	}
	err = s.needPhoneFor(ctx, repairConsent, order{caller: caller, prompt: storable(read.PullRequest.Title), policy: policy, targets: []AgentTarget{{
		NodeID: asked.NodeID, Provider: asked.Provider, Directory: asked.Directory, Model: asked.Model, Effort: asked.Effort,
	}}})
	if err != nil {
		return nil, err
	}
	err = s.queries.RepairAgentPullByItself(ctx, store.RepairAgentPullByItselfParams{
		ProjectID: projectID, Number: input.Number, Title: shorten.To(storable(read.PullRequest.Title), pullRequestTitleMax),
		NodeID: asked.NodeID, Directory: asked.Directory, Provider: asked.Provider, Model: storable(asked.Model), Effort: asked.Effort, ApprovalPolicy: policy,
		Login: caller.Login, DeviceID: caller.DeviceID, TurnedOnBy: core.CallerName(ctx, s.devices, caller), Now: s.now(),
	})
	if err != nil {
		return nil, fmt.Errorf("note that a pull request is repaired by itself: %w", err)
	}
	s.record(ctx, repairByItselfAction, pullTarget(asked.NodeID, projectID, input.Number), core.Succeeded)
	poke.Send(s.repairsMoved)
	return &core.Empty{}, nil
}

func (s *Service) repairByHand(ctx context.Context, input *PullRequestPathInput) (*core.Empty, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	release, err := s.holdPull(ctx, projectID, input.Number)
	if err != nil {
		return nil, err
	}
	defer release()
	row, isOn, err := s.findRepair(ctx, projectID, input.Number)
	if err != nil || !isOn {
		return &core.Empty{}, err
	}
	if err := s.queries.EndAgentPullRepair(ctx, store.EndAgentPullRepairParams{ProjectID: projectID, Number: input.Number}); err != nil {
		return nil, fmt.Errorf("no longer repair a pull request by itself: %w", err)
	}
	s.record(ctx, repairByHandAction, pullTarget(row.NodeID, projectID, input.Number), core.Succeeded)
	s.expectMerges()
	return &core.Empty{}, nil
}

func (s *Service) wishesOf(ctx context.Context, nodeID, folder string, found *nodelink.AgentWholePullRequest, since time.Time) (wishes nodelink.AgentPullWishes, err error) {
	err = s.call(ctx, pullRequestsTimeout, nodeID, nodelink.MethodAgentPullWishes, nodelink.AgentPullWishesAsk{
		AgentPullRequestAsk: nodelink.AgentPullRequestAsk{Directory: folder, Number: found.Number},
		Branch:              found.Branch, Base: found.Base, Head: found.Head, Since: since,
	}, &wishes)
	return wishes, err
}
