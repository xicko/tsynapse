package files

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/fileanswer"
	"github.com/xicko/tsynapse/server/internal/files/store"
)

func (s *Service) getFileView(ctx context.Context, input *ViewInput) (*huma.StreamResponse, error) {
	row, err := s.findByText(ctx, input.FileID)
	if err != nil {
		return nil, err
	}
	if input.IfNoneMatch == etagOf(row) {
		return fileanswer.Unchanged(etagOf(row)), nil
	}
	return s.stream(ctx, row, &input.ContentInput, toLookAt)
}

func toLookAt(row store.File, content *os.File) (http.Header, error) {
	mediaType, err := fileanswer.ViewType(row.Name, content)
	if err != nil {
		return nil, err
	}
	if mediaType == fileanswer.NoView {
		return nil, errNoView
	}
	return fileanswer.ToShow(row.Name, mediaType), nil
}

func viewTypeOf(row store.File) string {
	if row.ViewType == nil {
		return fileanswer.NoView
	}
	return *row.ViewType
}

func (s *Service) viewTypeOfStored(root *os.Root, id uuid.UUID, name string) (string, error) {
	content, err := openContent(root, id)
	if err != nil {
		return fileanswer.NoView, err
	}
	defer content.Close()
	return fileanswer.ViewType(name, content)
}

func (s *Service) viewTypeOfArrived(root *os.Root, file store.File) *string {
	viewType, err := s.viewTypeOfStored(root, file.ID, file.Name)
	if err != nil {
		s.dependencies.Logger.Error("find how to look at a file", "file", file.ID, "error", err)
		return nil
	}
	return &viewType
}

func (s *Service) findViewTypes(ctx context.Context, root *os.Root) error {
	for {
		rows, err := s.queries.ListFilesWithoutViewType(ctx, sweepBatch)
		if err != nil {
			return fmt.Errorf("list files without a type to look at them: %w", err)
		}
		if len(rows) == 0 {
			return nil
		}
		for _, row := range rows {
			viewType, err := s.viewTypeOfStored(root, row.ID, row.Name)
			if err != nil && !errors.Is(err, errContentLost) {
				return err
			}
			if err := s.queries.SetViewType(ctx, store.SetViewTypeParams{ID: row.ID, ViewType: viewType}); err != nil {
				return fmt.Errorf("save the type to look at a file: %w", err)
			}
		}
	}
}
