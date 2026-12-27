package agents

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	unfinishedTimeout = 20 * time.Second
	mostUnfinished    = 500
	mostUnread        = 50
)

var errCannotFindUnfinished = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "look for code that was never pushed"))

type UnfinishedCodeInput struct {
	NodeID string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
}

type UnfinishedCode struct {
	Repository string    `json:"repository" doc:"The main folder of the repository"`
	Folder     string    `json:"folder,omitempty" doc:"The folder with this work. Missing for a branch that is in no folder for agents"`
	Branch     string    `json:"branch,omitempty" doc:"Missing when the folder is on no branch"`
	HasRemote  bool      `json:"hasRemote" doc:"False when the whole repository is only on this computer"`
	WasPushed  bool      `json:"wasPushed" doc:"The branch was pushed before, and its copy on the remote is gone. Often its work was merged in another form"`
	Files      *int64    `json:"files,omitempty" doc:"How many files have changes that are not committed. Missing when they were not counted, and for a branch without a folder"`
	Commits    *int64    `json:"commits,omitempty" doc:"How many commits no remote has, as far as the computer knows. Missing when they were not counted, and without a remote"`
	ChangedAt  time.Time `json:"changedAt" doc:"When this work last changed"`
	SessionID  string    `json:"sessionId,omitempty" format:"uuid" doc:"The last agent session in this folder"`
	PushedAs   string    `json:"pushedAs,omitempty" doc:"The branch of its own that this computer pushed exactly this work to"`
	LeftOut    int64     `json:"leftOut,omitempty" doc:"How many files stayed on the computer in that push"`
}

type UnfinishedCodeList struct {
	Obstacle     string           `json:"obstacle,omitempty" enum:"no_git,unreadable" doc:"Why the computer could not look. The rest is empty then"`
	Items        []UnfinishedCode `json:"items" nullable:"false" doc:"The last changed first"`
	MoreBranches int64            `json:"moreBranches" doc:"How many older branches with such commits are not in the list"`
	Unread       []string         `json:"unread" nullable:"false" doc:"Repositories that could not be read"`
	Complete     bool             `json:"complete" doc:"False when the computer could not look at everything"`
}

func (s *Service) registerUnfinished(api huma.API) {
	huma.Register(api, core.Operation("list-unfinished-code", http.MethodGet, "/unfinished-code", tag, "List the folders and branches of a node with work that was never committed or pushed", http.StatusOK), s.listUnfinished)
}

func (s *Service) listUnfinished(ctx context.Context, input *UnfinishedCodeInput) (*PrivateOutput[UnfinishedCodeList], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	var found nodelink.AgentUnfinished
	err := s.call(ctx, unfinishedTimeout, input.NodeID, nodelink.MethodAgentUnfinished, struct{}{}, &found)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errCannotFindUnfinished
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	list := toUnfinished(found)
	if err := s.nameSessions(ctx, input.NodeID, list.Items); err != nil {
		return nil, err
	}
	return &PrivateOutput[UnfinishedCodeList]{CacheControl: privateAnswer, Body: list}, nil
}

func toUnfinished(found nodelink.AgentUnfinished) UnfinishedCodeList {
	list := UnfinishedCodeList{Items: []UnfinishedCode{}, Unread: []string{}, MoreBranches: max(found.MoreBranches, 0), Complete: found.Complete}
	if found.Obstacle != "" {
		list.Obstacle, list.Complete = known(found.Obstacle, []string{nodelink.ObstacleNoGit}, nodelink.ObstacleUnreadable), false
		return list
	}
	for _, work := range found.Work[:min(len(found.Work), mostUnfinished)] {
		if work.Repository == "" || max(len(work.Repository), len(work.Folder)) > folderLimit {
			list.Complete = false
			continue
		}
		list.Items = append(list.Items, UnfinishedCode{
			Repository: work.Repository, Folder: work.Folder, Branch: shorten.To(work.Branch, branchLimit),
			HasRemote: work.HasRemote, WasPushed: work.WasPushed, Files: counted(work.Files), Commits: counted(work.Commits), ChangedAt: work.ChangedAt,
			PushedAs: shorten.To(storable(work.PushedAs), branchLimit), LeftOut: max(work.LeftOut, 0),
		})
	}
	for _, path := range found.Unread[:min(len(found.Unread), mostUnread)] {
		if path != "" && len(path) <= folderLimit {
			list.Unread = append(list.Unread, path)
		}
	}
	return list
}

func counted(told *int64) *int64 {
	if told == nil {
		return nil
	}
	number := max(*told, 0)
	return &number
}

func (s *Service) nameSessions(ctx context.Context, nodeID string, items []UnfinishedCode) error {
	places := map[string]int{}
	var folders []string
	for index, item := range items {
		if item.Folder != "" {
			places[item.Folder] = index
			folders = append(folders, item.Folder)
		}
	}
	if len(folders) == 0 {
		return nil
	}
	sessions, err := s.queries.ListLastAgentSessionsInFolders(ctx, store.ListLastAgentSessionsInFoldersParams{NodeID: nodeID, Folders: folders})
	if err != nil {
		return fmt.Errorf("find the sessions in folders with unfinished work: %w", err)
	}
	for _, session := range sessions {
		if index, isKnown := places[session.Folder]; isKnown {
			items[index].SessionID = session.ID.String()
		}
	}
	return nil
}
