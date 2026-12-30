package files

import (
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/deadline"
	"github.com/xicko/tsynapse/server/internal/fileanswer"
	"github.com/xicko/tsynapse/server/internal/files/store"
)

type presenter func(row store.File, content *os.File) (http.Header, error)

func (s *Service) getFileContent(ctx context.Context, input *ContentInput) (*huma.StreamResponse, error) {
	row, err := s.findByText(ctx, input.FileID)
	if err != nil {
		return nil, err
	}
	if err := s.keepWhileFetched(ctx, row); err != nil {
		return nil, err
	}
	return s.stream(ctx, row, input, asAttachment)
}

func asAttachment(row store.File, _ *os.File) (http.Header, error) {
	return fileanswer.ToSave(row.Name), nil
}

func etagOf(row store.File) string {
	return `"` + hex.EncodeToString(row.Sha256) + `"`
}

func (s *Service) stream(ctx context.Context, row store.File, input *ContentInput, present presenter) (*huma.StreamResponse, error) {
	asked := fileanswer.Asked{Range: input.Range, IfRange: input.IfRange, ETag: etagOf(row)}
	part, err := fileanswer.PartOf(asked, row.SizeBytes)
	if err != nil {
		return nil, err
	}
	content, err := s.openFile(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	header, err := present(row, content)
	if err != nil {
		return nil, errors.Join(err, content.Close())
	}
	return &huma.StreamResponse{Body: func(response huma.Context) {
		defer content.Close()
		part.Begin(response, header)
		s.send(response, content, part, row)
	}}, nil
}

func (s *Service) openFile(ctx context.Context, id uuid.UUID) (*os.File, error) {
	root, err := s.disk.open()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	content, err := openContent(root, id)
	if !errors.Is(err, errContentLost) {
		return content, err
	}
	ours, err := s.recognizes(ctx, root)
	switch {
	case err != nil:
		return nil, err
	case !ours:
		return nil, errAway
	default:
		return nil, errNoFile
	}
}

func (s *Service) send(response huma.Context, content *os.File, part fileanswer.Part, row store.File) {
	if _, err := content.Seek(part.Start, io.SeekStart); err != nil {
		s.dependencies.Logger.Error("find a range in the content", "file", row.ID, "error", err)
		return
	}
	ctx, done := s.untilStopped(response.Context())
	defer done()
	if isWaitingForCaller(ctx, row) {
		var left func()
		ctx, left = s.fetches.begin(ctx, row.ID)
		defer left()
	}
	err := deadline.Send(ctx, response, content, part.Length, s.idle)
	switch {
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		s.dependencies.Logger.Error("the content is shorter than its row says", "file", row.ID)
	case err != nil:
		s.dependencies.Logger.Debug("a download ended early", "file", row.ID, "error", err)
	}
}
