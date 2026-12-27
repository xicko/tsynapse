package files

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/deadline"
	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/files/store"
)

const (
	zipType            = "application/zip"
	zipExtension       = ".zip"
	zipTimestampLength = 9
	zipHasDescriptor   = 0x8
	zipPiece           = 1 << 20
	copyPiece          = 64 << 10
)

type packed struct {
	id        uuid.UUID
	path      string
	sizeBytes int64
	createdAt time.Time
}

func (s *Service) getFileGroupContent(ctx context.Context, input *GroupPathInput) (*huma.StreamResponse, error) {
	id, group, err := s.findGroup(ctx, input.GroupID)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListGroupFiles(ctx, store.ListGroupFilesParams{GroupID: id, Now: s.dependencies.Now()})
	if err != nil {
		return nil, fmt.Errorf("list the files of a group: %w", err)
	}
	contents := pack(rows)
	length, err := zipLength(contents)
	if err != nil {
		return nil, err
	}
	return &huma.StreamResponse{Body: func(response huma.Context) {
		response.SetHeader("Content-Disposition", filename.Disposition("attachment", filename.Safe(group.Name)+zipExtension))
		response.SetHeader("Content-Type", zipType)
		response.SetHeader("Content-Length", strconv.FormatInt(length, 10))
		response.SetHeader("X-Content-Type-Options", "nosniff")
		response.SetStatus(http.StatusOK)
		s.sendZip(response, id, contents)
	}}, nil
}

func (s *Service) sendZip(response huma.Context, groupID uuid.UUID, contents []packed) {
	ctx, done := s.untilStopped(response.Context())
	defer done()
	target, release := deadline.NewWriter(ctx, response, s.idle)
	defer release()
	if err := s.writeZip(ctx, target, contents); err != nil {
		s.dependencies.Logger.Info("the zip of a group ended early", "group", groupID, "error", err)
	}
}

func (s *Service) writeZip(ctx context.Context, target io.Writer, contents []packed) error {
	archive := zip.NewWriter(target)
	buffer := make([]byte, copyPiece)
	for _, content := range contents {
		if err := s.addToZip(ctx, archive, content, buffer); err != nil {
			return fmt.Errorf("add the file %s: %w", content.id, err)
		}
	}
	return archive.Close()
}

func (s *Service) addToZip(ctx context.Context, archive *zip.Writer, content packed, buffer []byte) error {
	file, err := s.openFile(ctx, content.id)
	if err != nil {
		return err
	}
	defer file.Close()
	writer, err := archive.CreateHeader(&zip.FileHeader{Name: content.path, Method: zip.Store, Modified: content.createdAt})
	if err != nil {
		return err
	}
	copied, err := io.CopyBuffer(writer, io.LimitReader(file, content.sizeBytes), buffer)
	if err == nil && copied < content.sizeBytes {
		return errContentLost
	}
	return err
}

type counter struct {
	total int64
}

func (c *counter) Write(piece []byte) (int, error) {
	c.total += int64(len(piece))
	return len(piece), nil
}

func zipLength(contents []packed) (int64, error) {
	var written counter
	archive := zip.NewWriter(&written)
	nothing := make([]byte, zipPiece)
	for _, content := range contents {
		size := uint64(max(0, content.sizeBytes))
		writer, err := archive.CreateRaw(&zip.FileHeader{
			Name:               content.path,
			Method:             zip.Store,
			Flags:              zipHasDescriptor,
			Extra:              make([]byte, zipTimestampLength),
			CompressedSize64:   size,
			UncompressedSize64: size,
		})
		if err != nil {
			return 0, fmt.Errorf("measure the zip: %w", err)
		}
		for left := content.sizeBytes; left > 0; left -= zipPiece {
			if _, err := writer.Write(nothing[:min(left, zipPiece)]); err != nil {
				return 0, fmt.Errorf("measure the zip: %w", err)
			}
		}
	}
	err := archive.Close()
	return written.total, err
}

func pack(rows []store.File) []packed {
	taken := map[string]int{}
	folders := make([]string, len(rows))
	for index, row := range rows {
		if row.Folder == "" {
			continue
		}
		folders[index] = strings.Join(filename.Folder(row.Folder), "/")
		for folder := folders[index]; folder != "."; folder = path.Dir(folder) {
			taken[strings.ToLower(folder)] = 1
		}
	}
	contents := make([]packed, 0, len(rows))
	for index, row := range rows {
		contents = append(contents, packed{
			id:        row.ID,
			path:      freePath(taken, folders[index], filename.Safe(row.Name)),
			sizeBytes: row.SizeBytes,
			createdAt: row.CreatedAt,
		})
	}
	return contents
}

func freePath(taken map[string]int, folder, name string) string {
	first := strings.ToLower(path.Join(folder, name))
	for number := taken[first] + 1; ; number++ {
		free := path.Join(folder, filename.Numbered(name, number))
		if lowered := strings.ToLower(free); taken[lowered] == 0 {
			taken[lowered], taken[first] = 1, number
			return free
		}
	}
}
