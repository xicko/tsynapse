package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	removeWorktreeAction = "agent.worktree.remove"

	makingTimeout   = 35 * time.Second
	removingTimeout = 50 * time.Second
	mostBranches    = 400
	branchLimit     = 250
	ignoredNamesMax = 20
)

var (
	branchObstacles = []string{
		nodelink.ObstacleNoGit, nodelink.ObstacleNoRepository, nodelink.ObstacleSlow, nodelink.ObstacleAbove, nodelink.ObstacleNoCommit, nodelink.ObstacleUnreadable,
	}

	errNoWorktrees     = errors.New("this computer runs an older version of tsyn, which cannot make worktrees. Update it")
	errNoWorktree      = errors.New("this session has no worktree")
	errWorktreeRemoved = errors.New("the worktree of this session was removed, start a new session")
	errWorktreeInUse   = errors.New("the agent still works, stop it before you remove its worktree")
	errCannotBranch    = core.Problem(http.StatusConflict, olderNode, "This computer runs an older version of tsyn, which cannot make worktrees. Update it.")
)

type AgentWorktree struct {
	From      string `json:"from" doc:"The branch that it began from"`
	Directory string `json:"directory,omitempty" doc:"Where the agent works. Missing until the computer made it"`
	Branch    string `json:"branch,omitempty" doc:"The new branch in it"`
	Removed   bool   `json:"removed,omitempty" doc:"It was removed, so the session cannot continue"`
}

type AgentBranchesInput struct {
	NodeID    string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
	Directory string `query:"directory" required:"true" minLength:"1" maxLength:"1000"`
}

type AgentBranch struct {
	Name      string    `json:"name"`
	Current   bool      `json:"current" doc:"The folder is on this branch"`
	ChangedAt time.Time `json:"changedAt" doc:"When its last commit was made"`
}

type AgentBranchList struct {
	Obstacle string        `json:"obstacle,omitempty" enum:"no_git,no_repository,slow,above,no_commit,unreadable" doc:"Why no worktree can begin here. The repository begins above the folders where agents may work, or it has no commit yet"`
	Items    []AgentBranch `json:"items" nullable:"false" doc:"The last changed first"`
}

type RemoveWorktreeInput struct {
	PathInput
	Body struct {
		Force bool `json:"force,omitempty" doc:"Also throw away what is not committed or on no branch"`
	}
}

type AgentWorktreeRemoval struct {
	Removed bool  `json:"removed" doc:"False when it holds something that would be lost, and nobody said yes to that"`
	Files   int64 `json:"files" doc:"Files with changes that are not committed"`
	Commits int64 `json:"commits" doc:"Commits that are on no branch"`

	Ignored      []string `json:"ignored" nullable:"false" doc:"The first files that Git ignores and that no tool makes again, such as .env or a local database"`
	IgnoredCount int64    `json:"ignoredCount" doc:"How many of them there are"`
}

func (s *Service) registerWorktrees(api huma.API) {
	huma.Register(api, core.Operation("list-agent-branches", http.MethodGet, "/agent-branches", tag, "List the branches that a worktree for an agent can begin from", http.StatusOK), s.listBranches)
	huma.Register(api, core.Operation("remove-agent-worktree", http.MethodPost, "/agent-sessions/{sessionId}/remove-worktree", tag, "Remove the worktree of an agent session that does not work, unless something in it would be lost", http.StatusOK), s.removeWorktree)
}

func toWorktree(row store.AgentSession) *AgentWorktree {
	if row.WorktreeFrom == "" {
		return nil
	}
	return &AgentWorktree{From: row.WorktreeFrom, Directory: row.WorktreeDirectory, Branch: row.WorktreeBranch, Removed: row.WorktreeRemoved}
}

func workFolder(session store.AgentSession) string {
	return cmp.Or(session.WorktreeDirectory, session.Directory)
}

func (s *Service) listBranches(ctx context.Context, input *AgentBranchesInput) (*PrivateOutput[AgentBranchList], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	var found nodelink.AgentBranches
	err := s.call(ctx, listTimeout, input.NodeID, nodelink.MethodAgentBranches, nodelink.AgentBranchesAsk{Directory: input.Directory}, &found)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errCannotBranch
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	list := AgentBranchList{Obstacle: known(found.Obstacle, branchObstacles, nodelink.ObstacleUnreadable), Items: []AgentBranch{}}
	for _, branch := range found.Branches[:min(len(found.Branches), mostBranches)] {
		if branch.Name != "" && len(branch.Name) <= branchLimit {
			list.Items = append(list.Items, AgentBranch{Name: branch.Name, Current: branch.Current, ChangedAt: branch.ChangedAt})
		}
	}
	return &PrivateOutput[AgentBranchList]{CacheControl: privateAnswer, Body: list}, nil
}

func (s *Service) removeWorktree(ctx context.Context, input *RemoveWorktreeInput) (*PrivateOutput[AgentWorktreeRemoval], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	left, err := s.clearWorktree(context.WithoutCancel(ctx), caller, sessionID, input.Body.Force)
	if err != nil || left.Removed {
		s.recordOutcome(ctx, removeWorktreeAction, sessionID, err)
	}
	if err != nil {
		return nil, problem(clientError(err))
	}
	return &PrivateOutput[AgentWorktreeRemoval]{CacheControl: privateAnswer, Body: toRemoval(left)}, nil
}

func toRemoval(left nodelink.AgentWorktreeLeft) AgentWorktreeRemoval {
	return AgentWorktreeRemoval{
		Removed: left.Removed, Files: max(left.Files, 0), Commits: max(left.Commits, 0),
		Ignored: namesOfIgnored(left.Ignored), IgnoredCount: max(left.IgnoredCount, 0),
	}
}

func namesOfIgnored(told []string) []string {
	names := []string{}
	for _, name := range told[:min(len(told), ignoredNamesMax)] {
		if len(name) <= changedPathMax {
			names = append(names, name)
		}
	}
	return names
}

func (s *Service) clearWorktree(ctx context.Context, caller identity.Caller, sessionID uuid.UUID, force bool) (nodelink.AgentWorktreeLeft, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return nodelink.AgentWorktreeLeft{}, err
	}
	defer release()
	session, err := s.find(ctx, sessionID)
	switch {
	case err != nil:
		return nodelink.AgentWorktreeLeft{}, err
	case session.WorktreeDirectory == "":
		return nodelink.AgentWorktreeLeft{}, errNoWorktree
	case session.WorktreeRemoved:
		return nodelink.AgentWorktreeLeft{Removed: true}, nil
	case !isResting(session.State):
		return nodelink.AgentWorktreeLeft{}, errWorktreeInUse
	}
	if err := s.keepsNoWriter(ctx, session); err != nil {
		return nodelink.AgentWorktreeLeft{}, err
	}
	left, err := s.askForRemoval(ctx, session, nodelink.AgentWorktreeRemoval{Look: true})
	if err != nil || !force && left.Files+left.Commits+left.IgnoredCount > 0 {
		return left, err
	}
	if err := s.stop(ctx, caller, sessionID); err != nil {
		return nodelink.AgentWorktreeLeft{}, err
	}
	left, err = s.askForRemoval(ctx, session, nodelink.AgentWorktreeRemoval{Force: force})
	if err != nil || !left.Removed {
		return left, err
	}
	if err := s.queries.NoteRemovedAgentWorktree(ctx, sessionID); err != nil {
		return nodelink.AgentWorktreeLeft{}, fmt.Errorf("note a removed worktree: %w", err)
	}
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
	return left, nil
}

func (s *Service) askForRemoval(ctx context.Context, session store.AgentSession, asked nodelink.AgentWorktreeRemoval) (nodelink.AgentWorktreeLeft, error) {
	asked.SessionID = session.ID.String()
	timeout := removingTimeout
	if asked.Look {
		timeout = listTimeout
	}
	var left nodelink.AgentWorktreeLeft
	err := s.call(ctx, timeout, session.NodeID, nodelink.MethodAgentRemoveWorktree, asked, &left)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return left, errNoWorktrees
	}
	return left, err
}

func (c *change) worksIn(made *nodelink.AgentWorktree) {
	if made == nil || c.session.WorktreeFrom == "" || len(made.Directory) > folderLimit || len(made.Branch) > branchLimit {
		return
	}
	c.session.WorktreeDirectory, c.session.WorktreeBranch = storable(made.Directory), storable(made.Branch)
}
