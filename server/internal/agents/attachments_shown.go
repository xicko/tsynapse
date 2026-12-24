package agents

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
)

type described map[uuid.UUID]AgentAttachment

func (s *Service) describe(ctx context.Context, attachments []uuid.UUID) (described, error) {
	if len(attachments) == 0 {
		return described{}, nil
	}
	rows, err := s.queries.FindAgentAttachments(ctx, attachments)
	if err != nil {
		return nil, fmt.Errorf("find attachments: %w", err)
	}
	known := make(described, len(rows))
	for _, row := range rows {
		known[row.ID] = toAttachment(row)
	}
	return known, nil
}

func (d described) of(attachments []uuid.UUID) []AgentAttachment {
	var shown []AgentAttachment
	for _, id := range attachments {
		if attachment, found := d[id]; found {
			shown = append(shown, attachment)
		}
	}
	return shown
}

func (d described) session(row store.AgentSession) AgentSession {
	session := toSession(row)
	session.Attachments = d.of(row.Attachments)
	return session
}

func (d described) message(row store.AgentMessage) WaitingMessage {
	return WaitingMessage{ID: row.ID.String(), Text: row.Body, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, Attachments: d.of(row.Attachments)}
}

func (d described) event(row store.AgentEvent) AgentEvent {
	return AgentEvent{Sequence: row.Sequence, Kind: row.Kind, Text: row.Body, Tool: row.Tool, Detail: row.Detail, At: row.At, Attachments: d.of(row.Attachments)}
}

func toAttachment(row store.AgentAttachment) AgentAttachment {
	return AgentAttachment{ID: row.ID.String(), Name: row.Name, MediaType: row.MediaType, SizeBytes: row.SizeBytes}
}

func attachmentsOfSessions(rows []store.AgentSession) []uuid.UUID {
	var attachments []uuid.UUID
	for _, row := range rows {
		attachments = append(attachments, row.Attachments...)
	}
	return attachments
}

func attachmentsOfMessages(rows []store.AgentMessage) []uuid.UUID {
	var attachments []uuid.UUID
	for _, row := range rows {
		attachments = append(attachments, row.Attachments...)
	}
	return attachments
}

func attachmentsOfEvents(rows []store.AgentEvent) []uuid.UUID {
	var attachments []uuid.UUID
	for _, row := range rows {
		attachments = append(attachments, row.Attachments...)
	}
	return attachments
}
