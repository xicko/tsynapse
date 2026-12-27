package agents

import (
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	saveAction  = "agent.artifact.save"
	fileTimeout = 15 * time.Second

	savedState    = "saved"
	existingState = "existing"
	comingState   = "coming"

	savedNameLimit = 80
)

var (
	pictureEndings = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}

	errCannotGiveFiles = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "give a file that an agent sent"))
	errOneArtifact     = huma.Error422UnprocessableEntity("name one thing, either from the list or by its content")
)

func (s *Service) saveArtifact(ctx context.Context, input *SaveArtifactInput) (*core.Output[SavedArtifact], error) {
	if (input.Body.ID == "") == (input.Body.ContentID == "") {
		return nil, errOneArtifact
	}
	id, err := uuid.Parse(cmp.Or(input.Body.ID, input.Body.ContentID))
	if err != nil {
		return nil, problem(errUnknownArtifact)
	}
	var saved SavedArtifact
	var sessionID uuid.UUID
	if input.Body.ID != "" {
		saved, sessionID, err = s.saveListed(ctx, id)
	} else {
		saved, sessionID, err = s.saveOpened(ctx, id)
	}
	if sessionID != uuid.Nil {
		s.recordOutcome(ctx, saveAction, sessionID, err)
	}
	if err != nil {
		return nil, problem(err)
	}
	return &core.Output[SavedArtifact]{Body: saved}, nil
}

func (s *Service) saveListed(ctx context.Context, id uuid.UUID) (saved SavedArtifact, sessionID uuid.UUID, err error) {
	left, err := s.queries.GetAgentArtifact(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return saved, sessionID, errUnknownArtifact
	}
	if err != nil {
		return saved, sessionID, fmt.Errorf("read what is saved: %w", err)
	}
	session, err := s.find(ctx, left.SessionID)
	if err != nil {
		return saved, sessionID, err
	}
	if left.Kind == artifactFile {
		saved, err = s.saveSent(ctx, session, left)
		return saved, session.ID, err
	}
	content, isOlder, err := s.contentOf(ctx, session, left)
	if err != nil {
		return saved, session.ID, err
	}
	saved, err = s.saveCopy(ctx, session, left.Title, content)
	saved.Kept = isOlder
	return saved, session.ID, err
}

func (s *Service) saveOpened(ctx context.Context, contentID uuid.UUID) (saved SavedArtifact, sessionID uuid.UUID, err error) {
	left, err := s.queries.FindAgentArtifactWithContent(ctx, &contentID)
	title, sessionID := left.Title, left.SessionID
	if errors.Is(err, pgx.ErrNoRows) {
		page, err := s.readPage(ctx, contentID)
		if errors.Is(err, errUnknownPage) {
			return saved, sessionID, errUnknownArtifact
		}
		if err != nil {
			return saved, sessionID, err
		}
		title, sessionID = page.Title, page.SessionID
	} else if err != nil {
		return saved, sessionID, fmt.Errorf("find what is open: %w", err)
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return saved, sessionID, err
	}
	content, err := s.findAttachment(ctx, contentID)
	if err != nil {
		return saved, sessionID, err
	}
	saved, err = s.saveCopy(ctx, session, title, content)
	return saved, sessionID, err
}

func (s *Service) contentOf(ctx context.Context, session store.AgentSession, left store.AgentArtifact) (content store.AgentAttachment, isOlder bool, err error) {
	if left.ContentID != nil {
		content, err = s.findAttachment(ctx, *left.ContentID)
		if err != nil || left.Address == "" || hex.EncodeToString(content.Sha256) == left.Sha256 {
			return content, false, err
		}
	}
	if left.Address == "" {
		return content, false, errUnknownArtifact
	}
	page, isOlder, err := s.fetchPage(ctx, session, left.Address)
	return page.content, isOlder, err
}

func (s *Service) saveCopy(ctx context.Context, session store.AgentSession, title string, content store.AgentAttachment) (SavedArtifact, error) {
	project, err := s.projectNameOf(ctx, session)
	if err != nil {
		return SavedArtifact{}, err
	}
	kept, err := s.files.Keep(ctx, core.Copy{
		ContentID: content.ID, Name: nameInFiles(title, content), MediaType: content.MediaType, SizeBytes: content.SizeBytes, SHA256: content.Sha256,
		DeviceID: session.NodeID, ProjectName: project,
	})
	if err != nil {
		return SavedArtifact{}, err
	}
	return savedAs(kept), nil
}

func (s *Service) projectNameOf(ctx context.Context, session store.AgentSession) (string, error) {
	sitting, err := s.seatFor(ctx, session)
	if err != nil || sitting.project.Kind == projectOfSession {
		return "", err
	}
	return cmp.Or(sitting.project.Title, sitting.project.Name), nil
}

func (s *Service) saveSent(ctx context.Context, session store.AgentSession, left store.AgentArtifact) (SavedArtifact, error) {
	if left.SizeBytes > 0 {
		sent := core.SentFile{DeviceID: session.NodeID, Name: path.Base(left.Path), SizeBytes: left.SizeBytes}
		found, isThere, err := s.files.FindSent(ctx, sent)
		if err != nil || isThere {
			return savedAs(found), err
		}
	}
	var promised nodelink.FilePromised
	err := s.call(ctx, fileTimeout, session.NodeID, nodelink.MethodAgentFile, nodelink.AgentFileWanted{Directory: workFolder(session), Path: left.Path}, &promised)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return SavedArtifact{}, errCannotGiveFiles
	}
	if err != nil {
		return SavedArtifact{}, core.NodeError(err)
	}
	return SavedArtifact{State: comingState, Name: promised.Name}, nil
}

func savedAs(file core.StoredFile) SavedArtifact {
	saved := SavedArtifact{State: savedState, Name: file.Name}
	if file.WasThere {
		saved.State = existingState
	}
	if file.IsGroup {
		saved.GroupID = file.ID.String()
	} else {
		saved.FileID = file.ID.String()
	}
	return saved
}

func nameInFiles(title string, content store.AgentAttachment) string {
	ending := cmp.Or(pictureEndings[content.MediaType], path.Ext(content.Name))
	if given := path.Ext(title); strings.EqualFold(given, ending) || pictureEndings[content.MediaType] != "" && strings.EqualFold(given, ".jpeg") {
		title = strings.TrimSuffix(title, given)
	}
	letters := []rune(title)
	if len(letters) > savedNameLimit {
		title = string(letters[:savedNameLimit])
		if end := strings.LastIndexByte(title, ' '); end > 0 {
			title = title[:end]
		}
	}
	title = strings.TrimRight(title, " .…")
	if title == "" {
		return content.Name
	}
	return title + ending
}
