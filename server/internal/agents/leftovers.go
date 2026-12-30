package agents

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const leftoversTimeout = 50 * time.Second

var (
	errCannotLookForLeftovers = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "look for worktrees"))
	errCannotClearBuilds      = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "delete build folders"))
)

type AgentLeftoversInput struct {
	NodeID string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
}

type AgentLeftover struct {
	Folder       string    `json:"folder"`
	Repository   string    `json:"repository" doc:"The folder of the repository that the worktree belongs to"`
	Branch       string    `json:"branch,omitempty" doc:"Missing when it is on no branch"`
	SessionID    string    `json:"sessionId,omitempty" format:"uuid" doc:"The newest session that works in it and is not archived"`
	ChangedAt    time.Time `json:"changedAt" doc:"When something in it changed last"`
	SizeBytes    *int64    `json:"sizeBytes,omitempty" minimum:"0" doc:"How much room comes free without it. Missing until the computer measured it"`
	Files        int64     `json:"files" doc:"Files with changes that are not committed"`
	Commits      *int64    `json:"commits,omitempty" minimum:"0" doc:"Commits that the main branch of its remote does not have. Missing when the repository has no such branch"`
	Ignored      []string  `json:"ignored" nullable:"false" doc:"The first files that Git ignores and that no tool makes again, such as .env or a local database"`
	IgnoredCount int64     `json:"ignoredCount" doc:"How many of them there are"`
	Locked       bool      `json:"locked,omitempty" doc:"Somebody told Git to keep it"`
	Unread       bool      `json:"unread,omitempty" doc:"It could not be read, so what it holds is not known"`

	Builds []WorktreeBuild `json:"builds,omitempty" nullable:"false" doc:"Folders in it that Git ignores and that a tool makes again, the largest first. They can be deleted"`
}

type WorktreeBuild struct {
	Folder    string `json:"folder" doc:"Below the folder of the worktree, such as apps/web/node_modules"`
	SizeBytes int64  `json:"sizeBytes" minimum:"0" doc:"How much room comes free without it"`
}

type AgentLeftoverList struct {
	Items    []AgentLeftover `json:"items" nullable:"false" doc:"The longest unchanged first"`
	Complete bool            `json:"complete" doc:"False when the computer has more folders or worktrees than it could look at"`
	Weighing bool            `json:"weighing" doc:"True while the computer still measures how large they are. Ask again for the rest"`

	Removed []RemovedWorktree `json:"removed,omitempty" nullable:"false" doc:"What was removed in the last 30 days because it was done, the newest first. It can be brought back"`
	Caches  []BuildCache      `json:"caches,omitempty" nullable:"false" doc:"What tools keep of builds, for the whole computer and not only for agents. tsynapse never deletes them"`
}

type BuildCache struct {
	Kind      string `json:"kind" enum:"go-builds,go-modules,gradle,cargo"`
	Folder    string `json:"folder"`
	SizeBytes *int64 `json:"sizeBytes,omitempty" minimum:"0" doc:"Missing until the computer measured it"`
}

func (s *Service) registerLeftovers(api huma.API) {
	huma.Register(api, core.Operation("list-agent-leftovers", http.MethodGet, "/agent-leftovers", tag, "List the Git worktrees on a node with their size and what is only there", http.StatusOK), s.listLeftovers)
}

func (s *Service) listLeftovers(ctx context.Context, input *AgentLeftoversInput) (*PrivateOutput[AgentLeftoverList], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	var found nodelink.AgentLeftovers
	err := s.call(ctx, leftoversTimeout, input.NodeID, nodelink.MethodAgentLeftovers, struct{}{}, &found)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errCannotLookForLeftovers
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	workplaces, err := s.queries.ListAgentWorkplaces(ctx, input.NodeID)
	if err != nil {
		return nil, fmt.Errorf("list where the sessions of a node work: %w", err)
	}
	shown := found.Worktrees[:min(len(found.Worktrees), nodelink.MostAgentLeftovers)]
	list := AgentLeftoverList{Items: []AgentLeftover{}, Complete: found.Complete && len(shown) == len(found.Worktrees), Weighing: found.Weighing, Removed: toRemovedWorktrees(found.Removed), Caches: toBuildCaches(found.Caches)}
	for _, worktree := range shown {
		if worktree.Folder == "" || len(worktree.Folder) > folderLimit || len(worktree.Repository) > folderLimit || len(worktree.Branch) > branchLimit {
			list.Complete = false
			continue
		}
		left := toLeftover(worktree)
		left.SessionID = sessionIn(worktree.Folder, workplaces)
		list.Items = append(list.Items, left)
	}
	return &PrivateOutput[AgentLeftoverList]{CacheControl: privateAnswer, Body: list}, nil
}

func toBuildCaches(found []nodelink.BuildCache) []BuildCache {
	var caches []BuildCache
	for _, kind := range nodelink.CacheKinds {
		at := slices.IndexFunc(found, func(cache nodelink.BuildCache) bool { return cache.Kind == kind })
		if at >= 0 && found[at].Folder != "" && len(found[at].Folder) <= folderLimit {
			caches = append(caches, BuildCache{Kind: string(kind), Folder: found[at].Folder, SizeBytes: counted(found[at].SizeBytes)})
		}
	}
	return caches
}

func sessionIn(folder string, workplaces []store.ListAgentWorkplacesRow) string {
	for _, place := range workplaces {
		if isWithin([]string{folder}, place.Folder) {
			return place.ID.String()
		}
	}
	return ""
}

func toLeftover(worktree nodelink.AgentLeftover) AgentLeftover {
	return AgentLeftover{
		Folder: worktree.Folder, Repository: worktree.Repository, Branch: worktree.Branch, ChangedAt: worktree.ChangedAt,
		SizeBytes: counted(worktree.SizeBytes), Files: max(worktree.Files, 0), Commits: counted(worktree.Commits),
		Ignored: namesOfIgnored(worktree.Ignored), IgnoredCount: max(worktree.IgnoredCount, 0),
		Locked: worktree.Locked, Unread: worktree.Unread, Builds: toWorktreeBuilds(worktree.Builds),
	}
}

func toWorktreeBuilds(told []nodelink.AgentBuild) []WorktreeBuild {
	var builds []WorktreeBuild
	for _, build := range told[:min(len(told), nodelink.MostAgentBuilds)] {
		if build.Folder != "" && len(build.Folder) <= folderLimit {
			builds = append(builds, WorktreeBuild{Folder: build.Folder, SizeBytes: max(build.SizeBytes, 0)})
		}
	}
	return builds
}
