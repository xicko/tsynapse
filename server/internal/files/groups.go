package files

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/picture"
)

const (
	deletedIsKnownFor = uploadLifetime
	folderLocation    = "body.group.folder"
)

type GroupPathInput struct {
	GroupID string `path:"groupId" format:"uuid"`
}

func (g *GroupMembership) check() error {
	switch {
	case g == nil:
		return nil
	case !storable(g.Name):
		return invalid("body.group.name", "must be plain text", nil)
	case !storable(g.Folder):
		return invalid(folderLocation, "must be plain text", nil)
	case g.Folder != "" && !filename.IsFolder(g.Folder):
		return invalid(folderLocation, "must be names split by single slashes, without . and ..", nil)
	}
	return nil
}

func (g *GroupMembership) forNode() (group *nodelink.FileGroup, folder string) {
	if g == nil {
		return nil, ""
	}
	return &nodelink.FileGroup{Key: g.Key, Name: g.Name, Count: g.Count}, g.Folder
}

func (s *Service) createInGroup(ctx context.Context, parameters store.CreateUploadParams, group *GroupMembership) (upload store.File, err error) {
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := store.New(transaction)
		if group != nil {
			joined, err := join(ctx, queries, parameters, *group)
			if err != nil {
				return err
			}
			parameters.GroupID, parameters.Folder = &joined, group.Folder
		}
		if parameters.CompletedAt != nil {
			if err := arriveInGroup(ctx, queries, parameters.GroupID, sentAs(parameters.ID, parameters.IdempotencyKey), parameters.Now); err != nil {
				return err
			}
		}
		if upload, err = queries.CreateUpload(ctx, parameters); err != nil {
			return fmt.Errorf("store the upload: %w", err)
		}
		return nil
	})
	return upload, err
}

func join(ctx context.Context, queries *store.Queries, upload store.CreateUploadParams, wanted GroupMembership) (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, fmt.Errorf("name the group: %w", err)
	}
	group, err := queries.JoinGroup(ctx, store.JoinGroupParams{
		ID:            id,
		DeviceID:      upload.DeviceID,
		RecipientID:   upload.RecipientID,
		Key:           wanted.Key,
		Name:          wanted.Name,
		ExpectedCount: wanted.Count,
		CreatedAt:     upload.Now,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("find the group: %w", err)
	}
	if group.DeletedAt != nil {
		return uuid.Nil, errGroupDeleted
	}
	if group.Name != wanted.Name || group.ExpectedCount != wanted.Count || !sameText(group.RecipientID, upload.RecipientID) {
		return uuid.Nil, errGroupReused
	}
	return group.ID, checkRoom(ctx, queries, group.ID, upload.Now)
}

func checkRoom(ctx context.Context, queries *store.Queries, groupID uuid.UUID, now time.Time) error {
	full, err := queries.IsGroupFull(ctx, store.IsGroupFullParams{ID: groupID, Now: now})
	if err != nil {
		return fmt.Errorf("count the files of the group: %w", err)
	}
	if full {
		return errGroupFull
	}
	return nil
}

func (s *Service) completeInGroup(ctx context.Context, completed store.CompleteUploadParams, upload store.File) error {
	return pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := store.New(transaction)
		if err := arriveInGroup(ctx, queries, upload.GroupID, sentAs(upload.ID, upload.IdempotencyKey), completed.Now); err != nil {
			return err
		}
		changed, err := queries.CompleteUpload(ctx, completed)
		if err != nil {
			return fmt.Errorf("complete the upload: %w", err)
		}
		if changed == 0 {
			return errNoUpload
		}
		return nil
	})
}

func sentAs(id uuid.UUID, idempotencyKey *string) uuid.UUID {
	if idempotencyKey == nil {
		return id
	}
	sum := sha256.Sum256([]byte(*idempotencyKey))
	return uuid.UUID(sum[:len(uuid.UUID{})])
}

func arriveInGroup(ctx context.Context, queries *store.Queries, groupID *uuid.UUID, fileID uuid.UUID, now time.Time) error {
	if groupID == nil {
		return nil
	}
	if err := queries.ArriveInGroup(ctx, store.ArriveInGroupParams{ID: *groupID, FileID: fileID, Now: now}); err != nil {
		return fmt.Errorf("count the file in its group: %w", err)
	}
	return checkRoom(ctx, queries, *groupID, now)
}

func (s *Service) summarize(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]FileGroup, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.queries.SummarizeGroups(ctx, store.SummarizeGroupsParams{
		Ids:        ids,
		Now:        s.dependencies.Now(),
		DrawnTypes: picture.Types,
	})
	if err != nil {
		return nil, fmt.Errorf("add up the groups of files: %w", err)
	}
	groups := make(map[uuid.UUID]FileGroup, len(rows))
	for _, row := range rows {
		groups[row.ID] = groupFrom(row)
	}
	return groups, nil
}

func groupFrom(row store.SummarizeGroupsRow) FileGroup {
	previews := make([]string, 0, len(row.Previews))
	for _, id := range row.Previews {
		previews = append(previews, id.String())
	}
	return FileGroup{
		ID:          row.ID.String(),
		Name:        row.Name,
		DeviceID:    row.DeviceID,
		RecipientID: row.RecipientID,
		Count:       row.Arrived + row.Missing,
		Arrived:     row.Arrived,
		Delivered:   row.Delivered,
		SizeBytes:   row.SizeBytes,
		CreatedAt:   row.CreatedAt,
		ArrivedAt:   row.LastArrivedAt,
		ExpiresAt:   row.ExpiresAt,
		Previews:    previews,
	}
}

func (s *Service) findGroup(ctx context.Context, text string) (uuid.UUID, FileGroup, error) {
	id, err := uuid.Parse(text)
	if err != nil {
		return uuid.Nil, FileGroup{}, errNoGroup
	}
	groups, err := s.summarize(ctx, []uuid.UUID{id})
	if err != nil {
		return uuid.Nil, FileGroup{}, err
	}
	group, found := groups[id]
	if !found {
		return uuid.Nil, FileGroup{}, errNoGroup
	}
	return id, group, nil
}

func (s *Service) getFileGroup(ctx context.Context, input *GroupPathInput) (*core.Output[FileGroup], error) {
	_, group, err := s.findGroup(ctx, input.GroupID)
	if err != nil {
		return nil, err
	}
	return &core.Output[FileGroup]{Body: group}, nil
}

func (s *Service) deleteFileGroup(ctx context.Context, input *GroupPathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.GroupID)
	if err != nil {
		return nil, errNoGroup
	}
	removed, err := s.removeTogether(ctx, nil, []uuid.UUID{id})
	if err == nil && removed == 0 {
		return nil, errNoGroup
	}
	return nil, err
}

func groupNames(ctx context.Context, queries *store.Queries, rows []store.File) (map[uuid.UUID]store.ListGroupNamesRow, error) {
	var ids []uuid.UUID
	for _, row := range rows {
		if row.GroupID != nil && !slices.Contains(ids, *row.GroupID) {
			ids = append(ids, *row.GroupID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	found, err := queries.ListGroupNames(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("name the groups of files: %w", err)
	}
	names := make(map[uuid.UUID]store.ListGroupNamesRow, len(found))
	for _, group := range found {
		names[group.ID] = group
	}
	return names, nil
}

func (s *Service) forgetGroups(ctx context.Context, now time.Time) error {
	if err := s.queries.ForgetEmptyGroups(ctx, now.Add(-deletedIsKnownFor)); err != nil {
		return fmt.Errorf("forget groups without files: %w", err)
	}
	return nil
}

func (s *Service) publishGroupDeleted(id uuid.UUID) {
	s.dependencies.Events.Publish(events.FileGroupDeleted, events.FileGroupData{GroupID: id.String()})
}
