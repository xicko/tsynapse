package agents

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostFolders     = 500
	mostUsedFolders = 100
	mostModels      = 60
	mostUsedModels  = 50
	folderLimit     = 1000
)

type AgentFoldersInput struct {
	NodeID string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
}

type AgentFolder struct {
	Path      string     `json:"path"`
	UsedAt    *time.Time `json:"usedAt,omitempty" doc:"When a session last started here"`
	ChangedAt *time.Time `json:"changedAt,omitempty" doc:"When the Git repository in it last changed"`
}

type AgentFolderList struct {
	Items    []AgentFolder `json:"items" nullable:"false" doc:"The last used or changed first"`
	Complete bool          `json:"complete" doc:"False when the computer has more folders than it could look at, or is too old to look"`
}

func (f AgentFolder) latest() time.Time {
	var latest time.Time
	for _, at := range []*time.Time{f.UsedAt, f.ChangedAt} {
		if at != nil && at.After(latest) {
			latest = *at
		}
	}
	return latest
}

func (s *Service) listFolders(ctx context.Context, input *AgentFoldersInput) (*core.Output[AgentFolderList], error) {
	var answer nodelink.AgentFolders
	err := s.call(ctx, listTimeout, input.NodeID, nodelink.MethodAgentFolders, struct{}{}, &answer)
	isOlder := nodelink.HasCode(err, nodelink.CodeUnknownMethod)
	if err != nil && !isOlder {
		return nil, core.NodeError(err)
	}
	used, err := s.queries.ListUsedAgentFolders(ctx, store.ListUsedAgentFoldersParams{NodeID: input.NodeID, RowLimit: mostUsedFolders})
	if err != nil {
		return nil, fmt.Errorf("list the folders of earlier sessions: %w", err)
	}
	list := AgentFolderList{Items: []AgentFolder{}, Complete: answer.Complete && !isOlder}
	places := map[string]int{}
	for _, folder := range answer.Folders[:min(len(answer.Folders), mostFolders)] {
		if folder.Path == "" || len(folder.Path) > folderLimit {
			continue
		}
		places[folder.Path] = len(list.Items)
		list.Items = append(list.Items, AgentFolder{Path: folder.Path, ChangedAt: &folder.ChangedAt})
	}
	for _, earlier := range used {
		if place, known := places[earlier.Directory]; known {
			list.Items[place].UsedAt = &earlier.UsedAt
		} else if isOlder || isWithin(answer.Roots, earlier.Directory) {
			list.Items = append(list.Items, AgentFolder{Path: earlier.Directory, UsedAt: &earlier.UsedAt})
		}
	}
	slices.SortStableFunc(list.Items, func(left, right AgentFolder) int {
		return cmp.Or(right.latest().Compare(left.latest()), cmp.Compare(left.Path, right.Path))
	})
	return &core.Output[AgentFolderList]{Body: list}, nil
}

func isWithin(roots []string, folder string) bool {
	return slices.ContainsFunc(roots, func(root string) bool {
		rest, isBelow := strings.CutPrefix(folder, root)
		return isBelow && (rest == "" || strings.ContainsAny(rest[:1], `/\`) || strings.HasSuffix(root, "/") || strings.HasSuffix(root, `\`))
	})
}

func (s *Service) usedModels(ctx context.Context) map[string][]AgentModel {
	used, err := s.queries.ListUsedAgentModels(ctx, mostUsedModels)
	if err != nil {
		s.logger.Error("list the models of earlier sessions", "error", err)
		return nil
	}
	models := map[string][]AgentModel{}
	for _, earlier := range used {
		models[earlier.Provider] = append(models[earlier.Provider], AgentModel{ID: earlier.Model, Name: earlier.Model})
	}
	return models
}

func modelsOf(offered []nodelink.AgentModel, used []AgentModel) []AgentModel {
	var models []AgentModel
	add := func(model AgentModel) {
		isKnown := slices.ContainsFunc(models, func(known AgentModel) bool { return known.ID == model.ID })
		if model.ID != "" && !isKnown && len(models) < mostModels {
			models = append(models, model)
		}
	}
	for _, model := range offered {
		add(AgentModel{ID: shorten.Line(model.ID, toolLimit), Name: shorten.Line(cmp.Or(model.Name, model.ID), toolLimit), Efforts: namesOf(model.Efforts), Cost: max(model.Cost, 0)})
	}
	for _, model := range used {
		add(model)
	}
	return models
}
