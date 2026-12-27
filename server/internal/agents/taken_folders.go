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
	errWorktreeJudged = errors.New("a second opinion still reads in the worktree of this session, wait for it or stop it first")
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
	busy, err := s.busyOn(ctx, nodeID, except...)
	return slices.DeleteFunc(busy, func(session store.AgentSession) bool {
		return session.ApprovalPolicy == readOnlyPolicy || !shareFolder(session, folder)
	}), err
}

func (s *Service) busyOn(ctx context.Context, nodeID string, except ...uuid.UUID) ([]store.AgentSession, error) {
	busy, err := s.queries.ListAgentSessionsInFolders(ctx, store.ListAgentSessionsInFoldersParams{NodeID: nodeID, QueuedAfter: queuedAfter(s.now())})
	if err != nil {
		return nil, fmt.Errorf("list the agents that work on a computer: %w", err)
	}
	return slices.DeleteFunc(busy, func(session store.AgentSession) bool { return slices.Contains(except, session.ID) }), nil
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

func (s *Service) keepsNobody(ctx context.Context, session store.AgentSession) error {
	if err := s.keepsNoWriter(ctx, session); err != nil {
		return err
	}
	busy, err := s.busyOn(ctx, session.NodeID, session.ID)
	index := slices.IndexFunc(busy, func(other store.AgentSession) bool { return isInside(workFolder(other), session.WorktreeDirectory) })
	switch {
	case err != nil || index < 0:
		return err
	case busy[index].OpinionOf != nil:
		return errWorktreeJudged
	}
	return errWorktreeShared
}

func isInside(folder, outer string) bool {
	return strings.HasPrefix(folderPath(folder)+"/", folderPath(outer)+"/")
}

func shareFolder(session store.AgentSession, folder string) bool {
	theirs, ours := folderPath(workFolder(session)), folderPath(folder)
	if session.WorktreeFrom != "" {
		return session.WorktreeDirectory != "" && theirs == ours
	}
	return isInside(theirs, ours) || isInside(ours, theirs)
}

func folderPath(folder string) string {
	return strings.ToLower(strings.TrimRight(strings.ReplaceAll(folder, `\`, "/"), "/"))
}
