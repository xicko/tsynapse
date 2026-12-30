package agents

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostWorkersAtWork = 40
	mostWorkerStarts  = 30
	mostCrewMessages  = 60
	crewWindow        = time.Hour
)

func (s *Service) startWorker(ctx context.Context, asking seat, wanted nodelink.CrewStart) (string, error) {
	if asking.session.Plan == planWanted {
		return "", errPlanFirst
	}
	if !s.isStillWanted(asking.session) {
		return "", errAskerGone
	}
	task, err := crewText(wanted.Task, "what the worker has to do")
	if err != nil {
		return "", err
	}
	if wanted.Permissions != "" && !slices.Contains(policiesByReach, wanted.Permissions) {
		return "", crewRefusalError("These permissions do not exist. Choose one of " + strings.Join(policiesByReach, ", ") + ".")
	}
	if len(wanted.Model) > modelLimit || len(wanted.Effort) > effortLimit {
		return "", crewRefusalError("There is no such model or effort.")
	}
	wanted.Task = task
	provider := cmp.Or(strings.ToLower(strings.TrimSpace(wanted.Agent)), asking.session.Provider)
	place, err := s.placeFor(ctx, asking, wanted, provider)
	if err != nil {
		return "", err
	}
	defer place.release()
	ruleID, waits, err := s.needOwner(ctx, asking, place, provider, wanted)
	if err != nil || waits != "" {
		return waits, err
	}
	worker, err := s.begin(context.WithoutCancel(ctx), asking, wanted, provider, place, begunWorker{ruleID: ruleID})
	if err != nil {
		return "", err
	}
	return s.saidOfStart(worker, place.computer) + place.why, nil
}

type begunWorker struct {
	key    string
	ruleID *uuid.UUID
}

func askerOfWorkers(manager store.AgentSession) identity.Caller {
	asker := askerOf(manager)
	asker.DeviceID = manager.CreatedBy
	return asker
}

func (s *Service) begin(ctx context.Context, asking seat, wanted nodelink.CrewStart, provider string, place workerPlace, begun begunWorker) (store.AgentSession, error) {
	created, err := s.createWorker(ctx, order{
		caller: askerOfWorkers(asking.session), prompt: fromManager(taskOpening, wanted.Task), title: wanted.Name, titleBy: titleByManager, policy: place.policy,
		begunBy: begunByManager, attachments: []uuid.UUID{}, manager: &asking.session.ID, key: begun.key,
		targets: []AgentTarget{{NodeID: place.computer.nodeID, Provider: provider, Directory: place.computer.folder, Model: wanted.Model, Effort: wanted.Effort, WorktreeFrom: place.branch}},
	})
	if err != nil {
		return store.AgentSession{}, err
	}
	s.noteRuleUsed(ctx, begun.ruleID, created.ID)
	return s.openWorker(ctx, created.ID, place.computer.name)
}

func (s *Service) openWorker(ctx context.Context, id uuid.UUID, computer string) (store.AgentSession, error) {
	if err := s.openLate(ctx, id); err != nil {
		return store.AgentSession{}, err
	}
	worker, err := s.find(ctx, id)
	if err != nil || isActive(worker.State) {
		return worker, err
	}
	if err := s.queries.OvertakeAgentCrewNotes(ctx, store.OvertakeAgentCrewNotesParams{WorkerID: id, At: s.now()}); err != nil {
		return store.AgentSession{}, fmt.Errorf("note that a manager knows of a failed start: %w", err)
	}
	return store.AgentSession{}, crewRefusalError("The worker did not start on " + computer + ": " + shorten.Line(worker.Failure, detailLimit) + ".")
}

func (s *Service) offersAgent(computer crewComputer, name string) error {
	index := slices.IndexFunc(computer.providers, func(provider nodelink.AgentProvider) bool { return provider.Name == name })
	if index < 0 {
		return crewRefusalError(computer.name + ": " + s.computerSays(computer) + ".")
	}
	if trouble := s.troubleOf(computer.providers[index]); trouble != "" {
		return crewRefusalError(nameOf(name) + " cannot work on " + computer.name + trouble + ".")
	}
	return nil
}

func (s *Service) policyOfWorker(ctx context.Context, manager store.AgentSession, provider, nodeID, wanted string) string {
	policy := mostOf(manager)
	settings, err := s.settings.Current(ctx)
	if err != nil {
		s.logger.Error("read what a new agent may do", "error", err)
		policy = narrower(policy, askPolicy)
	}
	return narrower(narrower(policy, settings.AgentPolicy(provider, nodeID)), wanted)
}

func (s *Service) branchFor(ctx context.Context, computer crewComputer, policy, wanted string) (string, error) {
	if !computer.holdsRepository() {
		if wanted != "" {
			return "", crewRefusalError("There is no Git repository on " + computer.name + ", so there is no branch to begin from.")
		}
		return "", nil
	}
	if policy == readOnlyPolicy && wanted == "" {
		return "", nil
	}
	var known nodelink.AgentBranches
	err := s.call(ctx, listTimeout, computer.nodeID, nodelink.MethodAgentBranches, nodelink.AgentBranchesAsk{Directory: computer.folder}, &known)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return "", errNoWorktrees
	}
	if err != nil {
		return "", err
	}
	if known.Obstacle == nodelink.ObstacleNoRepository && computer.kind == placeGuessed && wanted == "" {
		return "", nil
	}
	if known.Obstacle != "" {
		return "", crewRefusalError("No worktree can begin on " + computer.name + ": " + whyNoWorktree[known.Obstacle] + ".")
	}
	var names []string
	for _, branch := range known.Branches {
		if branch.Name == wanted || wanted == "" && branch.Current {
			return branch.Name, nil
		}
		names = append(names, branch.Name)
	}
	if wanted == "" {
		return "", crewRefusalError("The folder on " + computer.name + " is on no branch now. Name the branch that the worker begins from: " + someOf(names) + ".")
	}
	return "", crewRefusalError(computer.name + " has no such branch. It has " + someOf(names) + ". A branch from another computer has to be fetched there first.")
}

var whyNoWorktree = map[string]string{
	nodelink.ObstacleNoGit:        "Git is not installed there",
	nodelink.ObstacleNoRepository: "there is no Git repository in its folder any more",
	nodelink.ObstacleSlow:         "Git did not answer in time",
	nodelink.ObstacleAbove:        "the repository begins above the folders in which agents may work",
	nodelink.ObstacleNoCommit:     "the repository has no commit yet",
	nodelink.ObstacleUnreadable:   "Git cannot read the repository",
}

const branchesNamed = 20

func someOf(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	shown := make([]string, 0, branchesNamed)
	for _, name := range names[:min(len(names), branchesNamed)] {
		shown = append(shown, shorten.Line(name, branchLimit))
	}
	if left := len(names) - len(shown); left > 0 {
		return fmt.Sprintf("%s and %d more", strings.Join(shown, ", "), left)
	}
	return strings.Join(shown, ", ")
}

func (s *Service) createWorker(ctx context.Context, wanted order) (store.AgentSession, error) {
	target := wanted.targets[0]
	if target.WorktreeFrom == "" && wanted.policy != readOnlyPolicy {
		release, err := s.holdFolder(ctx, target.NodeID, target.Directory, *wanted.manager)
		if err != nil {
			return store.AgentSession{}, err
		}
		defer release()
	}
	created, err := s.create(ctx, wanted, []string{wanted.policy})
	if err != nil {
		return store.AgentSession{}, err
	}
	return created[0], nil
}

func (s *Service) saidOfStart(worker store.AgentSession, computer crewComputer) string {
	said := s.named(worker, computer.name) + " " + s.doing(worker, "") + "."
	if worker.WorktreeBranch != "" {
		said += " It has a worktree from " + worker.WorktreeFrom + " on the new branch " + worker.WorktreeBranch + "."
	}
	return said + " It " + policyWords[worker.ApprovalPolicy] + ". Its news come to you by themselves."
}

func (a *arrangement) hire(ctx context.Context, worker store.AgentSession, managerID uuid.UUID) (store.AgentSession, error) {
	manager, err := a.queries.GetAgentSession(ctx, managerID)
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("read the manager of a project: %w", err)
	}
	if manager.ProjectID == nil {
		return store.AgentSession{}, errNotLeading
	}
	project, err := a.project(ctx, *manager.ProjectID)
	if err != nil {
		return store.AgentSession{}, err
	}
	if project.ManagerID == nil || *project.ManagerID != managerID {
		return store.AgentSession{}, errNotLeading
	}
	count, err := a.queries.CountAgentCrew(ctx, store.CountAgentCrewParams{ProjectID: project.ID, ManagerID: managerID, Starting: worker.ID, Earliest: a.now.Add(-crewWindow)})
	switch {
	case err != nil:
		return store.AgentSession{}, fmt.Errorf("count the workers of a project: %w", err)
	case count.AtWork >= mostWorkersAtWork:
		return store.AgentSession{}, errCrewFull
	case count.Starts >= mostWorkerStarts:
		return store.AgentSession{}, errCrewStarts
	}
	isApart := worker.ProjectID == nil || *worker.ProjectID != project.ID
	err = a.queries.PlaceAgentSession(ctx, store.PlaceAgentSessionParams{ID: worker.ID, ProjectID: project.ID, ProjectChosen: isApart, IsWorker: true})
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("give a worker its project: %w", err)
	}
	a.changed[project.ID] = true
	worker.ProjectID, worker.ProjectChosen, worker.IsWorker = &project.ID, isApart, true
	return worker, nil
}
