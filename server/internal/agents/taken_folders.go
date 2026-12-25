package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
)

var (
	errFolderTaken    = errors.New("another agent works in this folder")
	errWorktreeShared = errors.New("another agent works in the worktree of this session, stop it first")
)

func (s *Service) holdFolder(ctx context.Context, nodeID, folder string, except ...uuid.UUID) (release func(), err error) {
	release, err = s.locks.acquire(ctx, uuid.NewSHA1(uuid.NameSpaceURL, []byte("folders of "+nodeID)))
	if err != nil {
		return nil, err
	}
	writers, err := s.writersIn(ctx, nodeID, folder, except...)
	if err == nil && len(writers) > 0 {
		err = errFolderTaken
	}
	if err != nil {
		release()
		return nil, err
	}
	return release, nil
}

func (s *Service) writersIn(ctx context.Context, nodeID, folder string, except ...uuid.UUID) ([]store.AgentSession, error) {
	busy, err := s.queries.ListWritingAgentSessions(ctx, store.ListWritingAgentSessionsParams{NodeID: nodeID, QueuedAfter: queuedAfter(s.now())})
	if err != nil {
		return nil, fmt.Errorf("list the agents that work on a computer: %w", err)
	}
	return slices.DeleteFunc(busy, func(session store.AgentSession) bool {
		return slices.Contains(except, session.ID) || !shareFolder(session, folder)
	}), nil
}

func (s *Service) keepsNoWriter(ctx context.Context, session store.AgentSession) error {
	if session.WorktreeDirectory == "" || session.WorktreeRemoved {
		return nil
	}
	writers, err := s.writersIn(ctx, session.NodeID, session.WorktreeDirectory, session.ID)
	if err == nil && len(writers) > 0 {
		return errWorktreeShared
	}
	return err
}

func shareFolder(session store.AgentSession, folder string) bool {
	theirs, ours := folderPath(workFolder(session)), folderPath(folder)
	if session.WorktreeFrom != "" {
		return session.WorktreeDirectory != "" && theirs == ours
	}
	if theirs == ours {
		return true
	}
	return strings.HasPrefix(theirs, ours+"/") || strings.HasPrefix(ours, theirs+"/")
}

func folderPath(folder string) string {
	return strings.ToLower(strings.TrimRight(strings.ReplaceAll(folder, `\`, "/"), "/"))
}
