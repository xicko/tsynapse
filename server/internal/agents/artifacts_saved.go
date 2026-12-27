package agents

import (
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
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
	wanted := nodelink.AgentFileWanted{Directory: workFolder(session), Path: left.Path}
	var found []core.StoredFile
	if left.SizeBytes > 0 {
		var err error
		if found, err = s.files.FindSent(ctx, core.SentFile{DeviceID: session.NodeID, Name: nameAtEnd(left.Path), SizeBytes: left.SizeBytes}); err != nil {
			return SavedArtifact{}, err
		}
		wanted.KnownBytes = left.SizeBytes
	}
	files := slices.DeleteFunc(slices.Clone(found), isFolder)
	for _, file := range files {
		wanted.KnownSha256 = append(wanted.KnownSha256, file.SHA256)
	}
	var given nodelink.AgentFileGiven
	err := s.call(ctx, fileTimeout, session.NodeID, nodelink.MethodAgentFile, wanted, &given)
	switch {
	case err != nil && len(found) > 0:
		s.logger.Info("a file that an agent sent was not compared with the one in Files", "session", session.ID, "error", err)
		return notCompared(likeliest(found, nodelink.HasCode(err, nodelink.CodeInvalid))), nil
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return SavedArtifact{}, errCannotGiveFiles
	case err != nil:
		return SavedArtifact{}, core.NodeError(err)
	}
	if index := slices.Index(wanted.KnownSha256, given.KnownSha256); index >= 0 {
		return savedAs(files[index]), nil
	}
	return SavedArtifact{State: comingState, Name: given.Name, Changed: left.SizeBytes > 0 && given.SizeBytes != left.SizeBytes}, nil
}

func isFolder(file core.StoredFile) bool {
	return file.IsGroup
}

func likeliest(found []core.StoredFile, wasFolder bool) core.StoredFile {
	index := slices.IndexFunc(found, func(file core.StoredFile) bool { return isFolder(file) == wasFolder })
	return found[max(index, 0)]
}

func notCompared(file core.StoredFile) SavedArtifact {
	saved := savedAs(file)
	saved.Kept = true
	return saved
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
	if shown := shorten.First(title, savedNameLimit); shown != title {
		title = shown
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
