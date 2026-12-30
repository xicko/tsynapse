package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	clearWorktreeAction     = "agent.worktree.clear"
	bringBackWorktreeAction = "agent.worktree.bring_back"
	clearBuildsAction       = "agent.builds.clear"

	clearingInterval  = time.Hour
	clearingEvery     = 24 * time.Hour
	clearingPatience  = 5 * time.Minute
	bringBackPatience = 50 * time.Second
	buildsPatience    = 4*time.Minute + 30*time.Second
	mostCleared       = 200
	mostConversations = 5000
)

var errBuildsPrivate = huma.Error403Forbidden("the files on a computer belong to a person, and this device has no owner")

type ClearBuildsInput struct {
	Body struct {
		NodeID string   `json:"nodeId" minLength:"1" maxLength:"64"`
		Folder string   `json:"folder" minLength:"1" maxLength:"1000" doc:"The folder of the worktree"`
		Builds []string `json:"builds" minItems:"1" maxItems:"50" nullable:"false" doc:"Which of its builds. All of them are deleted, or none when one is in use or not as it was"`
	}
}

type ClearedBuilds struct {
	SizeBytes int64 `json:"sizeBytes" doc:"How much room came free"`
}

type RemovedWorktree struct {
	Folder     string    `json:"folder"`
	Repository string    `json:"repository" doc:"The folder of the repository that it belonged to"`
	Branch     string    `json:"branch,omitempty" doc:"Missing when it was on no branch"`
	RemovedAt  time.Time `json:"removedAt"`
	SizeBytes  int64     `json:"sizeBytes" doc:"How much room came free"`
}

type BringBackInput struct {
	Body struct {
		NodeID string `json:"nodeId" minLength:"1" maxLength:"64"`
		Folder string `json:"folder" minLength:"1" maxLength:"1000"`
	}
}

func (s *Service) registerClearing(api huma.API) {
	huma.Register(api, core.Operation("bring-back-agent-worktree", http.MethodPost, "/agent-leftovers/bring-back", tag, "Make a worktree again that was removed because it was done", http.StatusNoContent), s.bringBack)
	huma.Register(api, core.Operation("clear-agent-builds", http.MethodPost, "/agent-leftovers/clear-builds", tag, "Delete build folders in a worktree, which a tool makes again", http.StatusOK), s.clearBuilds)
}

func (s *Service) keepCleared(ctx context.Context) {
	ticker := time.NewTicker(clearingInterval)
	defer ticker.Stop()
	askedAt := map[string]time.Time{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.clearAll(ctx, askedAt)
		}
	}
}

func (s *Service) clearAll(ctx context.Context, askedAt map[string]time.Time) {
	for _, nodeID := range s.nodes.WithCapability(nodelink.CapabilityAgent) {
		if asked, wasAsked := askedAt[nodeID]; wasAsked && s.now().Sub(asked) < clearingEvery {
			continue
		}
		settings, err := s.settings.Current(ctx)
		if err == nil && !settings.RemoveDoneWorktrees {
			return
		}
		isAnswered := false
		if err == nil {
			isAnswered, err = s.clearOn(ctx, nodeID)
		}
		if isAnswered {
			askedAt[nodeID] = s.now()
		}
		if err != nil && ctx.Err() == nil && !isAway(err) {
			s.logger.Error("remove the finished worktrees of a computer", "node", nodeID, "error", err)
		}
	}
}

func (s *Service) clearOn(ctx context.Context, nodeID string) (isAnswered bool, err error) {
	var done nodelink.AgentDoneLeftovers
	err = s.call(ctx, clearingPatience, nodeID, nodelink.MethodAgentDone, struct{}{}, &done)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return true, nil
	}
	if err != nil || done.Busy {
		return false, err
	}
	free, err := s.withoutHeld(ctx, nodeID, done.Worktrees[:min(len(done.Worktrees), mostCleared)])
	if err != nil {
		return false, err
	}
	var failures []error
	for _, worktree := range free {
		err := s.clear(ctx, nodeID, worktree)
		if isAway(err) || ctx.Err() != nil {
			return false, err
		}
		failures = append(failures, err)
	}
	return true, errors.Join(failures...)
}

func (s *Service) withoutHeld(ctx context.Context, nodeID string, done []nodelink.AgentDoneLeftover) ([]nodelink.AgentDoneLeftover, error) {
	var asked []string
	for _, worktree := range done {
		asked = append(asked, worktree.Conversations[:min(len(worktree.Conversations), mostConversations)]...)
	}
	workplaces, err := s.queries.ListAgentWorkplaces(ctx, nodeID)
	if err != nil {
		return nil, fmt.Errorf("list where the sessions of a node work: %w", err)
	}
	kept, err := s.queries.ListAgentConversationsInUse(ctx, store.ListAgentConversationsInUseParams{NodeID: nodeID, Conversations: asked})
	if err != nil {
		return nil, fmt.Errorf("list the conversations that may go on: %w", err)
	}
	return slices.DeleteFunc(done, func(worktree nodelink.AgentDoneLeftover) bool {
		return worktree.Folder == "" || len(worktree.Folder) > folderLimit || len(worktree.Conversations) > mostConversations ||
			sessionIn(worktree.Folder, workplaces) != "" ||
			slices.ContainsFunc(worktree.Conversations, func(id string) bool { return slices.Contains(kept, id) })
	}), nil
}

func (s *Service) clear(ctx context.Context, nodeID string, worktree nodelink.AgentDoneLeftover) error {
	var cleared nodelink.AgentLeftoverCleared
	err := s.call(ctx, clearingPatience, nodeID, nodelink.MethodAgentClear, nodelink.AgentLeftoverToClear{Folder: worktree.Folder, Commit: worktree.Commit}, &cleared)
	if err != nil {
		return fmt.Errorf("remove a finished worktree: %w", err)
	}
	if !cleared.Removed {
		return nil
	}
	s.record(ctx, clearWorktreeAction, nodeID, core.Succeeded)
	return s.noteWorktrees(ctx, nodeID, worktree.Folder, true)
}

func (s *Service) noteWorktrees(ctx context.Context, nodeID, folder string, isRemoved bool) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	changed, err := s.queries.NoteAgentWorktreesIn(ctx, store.NoteAgentWorktreesInParams{NodeID: nodeID, Folder: folder, Removed: isRemoved})
	if err != nil {
		return fmt.Errorf("note whether the worktrees of sessions are there: %w", err)
	}
	for _, id := range changed {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: id.String()})
	}
	return nil
}

func (s *Service) bringBack(ctx context.Context, input *BringBackInput) (*struct{}, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	nodeID, folder := input.Body.NodeID, input.Body.Folder
	err := s.call(context.WithoutCancel(ctx), bringBackPatience, nodeID, nodelink.MethodAgentBringBack, nodelink.AgentLeftoverWanted{Folder: folder}, nil)
	var refused *nodelink.Error
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return nil, errCannotLookForLeftovers
	case nodelink.HasCode(err, nodelink.CodeInvalid) && errors.As(err, &refused):
		return nil, huma.Error409Conflict(refused.Message)
	case err != nil:
		return nil, core.NodeError(err)
	}
	s.record(ctx, bringBackWorktreeAction, nodeID, core.Succeeded)
	return nil, s.noteWorktrees(ctx, nodeID, folder, false)
}

func (s *Service) clearBuilds(ctx context.Context, input *ClearBuildsInput) (*PrivateOutput[ClearedBuilds], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	if caller.Login == "" {
		return nil, errBuildsPrivate
	}
	nodeID := input.Body.NodeID
	var cleared nodelink.AgentBuildsCleared
	err = s.call(context.WithoutCancel(ctx), buildsPatience, nodeID, nodelink.MethodAgentClearBuilds, nodelink.AgentBuildsToClear{Folder: input.Body.Folder, Builds: input.Body.Builds}, &cleared)
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	s.record(ctx, clearBuildsAction, nodeID, outcome)
	if err != nil {
		return nil, notCleared(err)
	}
	return &PrivateOutput[ClearedBuilds]{CacheControl: privateAnswer, Body: ClearedBuilds{SizeBytes: max(cleared.SizeBytes, 0)}}, nil
}

func notCleared(err error) error {
	var refused *nodelink.Error
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return errCannotClearBuilds
	case nodelink.HasCode(err, nodelink.CodeInvalid) && errors.As(err, &refused):
		return huma.Error409Conflict(refused.Message)
	}
	return core.NodeError(err)
}

func toRemovedWorktrees(told []nodelink.AgentRemovedLeftover) []RemovedWorktree {
	var removed []RemovedWorktree
	for _, one := range told[:min(len(told), nodelink.MostAgentLeftovers)] {
		if one.Folder != "" && max(len(one.Folder), len(one.Repository)) <= folderLimit && len(one.Branch) <= branchLimit {
			removed = append(removed, RemovedWorktree{Folder: one.Folder, Repository: one.Repository, Branch: one.Branch, RemovedAt: one.RemovedAt, SizeBytes: max(one.SizeBytes, 0)})
		}
	}
	return removed
}
