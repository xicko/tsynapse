package agents

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/lockedpage"
	"github.com/xicko/tsynapse/server/internal/papers"
)

type AgentPage struct {
	ID        string    `json:"id" format:"uuid"`
	SessionID string    `json:"sessionId" format:"uuid"`
	Title     string    `json:"title"`
	SizeBytes int64     `json:"sizeBytes"`
	Markdown  bool      `json:"markdown,omitempty" doc:"A Markdown document instead of an HTML page. Its text is the content of the attachment with the same id"`
	CreatedAt time.Time `json:"createdAt" doc:"When the hub got the page"`
	Kept      bool      `json:"kept,omitempty" doc:"True when this is the copy that the hub kept, and the computer may have another version now: it cannot be reached, the file is gone, or only a star is left of what the agent said about it"`
}

type OpenAgentPageInput struct {
	PathInput
	Body struct {
		Address string `json:"address" minLength:"1" maxLength:"2000" doc:"The address of the page as the agent wrote it in an answer: file:///home/me/pages/plan.html, a path, or a path in the folder of the session"`
	}
}

type PagePathInput struct {
	PageID string `path:"pageId" format:"uuid"`
}

type PageViewInput struct {
	PagePathInput
	lockedpage.Input
}

type AttachedPageInput struct {
	AttachmentPathInput
	lockedpage.Input
}

func (s *Service) registerPages(api huma.API) {
	open := core.Operation("open-agent-page", http.MethodPost, "/agent-sessions/{sessionId}/pages", tag, "Open an HTML page or a Markdown document that an agent named in an answer", http.StatusOK)
	open.Description = "The computer of the session gives the page to the hub. It gives only HTML and Markdown files of at most 4 MB: from the folder of the session, from the folder of the skill answer-me-with-html, and those that an answer named and that changed since the session began. An answer of this session has to have the address."
	huma.Register(api, open, s.openPage)
	huma.Register(api, core.Operation("get-agent-page", http.MethodGet, "/agent-pages/{pageId}", tag, "Read what is known about a page of an agent", http.StatusOK), s.getPage)
	huma.Register(api, pageOperation("view-agent-page", "/agent-pages/{pageId}/view", "Show a page of an agent in a locked frame"), s.viewPage)
	huma.Register(api, pageOperation("get-agent-page-document", "/agent-pages/{pageId}/document", "Get the page of an agent for that frame"), s.getPageDocument)
	huma.Register(api, pageOperation("view-agent-attachment-page", "/agent-attachments/{attachmentId}/page/view", "Show an attached HTML file in a locked frame"), s.viewAttachedPage)
	huma.Register(api, pageOperation("get-agent-attachment-page-document", "/agent-attachments/{attachmentId}/page/document", "Get the attached HTML file for that frame"), s.getAttachedPageDocument)
}

func pageOperation(id, path, summary string) huma.Operation {
	return lockedpage.Describe(core.Operation(id, http.MethodGet, path, tag, summary, http.StatusOK))
}

func (s *Service) openPage(ctx context.Context, input *OpenAgentPageInput) (*PrivateOutput[AgentPage], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	address := strings.TrimSpace(input.Body.Address)
	if address == "" || address != storable(address) {
		return nil, blank("body.address")
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	found, isOlder, err := s.fetchPage(ctx, session, address)
	s.recordOutcome(ctx, openPageAction, sessionID, err)
	if err != nil {
		return nil, problem(err)
	}
	page := toPage(found)
	page.Kept = isOlder
	return &PrivateOutput[AgentPage]{CacheControl: privateAnswer, Body: page}, nil
}

func (s *Service) getPage(ctx context.Context, input *PagePathInput) (*PrivateOutput[AgentPage], error) {
	found, err := s.pageWith(ctx, input)
	if err != nil {
		return nil, problem(err)
	}
	return &PrivateOutput[AgentPage]{CacheControl: privateAnswer, Body: toPage(found)}, nil
}

func toPage(page keptPage) AgentPage {
	return AgentPage{ID: page.ID.String(), SessionID: page.SessionID.String(), Title: page.Title, SizeBytes: page.content.SizeBytes, Markdown: page.content.MediaType == papers.MarkdownType, CreatedAt: page.CreatedAt}
}
