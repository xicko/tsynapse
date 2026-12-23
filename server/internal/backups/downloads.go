package backups

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/deadline"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const idleDownload = 30 * time.Second

type BackupInput struct {
	Name   string `path:"name" maxLength:"100"`
	Offset int64  `query:"offset" minimum:"0" doc:"Leave out this many bytes that the caller already has"`
}

type BackupContentInput struct {
	Checksum string `path:"checksum" pattern:"^[0-9a-f]{64}$" doc:"The SHA-256 of the content"`
	Offset   int64  `query:"offset" minimum:"0" doc:"Leave out this many bytes that the caller already has"`
}

func (s *Service) sendBackup(ctx context.Context, input *BackupInput) (*huma.StreamResponse, error) {
	return s.download(ctx, input.Offset, func(vault *backup.Vault) (*os.File, error) { return vault.Open(input.Name) })
}

func (s *Service) sendContent(ctx context.Context, input *BackupContentInput) (*huma.StreamResponse, error) {
	return s.download(ctx, input.Offset, func(vault *backup.Vault) (*os.File, error) { return vault.OpenContent(input.Checksum) })
}

func (s *Service) download(ctx context.Context, offset int64, open func(vault *backup.Vault) (*os.File, error)) (*huma.StreamResponse, error) {
	caller, _ := identity.FromContext(ctx)
	if caller.DeviceID == "" || !slices.Contains(s.dependencies.Nodes.WithCapability(backuplink.Capability), caller.DeviceID) {
		return nil, huma.Error403Forbidden("only a computer that was allowed to keep copies gets the backups")
	}
	var file *os.File
	err := s.withVault(func(vault *backup.Vault) (err error) {
		file, err = open(vault)
		return err
	})
	if errors.Is(err, backup.ErrUnknown) {
		return nil, huma.Error404NotFound("the hub does not have this")
	}
	if err != nil {
		return nil, err
	}
	length, err := restOf(file, offset)
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return &huma.StreamResponse{Body: func(response huma.Context) {
		defer func() { _ = file.Close() }()
		response.SetHeader("Content-Type", "application/octet-stream")
		response.SetHeader("Content-Length", strconv.FormatInt(length, 10))
		response.SetHeader("X-Content-Type-Options", "nosniff")
		response.SetStatus(http.StatusOK)
		sending, cancel := context.WithCancel(response.Context())
		defer cancel()
		defer context.AfterFunc(s.stopping, cancel)()
		if err := deadline.Send(sending, response, file, length, idleDownload); err != nil {
			s.dependencies.Logger.Debug("a computer stopped fetching a backup", "node", caller.DeviceID, "error", err)
		}
	}}, nil
}

func restOf(file *os.File, offset int64) (int64, error) {
	information, err := file.Stat()
	if err != nil {
		return 0, fmt.Errorf("measure a backup: %w", err)
	}
	if offset > information.Size() {
		return 0, huma.NewError(http.StatusRequestedRangeNotSatisfiable, "the offset is behind the end")
	}
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return 0, fmt.Errorf("find a place in a backup: %w", err)
	}
	return information.Size() - offset, nil
}
