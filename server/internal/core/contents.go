package core

import (
	"context"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type Arriving struct {
	ID      uuid.UUID
	Request huma.Context
	AtMost  int64
}

type Received struct {
	SizeBytes int64
	SHA256    []byte
}

type Contents interface {
	Receive(ctx context.Context, arriving Arriving, keep func(ctx context.Context, content *os.File, received Received) error) error
	Open(ctx context.Context, id uuid.UUID) (*os.File, error)
	Discard(ids ...uuid.UUID)
}

type ContentOwner interface {
	ListContents(ctx context.Context, after uuid.UUID, limit int64) ([]uuid.UUID, error)
	KnownContents(ctx context.Context, ids []uuid.UUID) ([]uuid.UUID, error)
	ForgetContent(ctx context.Context, id uuid.UUID) error
}
