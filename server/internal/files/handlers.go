package files

import (
	"context"
	"encoding/hex"
	"fmt"
	"mime"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	defaultMediaType = "application/octet-stream"
	askAgain         = "private, no-cache"
)

func (s *Service) listFiles(ctx context.Context, input *ListInput) (*core.Output[core.Page[File]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	if !storable(input.Search) {
		return nil, invalid("query.search", "must be plain text", nil)
	}
	var groupID *uuid.UUID
	if input.GroupID != "" {
		id, err := uuid.Parse(input.GroupID)
		if err != nil {
			return nil, invalid("query.groupId", "must be the id of a group", input.GroupID)
		}
		groupID = &id
	}
	rows, err := s.queries.ListFiles(ctx, store.ListFilesParams{
		GroupID:  groupID,
		Now:      s.dependencies.Now(),
		Before:   before,
		Search:   input.Search,
		RowLimit: int64(input.Limit) + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("list files: %w", err)
	}
	page := core.NewPage(rows, input.Limit, fileFrom, func(row store.File) uuid.UUID { return row.ID })
	return &core.Output[core.Page[File]]{Body: page}, nil
}

func (s *Service) getFile(ctx context.Context, input *PathInput) (*core.Output[File], error) {
	row, err := s.findByText(ctx, input.FileID)
	if err != nil {
		return nil, err
	}
	return &core.Output[File]{Body: fileFrom(row)}, nil
}

func (s *Service) deleteFile(ctx context.Context, input *PathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.FileID)
	if err != nil {
		return nil, errNoFile
	}
	return nil, s.remove(ctx, id)
}

func (s *Service) getFileSpace(ctx context.Context, _ *core.Empty) (*core.Output[FileSpace], error) {
	usage, err := s.usage(ctx)
	if err != nil {
		return nil, err
	}
	return &core.Output[FileSpace]{Body: usage}, nil
}

func (s *Service) createUpload(ctx context.Context, input *CreateUploadInput) (*core.Created[Upload], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, errUnknown
	}
	described, err := s.describe(input)
	if err != nil {
		return nil, err
	}
	if recipientID := input.Body.RecipientID; recipientID != "" {
		if _, err := s.findRecipient(ctx, caller, recipientID); err != nil {
			return nil, err
		}
		described.recipientID = &recipientID
	}
	row, err := s.begin(ctx, caller, described)
	if err != nil {
		return nil, err
	}
	return &core.Created[Upload]{Location: httpx.BasePath + "/uploads/" + row.ID.String(), Body: uploadFrom(row)}, nil
}

func (s *Service) describe(input *CreateUploadInput) (description, error) {
	body := input.Body
	if !storable(body.Name) {
		return description{}, invalid("body.name", "must be plain text", nil)
	}
	mediaType, err := knownMediaType(body.MediaType)
	if err != nil {
		return description{}, err
	}
	if body.ExpiresAt != nil && !body.ExpiresAt.After(s.dependencies.Now()) {
		return description{}, invalid("body.expiresAt", "must be in the future", body.ExpiresAt)
	}
	if err := body.Group.check(); err != nil {
		return description{}, err
	}
	described := description{name: body.Name, mediaType: mediaType, size: body.SizeBytes, expiresAt: body.ExpiresAt, group: body.Group}
	if body.KeepSeconds > 0 {
		if body.ExpiresAt != nil {
			return description{}, invalid("body.keepSeconds", "cannot be combined with expiresAt", body.KeepSeconds)
		}
		described.keepSeconds = &body.KeepSeconds
	}
	if input.IdempotencyKey != "" {
		described.idempotencyKey = &input.IdempotencyKey
	}
	if body.SHA256 != "" {
		sum, err := hex.DecodeString(body.SHA256)
		if err != nil {
			return description{}, invalid("body.sha256", "must be lowercase hex", body.SHA256)
		}
		described.sha256 = sum
	}
	return described, nil
}

func knownMediaType(told string) (string, error) {
	if told == "" {
		return defaultMediaType, nil
	}
	if _, _, err := mime.ParseMediaType(told); err != nil || !storable(told) {
		return "", invalid("body.mediaType", "must be a media type", told)
	}
	return told, nil
}

func (s *Service) getUpload(ctx context.Context, input *UploadPathInput) (*core.Output[Upload], error) {
	id, err := uuid.Parse(input.UploadID)
	if err != nil {
		return nil, errNoUpload
	}
	s.leases.settle(ctx, id)
	row, err := s.findUpload(ctx, id)
	if err != nil {
		return nil, err
	}
	return &core.Output[Upload]{Body: uploadFrom(row)}, nil
}

func (s *Service) appendUpload(ctx context.Context, input *AppendInput) (*AppendOutput, error) {
	id, err := uuid.Parse(input.UploadID)
	if err != nil {
		return nil, errNoUpload
	}
	sender, found := identity.FromContext(ctx)
	if !found {
		return nil, errUnknown
	}
	reached, err := s.receive(ctx, sender, id, input.Offset, input.chunk)
	if err != nil {
		s.dismiss(input.chunk)
		return nil, err
	}
	state := "incomplete"
	if reached.complete {
		state = "complete"
	}
	return &AppendOutput{Offset: reached.received, State: state}, nil
}

func (s *Service) cancelUpload(ctx context.Context, input *UploadPathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.UploadID)
	if err != nil {
		return nil, errNoUpload
	}
	return nil, s.cancel(ctx, id)
}

func fileFrom(row store.File) File {
	file := File{
		ID:        row.ID.String(),
		DeviceID:  row.DeviceID,
		Name:      row.Name,
		MediaType: row.MediaType,
		SizeBytes: row.SizeBytes,
		SHA256:    hex.EncodeToString(row.Sha256),
		ExpiresAt: row.ExpiresAt,
		CreatedAt: row.CreatedAt,

		RecipientID:     row.RecipientID,
		DeliveredAt:     row.DeliveredAt,
		DeliveryProblem: row.DeliveryProblem,

		Folder:      row.Folder,
		ProjectName: row.ProjectName,

		IsPage:       isPage(row),
		ViewType:     viewTypeOf(row),
		HasThumbnail: hasThumbnail(row),
	}
	if row.GroupID != nil {
		groupID := row.GroupID.String()
		file.GroupID = &groupID
	}
	return file
}

func uploadFrom(row store.File) Upload {
	return Upload{
		ID:            row.ID.String(),
		SizeBytes:     row.SizeBytes,
		ReceivedBytes: row.ReceivedBytes,
		MaxChunkBytes: maxChunk,
		ExpiresAt:     uploadExpiry(row),
	}
}

func storable(text string) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}
