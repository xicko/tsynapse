package agents

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

type AgentPage struct {
	ID        string    `json:"id" format:"uuid"`
	SessionID string    `json:"sessionId" format:"uuid"`
	Title     string    `json:"title"`
	SizeBytes int64     `json:"sizeBytes"`
	CreatedAt time.Time `json:"createdAt" doc:"When the hub got the page"`
	Kept      bool      `json:"kept,omitempty" doc:"True when the computer cannot be reached now and this is the copy from the last time. The file may have changed since"`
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
	Replies bool   `query:"replies" doc:"With it the page can offer a text, which the view passes on to the app. The app shows it to the owner and never sends it by itself"`
	Into    string `header:"Sec-Fetch-Dest"`
	host    string
}

func (i *PageViewInput) Resolve(ctx huma.Context) []error {
	i.host = ctx.Host()
	return nil
}

func (s *Service) registerPages(api huma.API) {
	open := core.Operation("open-agent-page", http.MethodPost, "/agent-sessions/{sessionId}/pages", tag, "Open an HTML page that an agent named in an answer", http.StatusOK)
	open.Description = "The computer of the session gives the page to the hub. It gives only HTML files of at most 4 MB in the folder of the session and in the folder of the skill answer-me-with-html, and only when an answer of this session has the address."
	huma.Register(api, open, s.openPage)
	huma.Register(api, core.Operation("get-agent-page", http.MethodGet, "/agent-pages/{pageId}", tag, "Read what is known about a page of an agent", http.StatusOK), s.getPage)
	huma.Register(api, pageOperation("view-agent-page", "/agent-pages/{pageId}/view", "Show a page of an agent in a locked frame"), s.viewPage)
	huma.Register(api, pageOperation("get-agent-page-document", "/agent-pages/{pageId}/document", "Get the page of an agent for that frame"), s.getPageDocument)
}

func pageOperation(id, path, summary string) huma.Operation {
	operation := core.Operation(id, http.MethodGet, path, tag, summary, http.StatusOK)
	operation.Description = "The page may run its own scripts. It reaches no network, no storage, not the hub and not the app."
	operation.Responses = map[string]*huma.Response{"200": {Description: "A page for a browser", Content: map[string]*huma.MediaType{pageType: {Schema: &huma.Schema{Type: huma.TypeString}}}}}
	return operation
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
	return AgentPage{ID: page.ID.String(), SessionID: page.SessionID.String(), Title: page.Title, SizeBytes: page.content.SizeBytes, CreatedAt: page.CreatedAt}
}
