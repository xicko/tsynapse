package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	allowWorkersAction  = "agent.allow_workers"
	startByRuleAction   = "agent.allow_workers.use"
	removeWorkersAction = "agent.allow_workers.remove"
	turnOnWorkersAction = "agent.allow_workers.turn_on"

	noAnswerAbout = "The owner did not answer whether workers of this project may run on "
	unwantedOn    = "The owner does not want workers of this project on "
)

const (
	mayStart = iota
	ownerIsAsked
	ownerNotAsked
	ownerRefused
)

var (
	errWorkerProject  = errors.New("the agent that asks belongs to another project now, so this request no longer counts")
	errWorkerComputer = errors.New("agents may no longer run on the computer of this request")
)

type askedWorker struct {
	ProjectID uuid.UUID `json:"projectId"`
	Project   string    `json:"project"`
	NodeID    string    `json:"nodeId"`
	Name      string    `json:"name"`
}

type AgentWorker struct {
	Name    string `json:"name" doc:"What the worker is called that asks first"`
	Project string `json:"project" doc:"The name of the project when it asked"`
	NodeID  string `json:"nodeId" doc:"The computer where it would start"`
}

type AgentWorkerRule struct {
	ID        string     `json:"id" format:"uuid"`
	ProjectID string     `json:"projectId" format:"uuid"`
	Project   string     `json:"project" doc:"The name of the project"`
	NodeID    string     `json:"nodeId" doc:"The computer where workers of the project may start"`
	MadeBy    string     `json:"madeBy" doc:"The name of the device that allowed it"`
	MadeAt    time.Time  `json:"madeAt"`
	UsedAt    *time.Time `json:"usedAt,omitempty" doc:"When a worker started there last. Missing when none did"`
	Uses      int64      `json:"uses"`
	Off       bool       `json:"off,omitempty" doc:"True after a restore of the hub from a backup. The next worker asks until somebody turns this on again"`
}

func toWorkerRule(kept store.AgentApprovalRule, project store.AgentProject) AgentWorkerRule {
	return AgentWorkerRule{
		ID: kept.ID.String(), ProjectID: project.ID.String(), Project: projectName(project), NodeID: kept.NodeID,
		MadeBy: kept.MadeBy, MadeAt: kept.MadeAt, UsedAt: kept.UsedAt, Uses: kept.Uses, Off: kept.OffSince != nil,
	}
}

func toWorker(row store.AgentApproval) (*AgentWorker, error) {
	if row.Worker == nil {
		return nil, nil
	}
	asked, err := workerOf(row)
	if err != nil {
		return nil, err
	}
	return &AgentWorker{Name: asked.Name, Project: asked.Project, NodeID: asked.NodeID}, nil
}

func workerOf(row store.AgentApproval) (askedWorker, error) {
	var asked askedWorker
	if err := json.Unmarshal(row.Worker, &asked); err != nil {
		return askedWorker{}, fmt.Errorf("read which worker waits for the owner: %w", err)
	}
	return asked, nil
}

func keyOfWorkers(projectID uuid.UUID, nodeID string) string {
	return "workers " + projectID.String() + " " + nodeID
}

func (s *Service) useWorkerRule(ctx context.Context, projectID uuid.UUID, nodeID string) (*uuid.UUID, error) {
	ruleID, err := s.queries.UseAgentWorkerRule(ctx, store.UseAgentWorkerRuleParams{Now: s.now(), ProjectID: projectID, NodeID: nodeID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("look whether workers may start on a computer: %w", err)
	}
	return &ruleID, nil
}

func (c *change) keepWorkerRule(ctx context.Context, asked store.AgentApproval, madeBy string) (*uuid.UUID, error) {
	worker, err := workerOf(asked)
	if err != nil {
		return nil, err
	}
	if c.session.ProjectID == nil || *c.session.ProjectID != worker.ProjectID {
		return nil, errWorkerProject
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("create an id for an approval rule: %w", err)
	}
	kept, err := c.queries.KeepAgentWorkerRule(ctx, store.KeepAgentWorkerRuleParams{
		ID: id, Key: keyOfWorkers(worker.ProjectID, worker.NodeID), NodeID: worker.NodeID, ProjectID: worker.ProjectID, MadeBy: madeBy, MadeAt: c.now,
	})
	if err != nil {
		return nil, fmt.Errorf("note where workers may start: %w", err)
	}
	return &kept, nil
}

func (s *Service) checkWorkerYes(ctx context.Context, caller identity.Caller, asked store.AgentApproval) error {
	worker, err := workerOf(asked)
	if err != nil {
		return err
	}
	if err := s.checkWorkerGiver(ctx, caller, worker.NodeID); err != nil {
		return err
	}
	trusted, err := s.trust.TrustedWith(ctx, nodelink.CapabilityAgent)
	if err != nil {
		return fmt.Errorf("list the computers that may run agents: %w", err)
	}
	if !slices.ContainsFunc(trusted, func(node core.TrustedNode) bool { return node.ID == worker.NodeID }) {
		return errWorkerComputer
	}
	return nil
}

func (s *Service) checkWorkerGiver(ctx context.Context, caller identity.Caller, nodeID string) error {
	if caller.DeviceID == nodeID {
		return notGiverError("a computer cannot allow this for itself, use another device")
	}
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return fmt.Errorf("find out who may allow workers on a computer: %w", err)
	}
	if refusal != "" {
		return notGiverError(refusal)
	}
	return nil
}

func (s *Service) lastWorkerAsks(ctx context.Context, queries *store.Queries, projectID uuid.UUID) (map[string]store.AgentApproval, error) {
	rows, err := queries.ListLastAgentWorkerAsks(ctx, projectID.String())
	if err != nil {
		return nil, fmt.Errorf("list what the owner was asked about workers: %w", err)
	}
	asks := make(map[string]store.AgentApproval, len(rows))
	for _, row := range rows {
		asked, err := workerOf(row)
		if err != nil {
			return nil, err
		}
		asks[asked.NodeID] = row
	}
	return asks, nil
}

func isNo(asked store.AgentApproval) bool {
	return asked.Status == statusDenied && asked.DecidedBy != "" || asked.Status == statusExpired
}

func (s *Service) mayAskAgain(ctx context.Context, asking seat, asked store.AgentApproval) (bool, error) {
	if !isNo(asked) {
		return true, nil
	}
	spokenAt, err := s.queries.GetLastWordOfOwner(ctx, asking.session.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find when the owner wrote to an agent: %w", err)
	}
	return asked.DecidedAt != nil && spokenAt.After(*asked.DecidedAt), nil
}

func whyNoWorkers(asked store.AgentApproval, computer string) string {
	if asked.Status == statusExpired {
		return noAnswerAbout + computer + ", and that is a no."
	}
	return unwantedOn + computer + "."
}

func (s *Service) clearComputers(ctx context.Context, asking seat, computers []crewComputer) error {
	allowed, err := s.queries.ListNodesForAgentWorkers(ctx, asking.project.ID)
	if err != nil {
		return fmt.Errorf("list where workers may start: %w", err)
	}
	asks, err := s.lastWorkerAsks(ctx, s.queries, asking.project.ID)
	if err != nil {
		return err
	}
	for index := range computers {
		computer := &computers[index]
		asked, wasAsked := asks[computer.nodeID]
		computer.clearance = ownerNotAsked
		switch {
		case computer.nodeID == asking.session.NodeID || slices.Contains(allowed, computer.nodeID):
			computer.clearance = mayStart
		case wasAsked && asked.Status == statusPending:
			computer.clearance = ownerIsAsked
		case wasAsked:
			mayAsk, err := s.mayAskAgain(ctx, asking, asked)
			if err != nil {
				return err
			}
			if !mayAsk {
				computer.clearance, computer.refusal = ownerRefused, whyNoWorkers(asked, computer.name)
			}
		}
	}
	return nil
}

func (s *Service) withoutRefused(ctx context.Context, asking seat, able []crewComputer, refusals []string) (left []crewComputer, all []string, err error) {
	if err := s.clearComputers(ctx, asking, able); err != nil {
		return nil, nil, err
	}
	for _, computer := range able {
		if computer.clearance == ownerRefused {
			refusals = append(refusals, computer.refusal)
			continue
		}
		left = append(left, computer)
	}
	return left, refusals, nil
}
