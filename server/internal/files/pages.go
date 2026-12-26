package files

import (
	"context"
	"io"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/lockedpage"
)

func (s *Service) ShowPagesIn(origins []string) {
	s.framers = append(s.framers, origins...)
}

func isPage(row store.File) bool {
	return lockedpage.HasItsName(row.Name) && strings.HasPrefix(viewTypeOf(row), "text/") && row.SizeBytes > 0 && row.SizeBytes <= lockedpage.MostBytes
}

func (s *Service) findPage(ctx context.Context, fileID string) (store.File, error) {
	row, err := s.findByText(ctx, fileID)
	if err != nil {
		return store.File{}, err
	}
	if !isPage(row) {
		return store.File{}, errNoView
	}
	return row, nil
}

func (s *Service) viewPage(ctx context.Context, input *PageInput) (*huma.StreamResponse, error) {
	row, err := s.findPage(ctx, input.FileID)
	if err != nil {
		return nil, err
	}
	return lockedpage.Frame(input.Input, row.Name, "/files/"+row.ID.String()+"/page", s.framers, s.dependencies.Logger), nil
}

func (s *Service) getPageDocument(ctx context.Context, input *PageInput) (*huma.StreamResponse, error) {
	row, err := s.findPage(ctx, input.FileID)
	if err != nil {
		return nil, err
	}
	return lockedpage.Document(input.Input, func() (io.ReadCloser, error) { return s.openFile(ctx, row.ID) }, s.dependencies.Logger)
}
