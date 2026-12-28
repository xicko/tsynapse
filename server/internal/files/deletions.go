package files

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/files/store"
)

type FileDeletionInput struct {
	Body struct {
		FileIDs  []string `json:"fileIds,omitempty" maxItems:"500" nullable:"false" format:"uuid" doc:"One that does not exist any more is passed over"`
		GroupIDs []string `json:"groupIds,omitempty" maxItems:"500" nullable:"false" format:"uuid" doc:"Groups to delete with all their files"`
	}
}

func (s *Service) deleteTogether(ctx context.Context, input *FileDeletionInput) (*core.Empty, error) {
	files, err := core.ParseIDs("body.fileIds", input.Body.FileIDs)
	if err != nil {
		return nil, err
	}
	groups, err := core.ParseIDs("body.groupIds", input.Body.GroupIDs)
	if err != nil {
		return nil, err
	}
	_, err = s.removeTogether(ctx, files, groups)
	return nil, err
}

func (s *Service) removeTogether(ctx context.Context, fileIDs, groupIDs []uuid.UUID) (int, error) {
	var files []store.File
	var groups []uuid.UUID
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := store.New(transaction)
		var err error
		if groups, err = queries.CloseGroups(ctx, store.CloseGroupsParams{Ids: groupIDs, Now: s.dependencies.Now()}); err != nil {
			return err
		}
		inGroups, err := queries.DeleteFilesOfGroups(ctx, groups)
		if err != nil {
			return err
		}
		loose, err := queries.DeleteFiles(ctx, fileIDs)
		files = slices.Concat(inGroups, loose)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("delete files together: %w", err)
	}
	for _, file := range files {
		if file.CompletedAt == nil {
			s.leases.interrupt(file.ID, errNoUpload)
		}
		s.removeStored(file)
		s.fetches.end(file.ID)
		if file.CompletedAt != nil {
			s.publishDeleted(file.ID)
		}
	}
	for _, id := range groups {
		s.publishGroupDeleted(id)
	}
	s.takeMessagesBack(ctx, files)
	return len(files), nil
}

func (s *Service) takeMessagesBack(ctx context.Context, deleted []store.File) {
	var items []string
	var groups []uuid.UUID
	for _, file := range deleted {
		switch {
		case file.GroupID == nil && file.CompletedAt != nil:
			items = append(items, fileItem(file.ID))
		case file.GroupID != nil && !slices.Contains(groups, *file.GroupID):
			groups = append(groups, *file.GroupID)
		}
	}
	if len(groups) > 0 {
		empty, err := s.queries.ListEmptyGroups(ctx, groups)
		if err != nil {
			s.dependencies.Logger.Warn("the messages about deleted files stay on the screens", "groups", len(groups), "error", err)
		}
		for _, id := range empty {
			items = append(items, groupItem(id))
		}
	}
	if len(items) > 0 {
		s.dependencies.Push.WithdrawItems(items...)
	}
}
