package agents

import (
	"context"
	"fmt"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

type AgentArtifactCount struct {
	Count    int64 `json:"count"`
	ToReview int64 `json:"toReview,omitempty" doc:"How many of them nobody has opened yet"`
	Starred  int64 `json:"starred,omitempty" doc:"How many of them have a star"`
}

type AgentArtifact struct {
	ID        string    `json:"id" format:"uuid" doc:"A new version of the same page or file has another one"`
	SessionID string    `json:"sessionId" format:"uuid"`
	Kind      string    `json:"kind" enum:"page,document,picture,file" doc:"An HTML page, a Markdown document, a picture, or a file that was sent to a device"`
	Title     string    `json:"title"`
	FileName  string    `json:"fileName,omitempty" doc:"The name of the file on the computer. Missing for what never was a file"`
	Sequence  int64     `json:"sequence" doc:"Its place in the chat: the event with it, or the last one before it. 0 when the place is not known"`
	At        time.Time `json:"at"`
	Reviewed  bool      `json:"reviewed" doc:"True after somebody opened it on any device, or marked it"`
	Starred   bool      `json:"starred,omitempty" doc:"The hub keeps it when the output of its session goes"`
	OnlyStar  bool      `json:"onlyStar,omitempty" doc:"The output of its session is gone. Without its star this goes too, within an hour"`
	ContentID string    `json:"contentId,omitempty" format:"uuid" doc:"The page, document or picture on the hub. Missing until something that an answer only names was opened"`
	Address   string    `json:"address,omitempty" doc:"What to open it with when an answer names it"`
	Recipient string    `json:"recipient,omitempty" doc:"The device that a file was sent to"`

	SessionTitle string `json:"sessionTitle,omitempty" doc:"Only in the list over all sessions"`
}

type ListArtifactsInput struct {
	PathInput
	core.PageInput
}

type ListAllArtifactsInput struct {
	core.PageInput
	Show      string `query:"show" enum:"review,all,starred" default:"review" doc:"What nobody has opened yet, over all sessions that are not archived. Or everything, or what has a star, the archive included"`
	Search    string `query:"search" maxLength:"200" doc:"Only what has this text in its title or in the name of its file"`
	ProjectID string `query:"projectId" format:"uuid" doc:"Only what the sessions of this project left"`
	Kind      string `query:"kind" enum:"page,document,picture,file" doc:"Only this kind"`
}

type ArtifactPathInput struct {
	ArtifactID string `path:"artifactId" format:"uuid"`
}

type ChangeArtifactInput struct {
	ArtifactPathInput
	Body struct {
		Starred bool `json:"starred" doc:"Keep it when the output of its session goes. A page or document that an answer only names comes to the hub now, if its computer gives it. A file that was sent gets no star, because it belongs to Files"`
	}
}

type ReviewArtifactsInput struct {
	Body struct {
		IDs        []string `json:"ids,omitempty" nullable:"false" maxItems:"200" doc:"These"`
		ContentIDs []string `json:"contentIds,omitempty" nullable:"false" maxItems:"200" doc:"The ones with these pages, documents or pictures"`
		SessionID  string   `json:"sessionId,omitempty" format:"uuid" doc:"Everything of this session, together with through. With through alone everything of all sessions"`
		Through    string   `json:"through,omitempty" format:"uuid" doc:"The newest one that the owner saw in the list. What came after it stays to review"`
	}
}

type SaveArtifactInput struct {
	Body struct {
		ID        string `json:"id,omitempty" format:"uuid" doc:"One from the list"`
		ContentID string `json:"contentId,omitempty" format:"uuid" doc:"Or the page, document or picture that is open, exactly as it is"`
	}
}

type SavedArtifact struct {
	State   string `json:"state" enum:"saved,existing,coming" doc:"saved: there is a copy in Files now. existing: Files had exactly this already, and nothing was added. coming: the hub does not have the file, so its computer sends it now"`
	Name    string `json:"name" doc:"Its name in Files"`
	FileID  string `json:"fileId,omitempty" format:"uuid" doc:"The file. Missing while it is coming, and for a folder"`
	GroupID string `json:"groupId,omitempty" format:"uuid" doc:"The files of a folder that was sent"`
	Changed bool   `json:"changed,omitempty" doc:"True when the file that is coming has another size than when the agent sent it, so it is a newer version"`
	Kept    bool   `json:"kept,omitempty" doc:"True when the hub could not compare with the computer, because it did not answer or no longer has the file. The copy is then of the version that the hub has. A file that was sent had the same name and size, but maybe another content. This is so for a folder too"`
}

func (s *Service) registerArtifacts(api huma.API) {
	huma.Register(api, core.Operation("list-agent-artifacts", http.MethodGet, "/agent-sessions/{sessionId}/artifacts", tag, "List the pages, documents, pictures and files that an agent left for the owner, newest first", http.StatusOK), s.listArtifacts)
	huma.Register(api, core.Operation("list-all-agent-artifacts", http.MethodGet, "/agent-artifacts", tag, "List what agents left, over all sessions, newest first", http.StatusOK), s.listAllArtifacts)
	huma.Register(api, core.Operation("change-agent-artifact", http.MethodPatch, "/agent-artifacts/{artifactId}", tag, "Give something that an agent left a star, or take it away", http.StatusOK), s.changeArtifact)
	huma.Register(api, core.Operation("save-agent-artifact", http.MethodPost, "/agent-artifacts/files", tag, "Put a copy of something that an agent left into Files, where it stays without the session", http.StatusOK), s.saveArtifact)
	huma.Register(api, core.Operation("review-agent-artifacts", http.MethodPut, "/agent-artifacts/reviewed", tag, "Mark what agents left as reviewed, for all devices", http.StatusNoContent), s.reviewArtifacts)
}

func (s *Service) listArtifacts(ctx context.Context, input *ListArtifactsInput) (*core.Output[core.Page[AgentArtifact]], error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListAgentArtifacts(ctx, store.ListAgentArtifactsParams{SessionID: sessionID, Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list what an agent left: %w", err)
	}
	shown := func(row store.AgentArtifact) AgentArtifact { return toArtifact(row, session.RemovedThrough) }
	return &core.Output[core.Page[AgentArtifact]]{Body: core.NewPage(rows, input.Limit, shown, func(row store.AgentArtifact) uuid.UUID { return row.ID })}, nil
}

func (s *Service) reviewArtifacts(ctx context.Context, input *ReviewArtifactsInput) (*core.Empty, error) {
	ids, err := core.ParseIDs("body.ids", input.Body.IDs)
	if err != nil {
		return nil, err
	}
	contentIDs, err := core.ParseIDs("body.contentIds", input.Body.ContentIDs)
	if err != nil {
		return nil, err
	}
	now := s.now()
	wanted := store.ReviewAgentArtifactsParams{ReviewedAt: &now, Ids: ids, ContentIds: contentIDs}
	if input.Body.SessionID != "" && input.Body.Through == "" {
		return nil, huma.Error422UnprocessableEntity("a session needs the newest one that was seen")
	}
	if input.Body.SessionID != "" {
		named, err := core.ParseIDs("body", []string{input.Body.SessionID, input.Body.Through})
		if err != nil {
			return nil, err
		}
		wanted.SessionID, wanted.Through = &named[0], &named[1]
	}
	reviewed, err := s.queries.ReviewAgentArtifacts(ctx, wanted)
	if err == nil && input.Body.SessionID == "" && input.Body.Through != "" {
		reviewed, err = s.reviewEverything(ctx, input.Body.Through)
	}
	if err != nil {
		return nil, fmt.Errorf("mark what agents left as reviewed: %w", err)
	}
	return &core.Empty{}, s.wereReviewed(ctx, reviewed)
}

func (s *Service) reviewEverything(ctx context.Context, through string) ([]uuid.UUID, error) {
	newest, err := core.ParseIDs("body.through", []string{through})
	if err != nil {
		return nil, err
	}
	now := s.now()
	return s.queries.ReviewAllAgentArtifacts(ctx, store.ReviewAllAgentArtifactsParams{ReviewedAt: &now, Through: newest[0]})
}

func (s *Service) listAllArtifacts(ctx context.Context, input *ListAllArtifactsInput) (*core.Output[core.Page[AgentArtifact]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	wanted := store.ListAllAgentArtifactsParams{
		Before: before, ToReview: input.Show == showsReview, Starred: input.Show == showsStarred, Kind: input.Kind, Search: storable(strings.TrimSpace(input.Search)), RowLimit: int64(input.Limit) + 1,
	}
	if input.ProjectID != "" {
		projectID, err := projectIDFrom(input.ProjectID)
		if err != nil {
			return nil, err
		}
		wanted.ProjectID = &projectID
	}
	rows, err := s.queries.ListAllAgentArtifacts(ctx, wanted)
	if err != nil {
		return nil, fmt.Errorf("list what all agents left: %w", err)
	}
	shown := func(row store.ListAllAgentArtifactsRow) AgentArtifact {
		artifact := toArtifact(row.AgentArtifact, row.RemovedThrough)
		artifact.SessionTitle = row.SessionTitle
		return artifact
	}
	return &core.Output[core.Page[AgentArtifact]]{Body: core.NewPage(rows, input.Limit, shown, func(row store.ListAllAgentArtifactsRow) uuid.UUID { return row.AgentArtifact.ID })}, nil
}

func (s *Service) changeArtifact(ctx context.Context, input *ChangeArtifactInput) (*core.Output[AgentArtifact], error) {
	id, err := uuid.Parse(input.ArtifactID)
	if err != nil {
		return nil, problem(errUnknownArtifact)
	}
	changed, err := s.star(ctx, id, input.Body.Starred)
	if err != nil {
		return nil, problem(err)
	}
	session, err := s.find(ctx, changed.SessionID)
	if err != nil {
		return nil, problem(err)
	}
	return &core.Output[AgentArtifact]{Body: toArtifact(changed, session.RemovedThrough)}, nil
}

func toArtifact(row store.AgentArtifact, removedThrough int64) AgentArtifact {
	shown := AgentArtifact{
		ID: row.ID.String(), SessionID: row.SessionID.String(), Kind: row.Kind, Title: row.Title, Sequence: row.Sequence, At: row.LeftAt,
		Reviewed: row.ReviewedAt != nil, Starred: row.StarredAt != nil, OnlyStar: row.StarredAt != nil && row.Sequence == 0 && removedThrough > 0,
		Address: row.Address, Recipient: row.Recipient,
	}
	if row.Path != "" {
		shown.FileName = path.Base(strings.ReplaceAll(row.Path, `\`, "/"))
	}
	if row.ContentID != nil {
		shown.ContentID = row.ContentID.String()
	}
	return shown
}
