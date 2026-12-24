package coretest

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

type Contents struct {
	Directory string
}

func (c *Contents) Receive(ctx context.Context, arriving core.Arriving, keep func(ctx context.Context, content *os.File, received core.Received) error) error {
	content, err := os.OpenFile(c.path(arriving.ID), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = content.Close() }()
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(content, digest), arriving.Request.BodyReader())
	if err == nil {
		err = keep(ctx, content, core.Received{SizeBytes: size, SHA256: digest.Sum(nil)})
	}
	if err != nil {
		return errors.Join(err, os.Remove(content.Name()))
	}
	return nil
}

func (c *Contents) Open(_ context.Context, id uuid.UUID) (*os.File, error) {
	return os.Open(c.path(id))
}

func (c *Contents) Discard(ids ...uuid.UUID) {
	for _, id := range ids {
		_ = os.Remove(c.path(id))
	}
}

func (c *Contents) path(id uuid.UUID) string {
	return filepath.Join(c.Directory, id.String())
}
