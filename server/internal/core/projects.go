package core

import (
	"context"

	"github.com/google/uuid"
)

type AgentProjects interface {
	ProjectsOf(ctx context.Context, sessionIDs []uuid.UUID) (projectIDs map[uuid.UUID]uuid.UUID, err error)
}
