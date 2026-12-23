package files

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/deadline"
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
	return http.Header{
		"Content-Disposition": {named("attachment", row.Name)},
		"Content-Type":        {defaultMediaType},
	}, nil
}

func etagOf(row store.File) string {
	return `"` + hex.EncodeToString(row.Sha256) + `"`
}

func (s *Service) stream(ctx context.Context, row store.File, input *ContentInput, present presenter) (*huma.StreamResponse, error) {
	etag := etagOf(row)
	requested := input.Range
	if input.IfRange != "" && input.IfRange != etag {
		requested = ""
	}
	selected, partial, err := selectSection(requested, row.SizeBytes)
	if err != nil {
		problem := huma.NewError(http.StatusRequestedRangeNotSatisfiable, err.Error())
		return nil, huma.ErrorWithHeaders(problem, http.Header{"Content-Range": {fmt.Sprintf("bytes */%d", row.SizeBytes)}})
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
		for name, values := range header {
			response.SetHeader(name, values[0])
		}
		response.SetHeader("Accept-Ranges", "bytes")
		response.SetHeader("Content-Length", strconv.FormatInt(selected.length, 10))
		response.SetHeader("ETag", etag)
		response.SetHeader("X-Content-Type-Options", "nosniff")
		if partial {
			response.SetHeader("Content-Range", selected.contentRange())
			response.SetStatus(http.StatusPartialContent)
		} else {
			response.SetStatus(http.StatusOK)
		}
		s.send(response, content, selected, row.ID)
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

func (s *Service) send(response huma.Context, content *os.File, selected section, id uuid.UUID) {
	if _, err := content.Seek(selected.start, io.SeekStart); err != nil {
		s.dependencies.Logger.Error("find a range in the content", "file", id, "error", err)
		return
	}
	ctx, done := s.untilStopped(response.Context())
	defer done()
	err := deadline.Send(ctx, response, content, selected.length, s.idle)
	switch {
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		s.dependencies.Logger.Error("the content is shorter than its row says", "file", id)
	case err != nil:
		s.dependencies.Logger.Debug("a download ended early", "file", id, "error", err)
	}
}

func named(disposition, name string) string {
	plain := strings.Map(func(character rune) rune {
		if character < ' ' || character > '~' || strings.ContainsRune(`"\/%`, character) {
			return '_'
		}
		return character
	}, name)
	encoded := strings.ReplaceAll(url.QueryEscape(name), "+", "%20")
	return fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, disposition, plain, encoded)
}
