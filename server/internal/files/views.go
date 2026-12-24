package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/files/store"
)

const (
	noView       = ""
	lookedAt     = 512
	runsNothing  = "default-src 'none'; sandbox"
	portableType = "application/pdf"
)

var (
	stillPictures = []string{"avif", "avis"}
	phonePictures = []string{"heic", "heix", "heim", "heis", "hevc", "mif1", "msf1"}
	soundsOnly    = []string{"M4A ", "M4B ", "M4P "}
)

func (s *Service) getFileView(ctx context.Context, input *ViewInput) (*huma.StreamResponse, error) {
	row, err := s.findByText(ctx, input.FileID)
	if err != nil {
		return nil, err
	}
	if input.IfNoneMatch == etagOf(row) {
		return unchanged(row), nil
	}
	return s.stream(ctx, row, &input.ContentInput, toLookAt)
}

func unchanged(row store.File) *huma.StreamResponse {
	return &huma.StreamResponse{Body: func(response huma.Context) {
		response.SetHeader("Cache-Control", askAgain)
		response.SetHeader("ETag", etagOf(row))
		response.SetStatus(http.StatusNotModified)
	}}
}

func toLookAt(row store.File, content *os.File) (http.Header, error) {
	mediaType, err := lookAt(row.Name, content)
	if err != nil {
		return nil, err
	}
	if mediaType == noView {
		return nil, errNoView
	}
	header := http.Header{
		"Cache-Control":       {askAgain},
		"Content-Disposition": {filename.Disposition("inline", row.Name)},
		"Content-Type":        {mediaType},
		"Referrer-Policy":     {"no-referrer"},
	}
	if mediaType != portableType {
		header.Set("Content-Security-Policy", runsNothing)
	}
	return header, nil
}

func lookAt(name string, content *os.File) (string, error) {
	start := make([]byte, lookedAt)
	read, err := content.ReadAt(start, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return noView, fmt.Errorf("look at the start of the content: %w", err)
	}
	mediaType, found := viewedAs(name, start[:read])
	if !found {
		return noView, nil
	}
	return mediaType, nil
}

func viewTypeOf(row store.File) string {
	if row.ViewType == nil {
		return noView
	}
	return *row.ViewType
}

func (s *Service) viewTypeOfStored(root *os.Root, id uuid.UUID, name string) (string, error) {
	content, err := openContent(root, id)
	if err != nil {
		return noView, err
	}
	defer content.Close()
	return lookAt(name, content)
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

func viewedAs(name string, start []byte) (string, bool) {
	if brand, found := brandOf(start); found {
		return typeOfBrand(brand), true
	}
	ending := strings.ToLower(path.Ext(name))
	switch {
	case bytes.HasPrefix(start, []byte("fLaC")):
		return "audio/flac", true
	case beginsFrame(start) && ending == ".mp3":
		return "audio/mpeg", true
	case beginsFrame(start) && ending == ".aac":
		return "audio/aac", true
	}
	switch detected := http.DetectContentType(start); {
	case detected == "application/ogg" && ending == ".ogv":
		return "video/ogg", true
	case detected == "application/ogg":
		return "audio/ogg", true
	case detected == "video/webm" && bytes.Contains(start, []byte("matroska")):
		return "video/x-matroska", true
	case strings.HasPrefix(detected, "text/"):
		_, charset, _ := strings.Cut(detected, ";")
		return "text/plain;" + charset, true
	default:
		shown := detected == portableType || strings.HasPrefix(detected, "image/") ||
			strings.HasPrefix(detected, "audio/") || strings.HasPrefix(detected, "video/")
		return detected, shown
	}
}

func brandOf(start []byte) (string, bool) {
	if len(start) < 12 || string(start[4:8]) != "ftyp" {
		return "", false
	}
	return string(start[8:12]), true
}

func typeOfBrand(brand string) string {
	switch {
	case slices.Contains(stillPictures, brand):
		return "image/avif"
	case slices.Contains(phonePictures, brand):
		return "image/heic"
	case slices.Contains(soundsOnly, brand):
		return "audio/mp4"
	case brand == "qt  ":
		return "video/quicktime"
	default:
		return "video/mp4"
	}
}

func beginsFrame(start []byte) bool {
	return len(start) > 1 && start[0] == 0xFF && start[1]&0xE0 == 0xE0
}
