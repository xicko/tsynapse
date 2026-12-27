package agents

import (
	"context"
	"fmt"
	"html"
	"io"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/lockedpage"
	"github.com/xicko/tsynapse/server/internal/papers"
)

const plainStart = `<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width"><body style="font:16px/1.5 sans-serif;white-space:pre-wrap;overflow-wrap:anywhere">`

func (s *Service) ShowPagesIn(origins []string) {
	s.origins = append(s.origins, origins...)
}

func (s *Service) viewPage(ctx context.Context, input *PageViewInput) (*huma.StreamResponse, error) {
	page, err := s.pageWith(ctx, &input.PagePathInput)
	if err != nil {
		return nil, problem(err)
	}
	return lockedpage.Frame(input.Input, page.Title, "/agent-pages/"+page.ID.String(), s.origins, s.logger), nil
}

func (s *Service) getPageDocument(ctx context.Context, input *PageViewInput) (*huma.StreamResponse, error) {
	page, err := s.pageWith(ctx, &input.PagePathInput)
	if err != nil {
		return nil, problem(err)
	}
	if page.content.MediaType == papers.MarkdownType {
		return s.plainDocument(ctx, input.Input, page.ID)
	}
	return s.pageContent(ctx, input.Input, page.ID)
}

func (s *Service) plainDocument(ctx context.Context, input lockedpage.Input, id uuid.UUID) (*huma.StreamResponse, error) {
	return lockedpage.Document(input, func() (io.ReadCloser, error) {
		content, err := s.contents.Open(ctx, id)
		if err != nil {
			return nil, err
		}
		defer func() { _ = content.Close() }()
		written, err := io.ReadAll(content)
		if err != nil {
			return nil, fmt.Errorf("read a document: %w", err)
		}
		return io.NopCloser(strings.NewReader(plainStart + html.EscapeString(string(written)))), nil
	}, s.logger)
}

func (s *Service) pageContent(ctx context.Context, input lockedpage.Input, id uuid.UUID) (*huma.StreamResponse, error) {
	return lockedpage.Document(input, func() (io.ReadCloser, error) { return s.contents.Open(ctx, id) }, s.logger)
}

func (s *Service) viewAttachedPage(ctx context.Context, input *AttachedPageInput) (*huma.StreamResponse, error) {
	id, name, err := s.attachedPage(ctx, input.AttachmentID)
	if err != nil {
		return nil, problem(err)
	}
	return lockedpage.Frame(input.Input, name, "/agent-attachments/"+id.String()+"/page", s.origins, s.logger), nil
}

func (s *Service) getAttachedPageDocument(ctx context.Context, input *AttachedPageInput) (*huma.StreamResponse, error) {
	id, _, err := s.attachedPage(ctx, input.AttachmentID)
	if err != nil {
		return nil, problem(err)
	}
	return s.pageContent(ctx, input.Input, id)
}

func isPage(row store.AgentAttachment) bool {
	return !isPicture(row.MediaType) && lockedpage.HasItsName(row.Name) && row.SizeBytes > 0 && row.SizeBytes <= lockedpage.MostBytes
}

func (s *Service) attachedPage(ctx context.Context, attachmentID string) (uuid.UUID, string, error) {
	id, err := uuid.Parse(attachmentID)
	if err != nil {
		return uuid.Nil, "", errUnknownPage
	}
	row, err := s.findAttachment(ctx, id)
	if err != nil {
		return uuid.Nil, "", err
	}
	if !isPage(row) {
		return uuid.Nil, "", errUnknownPage
	}
	return id, row.Name, nil
}
