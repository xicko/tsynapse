package agents

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/lockedpage"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/papers"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	kindPage       = "page"
	pageEnding     = ".html"
	documentEnding = ".md"
	untitledPage   = "Page"

	openPageAction = "agent.page"
	pageTimeout    = 45 * time.Second
	pageTitleLimit = 120

	pagesOfSession = 100 << 20
)

var (
	errUnknownPage = errors.New("this page is no longer on the hub")
	errNotNamed    = errors.New("the agent named no such page in this session")
	errManyPages   = errors.New("this session already has 100 MB of pages")

	errCannotShowPages     = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "show pages"))
	errCannotShowDocuments = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "show Markdown documents"))
)

const (
	errPageRefused   = crewRefusalError("The hub did not get this page. Show it again.")
	errOnlyReading   = crewRefusalError("A session that may only read shows no pages and no pictures.")
	errTooManyPages  = crewRefusalError("This session has shown 100 MB of pages, and the hub keeps no more. Say it in text.")
	errSessionPassed = crewRefusalError("This session is over.")
)

type keptPage struct {
	store.AgentPage
	content store.AgentAttachment
}

func (s *Service) showPage(ctx context.Context, asking seat, shown nodelink.AgentPageShown) (string, error) {
	if asking.session.ApprovalPolicy == readOnlyPolicy {
		return "", errOnlyReading
	}
	isMarkdown := papers.IsMarkdown(shown.Path)
	content, found, err := s.arrivedPage(ctx, asking.session.NodeID, shown.AttachmentID, isMarkdown)
	if errors.Is(err, errUnknownPage) {
		return "", errPageRefused
	}
	if err != nil {
		return "", err
	}
	title := pageTitle(shown.Title, found, storable(shown.Path))
	event := store.CreateAgentEventsParams{Kind: kindPage, Body: title, Attachments: []uuid.UUID{content.ID}}
	left := withContent(artifact{kind: kindOfPaper(shown.Path), title: title, path: shorten.Counted(storable(shown.Path), pathLimit)}, content)
	err = s.showInChat(ctx, asking, event, left, func(ctx context.Context, made *change) error {
		_, err := s.keepPage(ctx, made.queries, made.session.ID, content, title, "", isMarkdown)
		return err
	})
	if errors.Is(err, errManyPages) {
		return "", errTooManyPages
	}
	if err != nil {
		return "", err
	}
	return "The owner sees the page as a card in the chat and can open it there.", nil
}

func (s *Service) showInChat(ctx context.Context, asking seat, event store.CreateAgentEventsParams, left artifact, keep func(ctx context.Context, made *change) error) error {
	_, err := s.change(ctx, asking.session.ID, func(ctx context.Context, made *change) error {
		if made.session.Run != asking.session.Run || !isActive(made.session.State) {
			return errSessionPassed
		}
		if err := keep(ctx, made); err != nil {
			return err
		}
		event.At = made.now
		made.add(event)
		return made.leave(ctx, left)
	})
	return err
}

func (s *Service) arrivedFrom(ctx context.Context, nodeID, name string) (store.AgentAttachment, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return store.AgentAttachment{}, errUnknownAttachment
	}
	content, err := s.findAttachment(ctx, id)
	if err == nil && content.CreatedBy != nodeID {
		return store.AgentAttachment{}, errUnknownAttachment
	}
	return content, err
}

func (s *Service) arrivedPage(ctx context.Context, nodeID, name string, isMarkdown bool) (content store.AgentAttachment, title string, err error) {
	content, err = s.arrivedFrom(ctx, nodeID, name)
	if errors.Is(err, errUnknownAttachment) || err == nil && (content.MediaType != plainType || content.SizeBytes > nodelink.PageLimit) {
		return content, "", errUnknownPage
	}
	if err != nil {
		return content, "", err
	}
	written, err := s.contents.Open(ctx, content.ID)
	if err != nil {
		return content, "", err
	}
	defer written.Close()
	return content, papers.Title(written, isMarkdown), nil
}

func (s *Service) keepPage(ctx context.Context, queries *store.Queries, sessionID uuid.UUID, content store.AgentAttachment, title, address string, isMarkdown bool) (keptPage, error) {
	used, err := queries.SumAgentPages(ctx, sessionID)
	if err != nil {
		return keptPage{}, fmt.Errorf("measure the pages of a session: %w", err)
	}
	if used+content.SizeBytes > pagesOfSession {
		return keptPage{}, errManyPages
	}
	if err := s.attach(ctx, queries, sessionID, []uuid.UUID{content.ID}); err != nil {
		return keptPage{}, err
	}
	ending, mediaType := pageEnding, lockedpage.MediaType
	if isMarkdown {
		ending, mediaType = documentEnding, papers.MarkdownType
	}
	named, err := queries.NameAgentAttachment(ctx, store.NameAgentAttachmentParams{ID: content.ID, Name: title + ending, MediaType: mediaType})
	if err != nil {
		return keptPage{}, fmt.Errorf("name a page: %w", err)
	}
	page, err := queries.CreateAgentPage(ctx, store.CreateAgentPageParams{ID: content.ID, SessionID: sessionID, Title: title, Address: address, CreatedAt: s.now()})
	if err != nil {
		return keptPage{}, fmt.Errorf("store a page: %w", err)
	}
	return keptPage{AgentPage: page, content: named}, nil
}

func (s *Service) fetchPage(ctx context.Context, session store.AgentSession, address string) (page keptPage, isOlder bool, err error) {
	left, err := s.artifactAt(ctx, session.ID, address)
	if err != nil {
		return page, false, err
	}
	isStarred := left.StarredAt != nil
	isNamed, err := s.queries.IsAddressInAnswer(ctx, store.IsAddressInAnswerParams{SessionID: session.ID, Address: address, Unescaped: unescaped(address)})
	if err != nil {
		return page, false, fmt.Errorf("look for the address of a page: %w", err)
	}
	if !isNamed && !isStarred {
		return page, false, errNotNamed
	}
	kept, err := s.keptAt(ctx, session.ID, address, left)
	isKept := err == nil
	if err != nil && !errors.Is(err, errUnknownPage) {
		return page, false, err
	}
	if isKept && !isNamed {
		return kept, true, nil
	}
	wanted := nodelink.AgentPageWanted{
		Directory: workFolder(session), Address: address, Known: hex.EncodeToString(kept.content.Sha256),
		SessionID: session.ID.String(), Path: left.Path, Seal: left.Seal,
	}
	var found nodelink.AgentPageFound
	err = s.call(ctx, pageTimeout, session.NodeID, nodelink.MethodAgentPage, wanted, &found)
	switch {
	case isKept && err != nil && (isStarred || isAway(err)):
		return kept, true, nil
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return page, false, errCannotShowPages
	case papers.IsMarkdown(withoutPart(address)) && nodelink.HasCode(err, nodelink.CodeInvalid):
		return page, false, errCannotShowDocuments
	case err != nil:
		return page, false, core.NodeError(err)
	case found.Unchanged && isKept:
		return kept, false, s.fillArtifact(ctx, session.ID, address, found.Path, kept)
	}
	page, err = s.replacePage(ctx, session, address, found.AttachmentID)
	if err != nil {
		return page, false, err
	}
	return page, false, s.fillArtifact(ctx, session.ID, address, found.Path, page)
}

func (s *Service) replacePage(ctx context.Context, session store.AgentSession, address, attachmentID string) (page keptPage, err error) {
	isMarkdown := papers.IsMarkdown(withoutPart(address))
	content, title, err := s.arrivedPage(ctx, session.NodeID, attachmentID, isMarkdown)
	if err != nil {
		return page, err
	}
	var older []uuid.UUID
	err = s.locked(ctx, session.ID, func(ctx context.Context, queries *store.Queries, _ store.AgentSession) error {
		kept, err := findPage(ctx, queries, session.ID, address)
		if err == nil && bytes.Equal(kept.content.Sha256, content.Sha256) {
			page = kept
			return nil
		}
		if err != nil && !errors.Is(err, errUnknownPage) {
			return err
		}
		if older, err = queries.RemoveAgentPageAt(ctx, store.RemoveAgentPageAtParams{SessionID: session.ID, Address: address}); err != nil {
			return fmt.Errorf("remove an older page: %w", err)
		}
		for _, id := range older {
			if err := queries.UnlinkLostAgentAttachment(ctx, id); err != nil {
				return fmt.Errorf("let go of an older page: %w", err)
			}
		}
		page, err = s.keepPage(ctx, queries, session.ID, content, pageTitle("", title, address), address, isMarkdown)
		return err
	})
	if err != nil {
		return page, err
	}
	s.discardLoose(ctx, older)
	return page, nil
}

func findPage(ctx context.Context, queries *store.Queries, sessionID uuid.UUID, address string) (keptPage, error) {
	row, err := queries.FindAgentPage(ctx, store.FindAgentPageParams{SessionID: sessionID, Address: address})
	if errors.Is(err, pgx.ErrNoRows) {
		return keptPage{}, errUnknownPage
	}
	if err != nil {
		return keptPage{}, fmt.Errorf("find a page: %w", err)
	}
	return keptPage{AgentPage: row.AgentPage, content: row.AgentAttachment}, nil
}

func (s *Service) keptAt(ctx context.Context, sessionID uuid.UUID, address string, left store.AgentArtifact) (keptPage, error) {
	kept, err := findPage(ctx, s.queries, sessionID, address)
	if errors.Is(err, errUnknownPage) && left.ContentID != nil {
		return s.readPage(ctx, *left.ContentID)
	}
	return kept, err
}

func (s *Service) pageWith(ctx context.Context, input *PagePathInput) (keptPage, error) {
	id, err := uuid.Parse(input.PageID)
	if err != nil {
		return keptPage{}, errUnknownPage
	}
	return s.readPage(ctx, id)
}

func (s *Service) readPage(ctx context.Context, id uuid.UUID) (keptPage, error) {
	row, err := s.queries.GetAgentPage(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return keptPage{}, errUnknownPage
	}
	if err != nil {
		return keptPage{}, fmt.Errorf("read a page: %w", err)
	}
	return keptPage{AgentPage: row.AgentPage, content: row.AgentAttachment}, nil
}

func unescaped(address string) string {
	written, err := url.PathUnescape(address)
	if err != nil {
		return address
	}
	return storable(written)
}

func withoutPart(address string) string {
	name, _, _ := strings.Cut(unescaped(address), "#")
	return name
}

func pageTitle(given, found, address string) string {
	name := path.Base(strings.ReplaceAll(withoutPart(address), `\`, "/"))
	for _, title := range []string{given, found, strings.TrimSuffix(name, path.Ext(name))} {
		if title = shorten.Line(title, pageTitleLimit); title != "" {
			return title
		}
	}
	return untitledPage
}
