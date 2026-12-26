package agents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	attachmentsAtMost  = 20
	unusedKeptFor      = 24 * time.Hour
	slowestCarrying    = 256 << 10
	longestCarrying    = 10 * time.Minute
	forgetTimeout      = 10 * time.Second
	reportedFoldersMax = 1000
)

var carryingMethods = map[string]string{
	nodelink.MethodAgentStart: nodelink.MethodAgentStartAttached,
	nodelink.MethodAgentSend:  nodelink.MethodAgentSendAttached,
}

func (s *Service) receiveAttachment(ctx context.Context, caller identity.Caller, input *UploadAttachmentInput) (store.AgentAttachment, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return store.AgentAttachment{}, fmt.Errorf("name an attachment: %w", err)
	}
	var row store.AgentAttachment
	arriving := core.Arriving{ID: id, Request: input.request, AtMost: attachmentLimit}
	err = s.contents.Receive(ctx, arriving, func(ctx context.Context, content *os.File, received core.Received) error {
		mediaType, err := mediaTypeOf(content)
		if err != nil {
			return err
		}
		if isPicture(mediaType) && received.SizeBytes > pictureLimit {
			return errPictureTooLarge
		}
		row, err = s.queries.CreateAgentAttachment(ctx, store.CreateAgentAttachmentParams{
			ID:        id,
			Name:      storable(input.Name),
			MediaType: mediaType,
			SizeBytes: received.SizeBytes,
			Sha256:    received.SHA256,
			CreatedBy: caller.DeviceID,
			CreatedAt: s.now(),
		})
		if err != nil {
			return fmt.Errorf("store an attachment: %w", err)
		}
		return nil
	})
	return row, err
}

func (s *Service) findAttachment(ctx context.Context, id uuid.UUID) (store.AgentAttachment, error) {
	row, err := s.queries.GetAgentAttachment(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentAttachment{}, errUnknownAttachment
	}
	if err != nil {
		return store.AgentAttachment{}, fmt.Errorf("read an attachment: %w", err)
	}
	return row, nil
}

func (s *Service) attachTo(ctx context.Context, sessionID uuid.UUID, attachments []uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		return s.attach(ctx, s.queries.WithTx(tx), sessionID, attachments)
	})
}

func (s *Service) attach(ctx context.Context, queries *store.Queries, sessionID uuid.UUID, attachments []uuid.UUID) error {
	if len(attachments) == 0 {
		return nil
	}
	held, err := queries.HoldAgentAttachments(ctx, attachments)
	if err != nil {
		return fmt.Errorf("hold the attachments: %w", err)
	}
	if len(held) < len(attachments) {
		return errAttachmentGone
	}
	if err := queries.LinkAgentAttachments(ctx, store.LinkAgentAttachmentsParams{SessionID: sessionID, Now: s.now(), Ids: attachments}); err != nil {
		return fmt.Errorf("attach to an agent session: %w", err)
	}
	return nil
}

func (r request) digest() []byte {
	digest := sha256.New()
	_, _ = digest.Write([]byte(r.text))
	for _, id := range r.attachments {
		_, _ = digest.Write(append([]byte{0}, id[:]...))
	}
	return digest.Sum(nil)
}

func (r request) carryTime() time.Duration {
	size := int64(0)
	for _, attachment := range r.carried {
		size += attachment.SizeBytes
	}
	return min(time.Duration(size/slowestCarrying)*time.Second, longestCarrying)
}

func (s *Service) callCarrying(ctx context.Context, timeout time.Duration, nodeID, method string, asked request, parameters, result any) error {
	method, refusal := asked.methodFor(method)
	err := s.call(ctx, timeout+asked.carryTime(), nodeID, method, parameters, result)
	if refusal != nil && nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return refusal
	}
	return err
}

func (r request) methodFor(plain string) (method string, refusal error) {
	switch {
	case r.afterTurn && plain == nodelink.MethodAgentSend:
		return nodelink.MethodAgentSendNext, errNoQueue
	case r.question && plain == nodelink.MethodAgentStart:
		return nodelink.MethodAgentStartQuestion, errNoQuestions
	case r.fork != nil:
		return nodelink.MethodAgentStartForked, errNoForks
	case r.worktree != nil:
		return nodelink.MethodAgentStartWorktree, errNoWorktrees
	case r.planning:
		return nodelink.MethodAgentStartPlanned, errCannotPlan
	case len(r.carried) > 0:
		return carryingMethods[plain], errOlderNode
	default:
		return plain, nil
	}
}

func (s *Service) carry(ctx context.Context, asked request) (request, error) {
	if len(asked.attachments) == 0 {
		return asked, nil
	}
	rows, err := s.queries.FindAgentAttachments(ctx, asked.attachments)
	if err != nil {
		return asked, fmt.Errorf("find the attachments of a prompt: %w", err)
	}
	asked.carried = make([]nodelink.AgentAttachment, 0, len(asked.attachments))
	for _, id := range asked.attachments {
		index := slices.IndexFunc(rows, func(row store.AgentAttachment) bool { return row.ID == id })
		if index < 0 {
			return asked, errAttachmentGone
		}
		asked.carried = append(asked.carried, nodelink.AgentAttachment{
			ID:        id.String(),
			Name:      rows[index].Name,
			MediaType: rows[index].MediaType,
			SizeBytes: rows[index].SizeBytes,
			SHA256:    hex.EncodeToString(rows[index].Sha256),
		})
	}
	return asked, nil
}

func (c *change) attachedTo(ctx context.Context, event nodelink.AgentEvent) ([]uuid.UUID, error) {
	var named []uuid.UUID
	for _, text := range event.Attachments[:min(len(event.Attachments), attachmentsAtMost)] {
		if id, err := uuid.Parse(text); err == nil {
			named = append(named, id)
		}
	}
	if len(named) == 0 {
		return nil, nil
	}
	linked, err := c.queries.FindLinkedAgentAttachments(ctx, store.FindLinkedAgentAttachmentsParams{SessionID: c.session.ID, Ids: named})
	if err != nil {
		return nil, fmt.Errorf("find the attachments of an event: %w", err)
	}
	return slices.DeleteFunc(named, func(id uuid.UUID) bool { return !slices.Contains(linked, id) }), nil
}

func (s *Service) unwantedFolders(ctx context.Context, nodeID string, kept []string) ([]string, error) {
	var folders []uuid.UUID
	for _, text := range kept[:min(len(kept), reportedFoldersMax)] {
		if sessionID, err := uuid.Parse(text); err == nil {
			folders = append(folders, sessionID)
		}
	}
	if len(folders) == 0 {
		return nil, nil
	}
	wanted, err := s.queries.ListSessionsWithAttachments(ctx, store.ListSessionsWithAttachmentsParams{NodeID: nodeID, SessionIds: folders})
	if err != nil {
		return nil, fmt.Errorf("list agent sessions with attachments: %w", err)
	}
	var unwanted []string
	for _, sessionID := range folders {
		if !slices.Contains(wanted, sessionID) {
			unwanted = append(unwanted, sessionID.String())
		}
	}
	return unwanted, nil
}

func (s *Service) forgetFolder(ctx context.Context, nodeID string, sessionID uuid.UUID) {
	if !s.isLinked(nodeID) {
		return
	}
	unwanted, err := s.unwantedFolders(ctx, nodeID, []string{sessionID.String()})
	if err == nil && len(unwanted) > 0 {
		err = s.call(ctx, forgetTimeout, nodeID, nodelink.MethodAgentForget, nodelink.AgentForget{SessionID: sessionID.String()}, nil)
	}
	if err != nil {
		s.logger.Warn("a node keeps the attachments of a session until it connects again", "session", sessionID, "node", nodeID, "error", err)
	}
}

func (s *Service) forgetUnused(ctx context.Context) error {
	before := s.now().Add(-unusedKeptFor)
	if _, err := s.queries.UnlinkUnusedAgentAttachments(ctx, before); err != nil {
		return fmt.Errorf("let go of unused attachments: %w", err)
	}
	loose, err := s.queries.ListLooseAgentAttachments(ctx, before)
	if err != nil {
		return fmt.Errorf("list unused attachments: %w", err)
	}
	s.discardLoose(ctx, loose)
	return nil
}

func (s *Service) discardLoose(ctx context.Context, attachments []uuid.UUID) {
	if len(attachments) == 0 {
		return
	}
	var removed []uuid.UUID
	err := pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		if err := queries.LockAgentAttachments(ctx, attachments); err != nil {
			return fmt.Errorf("lock unused attachments: %w", err)
		}
		loose, err := queries.RemoveLooseAgentAttachments(ctx, attachments)
		if err != nil {
			return fmt.Errorf("remove unused attachments: %w", err)
		}
		removed = loose
		return nil
	})
	if err != nil {
		s.logger.Error("leave attachments for the next cleanup", "error", err)
		return
	}
	s.contents.Discard(removed...)
}

func (s *Service) ListContents(ctx context.Context, after uuid.UUID, limit int64) ([]uuid.UUID, error) {
	return s.queries.ListAgentAttachmentIDs(ctx, store.ListAgentAttachmentIDsParams{After: after, RowLimit: limit})
}

func (s *Service) KnownContents(ctx context.Context, ids []uuid.UUID) ([]uuid.UUID, error) {
	return s.queries.KnownAgentAttachmentIDs(ctx, ids)
}

func (s *Service) ForgetContent(ctx context.Context, id uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		if err := queries.LockAgentAttachments(ctx, []uuid.UUID{id}); err != nil {
			return fmt.Errorf("lock a lost attachment: %w", err)
		}
		if err := queries.UnlinkLostAgentAttachment(ctx, id); err != nil {
			return fmt.Errorf("let go of a lost attachment: %w", err)
		}
		if _, err := queries.RemoveLooseAgentAttachments(ctx, []uuid.UUID{id}); err != nil {
			return fmt.Errorf("remove a lost attachment: %w", err)
		}
		return nil
	})
}
