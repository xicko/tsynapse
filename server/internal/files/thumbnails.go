package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/jpeg"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	thumbnailType    = "image/jpeg"
	thumbnailLimit   = 64 << 10
	sentSide         = 512
	thumbnailCaching = "private, max-age=604800, immutable"
)

func hasThumbnail(row store.File) bool {
	if row.HasThumbnail != nil {
		return *row.HasThumbnail
	}
	_, found := pictureFormats[viewTypeOf(row)]
	return found
}

func (s *Service) getThumbnail(ctx context.Context, input *PathInput) (*ThumbnailOutput, error) {
	row, err := s.findByText(ctx, input.FileID)
	if err != nil {
		return nil, err
	}
	if !hasThumbnail(row) {
		return nil, errNoThumbnail
	}
	content, err := s.queries.GetThumbnail(ctx, row.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		content, err = s.makeThumbnail(ctx, row)
	}
	if err != nil {
		return nil, fmt.Errorf("read the thumbnail: %w", err)
	}
	if content == nil {
		return nil, errNoThumbnail
	}
	return &ThumbnailOutput{
		ContentType:  thumbnailType,
		CacheControl: thumbnailCaching,
		Options:      "nosniff",
		Body:         content,
	}, nil
}

func (s *Service) makeThumbnail(ctx context.Context, row store.File) ([]byte, error) {
	select {
	case s.drawing <- struct{}{}:
		defer func() { <-s.drawing }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	format, found := pictureFormats[viewTypeOf(row)]
	if !found {
		return nil, nil
	}
	made, err := s.queries.GetThumbnail(ctx, row.ID)
	if !errors.Is(err, pgx.ErrNoRows) {
		return made, err
	}
	content, err := s.openFile(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	defer content.Close()
	thumbnail, problem := shrink(content, row.SizeBytes, format)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
	defer cancel()
	if problem != nil {
		s.dependencies.Logger.Info("a picture gets no thumbnail", "file", row.ID, "reason", problem)
		return nil, s.queries.HaveNoThumbnail(ctx, row.ID)
	}
	return thumbnail, s.saveThumbnail(ctx, row.ID, thumbnail)
}

func (s *Service) saveThumbnail(ctx context.Context, id uuid.UUID, content []byte) error {
	saved, err := s.queries.SaveThumbnail(ctx, store.SaveThumbnailParams{FileID: id, Content: content, Now: s.dependencies.Now()})
	if err != nil {
		return fmt.Errorf("save the thumbnail: %w", err)
	}
	if saved == 0 {
		return errNoFile
	}
	return nil
}

func (s *Service) putThumbnail(ctx context.Context, input *ThumbnailInput) (*core.Empty, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, errUnknown
	}
	id, err := uuid.Parse(input.FileID)
	if err != nil {
		return nil, errNoFile
	}
	row, err := s.findUpload(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.DeviceID != caller.DeviceID {
		return nil, errNotSender
	}
	measured, err := jpeg.DecodeConfig(bytes.NewReader(input.RawBody))
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("the thumbnail is not a JPEG picture")
	}
	if max(measured.Width, measured.Height) > sentSide {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("a thumbnail has at most %d pixels on each side", sentSide))
	}
	if _, err := jpeg.Decode(bytes.NewReader(input.RawBody)); err != nil {
		return nil, huma.Error422UnprocessableEntity("the thumbnail is not a complete JPEG picture")
	}
	return nil, s.saveThumbnail(ctx, id, input.RawBody)
}
