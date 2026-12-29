package agents

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/papers"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	exportAction = "agent.export"
	exportedName = "session.md"
	exportedRows = 500
)

func (s *Service) registerExport(api huma.API) {
	huma.Register(api, core.Operation("export-agent-session", http.MethodPost, "/agent-sessions/{sessionId}/export", tag, "Write a session as a Markdown document into Files: what was said, asked and answered, and one line for each step, with the shortened output of commands and without what looks like a key", http.StatusOK), s.exportSession)
	huma.Register(api, core.Operation("read-agent-session-as-markdown", http.MethodGet, "/agent-sessions/{sessionId}/markdown", tag, "Read a session as the Markdown document that the export writes, to give it to somebody from this device", http.StatusOK), s.readAsMarkdown)
}

type AgentSessionDocument struct {
	Name        string `json:"name" doc:"A name for the file"`
	Text        string `json:"text" doc:"Markdown"`
	KeysLeftOut int    `json:"keysLeftOut" minimum:"0" doc:"How many places looked like a key or a password. A mark stands there instead. Others can still be in the text"`
}

func (s *Service) readAsMarkdown(ctx context.Context, input *PathInput) (*PrivateOutput[AgentSessionDocument], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	document, err := s.write(ctx, session)
	if err != nil {
		return nil, err
	}
	return &PrivateOutput[AgentSessionDocument]{CacheControl: privateAnswer, Body: document}, nil
}

func (s *Service) exportSession(ctx context.Context, input *PathInput) (*core.Output[SavedArtifact], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	saved, err := s.export(ctx, sessionID)
	s.recordOutcome(ctx, exportAction, sessionID, err)
	if err != nil {
		return nil, problem(err)
	}
	return &core.Output[SavedArtifact]{Body: saved}, nil
}

func (s *Service) export(ctx context.Context, sessionID uuid.UUID) (SavedArtifact, error) {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return SavedArtifact{}, err
	}
	written, err := s.write(ctx, session)
	if err != nil {
		return SavedArtifact{}, err
	}
	project, err := s.projectNameOf(ctx, session)
	if err != nil {
		return SavedArtifact{}, err
	}
	kept, err := s.files.Keep(ctx, core.Copy{Written: []byte(written.Text), Name: written.Name, MediaType: papers.MarkdownType, DeviceID: session.NodeID, ProjectName: project})
	if err != nil {
		return SavedArtifact{}, err
	}
	return savedAs(kept), nil
}

func (s *Service) write(ctx context.Context, session store.AgentSession) (AgentSessionDocument, error) {
	zone, _, err := s.morningSettings(ctx)
	if err != nil {
		return AgentSessionDocument{}, err
	}
	plans, err := s.queries.ListDecidedAgentPlans(ctx, session.ID)
	if err != nil {
		return AgentSessionDocument{}, fmt.Errorf("list the plans of a session: %w", err)
	}
	page := &transcript{reader: wording.OfReader(ctx), zone: zone, agent: nameOf(session.Provider), plans: map[int64]string{}}
	for _, plan := range plans {
		page.plans[plan.DecidedAt.UnixMicro()] = plan.Summary
	}
	page.open(session, s.computerInWords(ctx, session.NodeID))
	first := AgentEvent{Kind: kindPrompt, Text: session.Prompt, At: session.CreatedAt}
	for after := int64(0); ; {
		rows, err := s.queries.ListWrittenAgentEvents(ctx, store.ListWrittenAgentEventsParams{SessionID: session.ID, After: after, RowLimit: exportedRows})
		if err != nil {
			return AgentSessionDocument{}, fmt.Errorf("list what a session said: %w", err)
		}
		if after == 0 && session.RemovedThrough == 0 && len(session.Rewound) == 0 && (len(rows) == 0 || rows[0].Kind != kindPrompt) {
			page.add(first)
		}
		if len(rows) == 0 {
			page.endSteps()
			name := nameInFiles(page.title, store.AgentAttachment{Name: exportedName, MediaType: papers.MarkdownType})
			return AgentSessionDocument{Name: name, Text: page.text.String(), KeysLeftOut: page.keysLeftOut}, nil
		}
		known, err := s.describe(ctx, attachmentsOfEvents(rows))
		if err != nil {
			return AgentSessionDocument{}, err
		}
		for _, row := range rows {
			event, err := known.event(row)
			if err != nil {
				return AgentSessionDocument{}, err
			}
			if told, isEvent := event.ToldIn(page.reader).(AgentEvent); isEvent {
				event = told
			}
			page.add(event)
			after = row.Sequence
		}
	}
}
