package agents

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const mostNewFolders = 100

type NewAgentFolder struct {
	NodeID    string    `json:"nodeId"`
	Directory string    `json:"directory" doc:"Where the first session of the project starts"`
	MadeAt    time.Time `json:"madeAt" doc:"When the project was made there"`
}

type NewAgentFolderList struct {
	Items []NewAgentFolder `json:"items" nullable:"false" doc:"The last made first"`
}

func (s *Service) listNewFolders(ctx context.Context, _ *struct{}) (*core.Output[NewAgentFolderList], error) {
	rows, err := s.queries.ListNewAgentFolders(ctx, mostNewFolders)
	if err != nil {
		return nil, fmt.Errorf("list the folders of new projects: %w", err)
	}
	list := NewAgentFolderList{Items: make([]NewAgentFolder, 0, len(rows))}
	for _, row := range rows {
		list.Items = append(list.Items, NewAgentFolder{NodeID: row.NodeID, Directory: row.Directory, MadeAt: row.NewSince})
	}
	return &core.Output[NewAgentFolderList]{Body: list}, nil
}

func (a *arrangement) keepNewFolder(ctx context.Context, found site, projectID uuid.UUID) error {
	if err := a.keepFolder(ctx, found, &projectID); err != nil {
		return err
	}
	a.changed[projectID] = true
	return wrapped(a.queries.BeginAgentProjectFolder(ctx, store.BeginAgentProjectFolderParams{NodeID: found.nodeID, Directory: found.directory, NewSince: a.now}), "keep the folder of a new project")
}

func (a *arrangement) loseNewFolder(ctx context.Context, gone site) error {
	projects, err := a.queries.LoseNewAgentFolder(ctx, store.LoseNewAgentFolderParams{NodeID: gone.nodeID, Directory: gone.directory})
	if err != nil {
		return fmt.Errorf("forget the folder of a new project: %w", err)
	}
	for _, projectID := range projects {
		if projectID != nil {
			a.changed[*projectID] = true
		}
	}
	return nil
}
