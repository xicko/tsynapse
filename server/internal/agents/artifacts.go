package agents

import (
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/papers"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	artifactPage     = "page"
	artifactDocument = "document"
	artifactPicture  = "picture"
	artifactFile     = "file"

	untitledFile = "File"

	namesLimit     = 20
	spellingsLimit = 20
	hexadecimalOf  = 64
)

var (
	errUnknownArtifact = errors.New("this is no longer on the hub, or there is a newer version of it")
	errStarForFile     = errors.New("a file that was sent stays or goes by the rules of Files, so it gets no star")
)

type artifact struct {
	kind      string
	title     string
	path      string
	address   string
	seal      string
	sha256    string
	recipient string
	sizeBytes int64
	content   *store.AgentAttachment
	isWork    bool
}

func (a artifact) identity() string {
	switch {
	case a.recipient != "":
		return "file:" + a.path + " " + a.recipient
	case a.path != "":
		return "path:" + a.path
	case a.content != nil && (a.kind == artifactPicture || a.title == untitledPage):
		return "content:" + a.content.ID.String()
	default:
		return "title:" + a.title
	}
}

func kindOfPaper(name string) string {
	if papers.IsMarkdown(name) {
		return artifactDocument
	}
	return artifactPage
}

func withContent(left artifact, content store.AgentAttachment) artifact {
	left.content, left.sha256 = &content, hex.EncodeToString(content.Sha256)
	return left
}

func (c *change) leave(ctx context.Context, left artifact) error {
	identity := left.identity()
	known, err := c.queries.FindAgentArtifact(ctx, store.FindAgentArtifactParams{SessionID: c.session.ID, Identity: identity, Address: left.address})
	isKnown := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("look for something that an agent left: %w", err)
	}
	contentID := known.ContentID
	if left.content != nil {
		contentID = &left.content.ID
	}
	spellings, seal := withSpelling(known.Spellings, left.address), cmp.Or(left.seal, known.Seal)
	if isKnown && left.sha256 != "" && known.Sha256 == left.sha256 {
		address := left.address
		if left.content == nil && known.ContentID != nil && known.Address == "" {
			address = ""
		}
		err := c.queries.KnowAgentArtifact(ctx, store.KnowAgentArtifactParams{
			ID: known.ID, Identity: identity, Path: left.path, Address: address, Spellings: spellings, Seal: seal, ContentID: contentID,
		})
		if err != nil {
			return fmt.Errorf("note another name of something that an agent left: %w", err)
		}
		return nil
	}
	starredAt := known.StarredAt
	switch {
	case starredAt != nil && left.path == "":
		starredAt = nil
		if err := c.queries.SetAgentArtifactApart(ctx, known.ID); err != nil {
			return fmt.Errorf("keep what has a star beside another one with its title: %w", err)
		}
	case isKnown:
		if err := c.queries.ForgetAgentArtifact(ctx, known.ID); err != nil {
			return fmt.Errorf("replace something that an agent left: %w", err)
		}
	}
	row := store.LeaveAgentArtifactParams{
		SessionID: c.session.ID, Identity: identity, Kind: left.kind, Title: left.title, Sequence: c.session.LastSequence, LeftAt: c.now,
		Sha256: left.sha256, Address: left.address, Spellings: spellings, Path: left.path, Seal: seal, Recipient: left.recipient,
		StarredAt: starredAt, SizeBytes: left.sizeBytes,
	}
	if left.content != nil || starredAt != nil {
		row.ContentID = contentID
	}
	if left.isWork {
		row.ReviewedAt = &c.now
	}
	if err := c.queries.LeaveAgentArtifact(ctx, row); err != nil {
		return fmt.Errorf("note what an agent left: %w", err)
	}
	c.left = true
	return nil
}

func withSpelling(known []string, address string) []string {
	spellings := slices.DeleteFunc(slices.Clone(known), func(spelling string) bool { return spelling == address })
	if address != "" {
		spellings = append(spellings, address)
	}
	return append([]string{}, spellings[max(0, len(spellings)-spellingsLimit):]...)
}

func (c *change) leaveNamed(ctx context.Context, names []nodelink.AgentNamedFile) error {
	for _, named := range names[:min(len(names), namesLimit)] {
		address, place := storable(named.Address), storable(named.Path)
		if address == "" || place == "" || address != named.Address || len(address) > pathLimit || len(place) > pathLimit || len(named.Sha256) != hexadecimalOf || len(named.Seal) != hexadecimalOf {
			continue
		}
		left := artifact{
			kind: kindOfPaper(place), title: pageTitle(named.Title, "", place), path: place, address: address, seal: named.Seal, sha256: named.Sha256,
			isWork: c.session.IsWorker,
		}
		if err := c.leave(ctx, left); err != nil {
			return err
		}
	}
	return nil
}

func nameAtEnd(place string) string {
	return path.Base(strings.ReplaceAll(place, `\`, "/"))
}

func (s *Service) noteSent(ctx context.Context, session store.AgentSession, sent nodelink.DeviceSendAsk, recipient nodelink.AgentRecipient) error {
	place := storable(sent.Path)
	name := shorten.Line(nameAtEnd(place), pageTitleLimit)
	_, err := s.change(ctx, session.ID, func(ctx context.Context, made *change) error {
		return made.leave(ctx, artifact{kind: artifactFile, title: cmp.Or(name, untitledFile), path: place, recipient: shorten.Line(recipient.Name, pageTitleLimit), sizeBytes: sent.SizeBytes})
	})
	return err
}

func (s *Service) artifactAt(ctx context.Context, sessionID uuid.UUID, address string) (store.AgentArtifact, error) {
	known, err := s.queries.FindAgentArtifactAt(ctx, store.FindAgentArtifactAtParams{SessionID: sessionID, Address: address})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return known, fmt.Errorf("find what an agent named: %w", err)
	}
	return known, nil
}

func (s *Service) fillArtifact(ctx context.Context, sessionID uuid.UUID, address, place string, opened keptPage) error {
	err := s.queries.FillAgentArtifact(ctx, store.FillAgentArtifactParams{
		SessionID: sessionID, Address: address, Path: storable(place), ContentID: &opened.ID, Sha256: hex.EncodeToString(opened.content.Sha256),
	})
	if err != nil {
		return fmt.Errorf("note the page of what an agent named: %w", err)
	}
	return nil
}

func (s *Service) star(ctx context.Context, id uuid.UUID, isStarred bool) (store.AgentArtifact, error) {
	wanted := store.StarAgentArtifactParams{ID: id}
	if isStarred {
		now := s.now()
		wanted.StarredAt = &now
	}
	changed, err := s.queries.StarAgentArtifact(ctx, wanted)
	if errors.Is(err, pgx.ErrNoRows) {
		return changed, s.whyNoStar(ctx, id)
	}
	if err != nil {
		return changed, fmt.Errorf("give something that an agent left a star: %w", err)
	}
	if isStarred && changed.ContentID == nil && changed.Address != "" {
		if changed, err = s.fetchStarred(context.WithoutCancel(ctx), changed); err != nil {
			return changed, err
		}
	}
	s.tellArtifacts(changed.SessionID)
	return changed, nil
}

func (s *Service) whyNoStar(ctx context.Context, id uuid.UUID) error {
	_, err := s.queries.GetAgentArtifact(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return errUnknownArtifact
	}
	if err != nil {
		return fmt.Errorf("read what gets no star: %w", err)
	}
	return errStarForFile
}

func (s *Service) fetchStarred(ctx context.Context, starred store.AgentArtifact) (store.AgentArtifact, error) {
	session, err := s.find(ctx, starred.SessionID)
	if err != nil {
		return starred, err
	}
	if _, _, err := s.fetchPage(ctx, session, starred.Address); err != nil {
		s.logger.Info("a page with a star did not come to the hub", "session", session.ID, "error", err)
		return starred, nil
	}
	filled, err := s.queries.GetAgentArtifact(ctx, starred.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return starred, nil
	}
	if err != nil {
		return starred, fmt.Errorf("read what has a star: %w", err)
	}
	return filled, nil
}

func (s *Service) tellArtifacts(sessionID uuid.UUID) {
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
	s.events.Publish(events.AgentArtifactsUpdated, events.AgentArtifactsData{SessionID: sessionID.String()})
}

func (s *Service) artifactsOf(ctx context.Context, rows []store.AgentSession) (map[uuid.UUID]AgentArtifactCount, error) {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	counted, err := s.queries.CountAgentArtifacts(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("count what agents left: %w", err)
	}
	counts := make(map[uuid.UUID]AgentArtifactCount, len(counted))
	for _, row := range counted {
		counts[row.SessionID] = AgentArtifactCount{Count: row.AllOfThem, ToReview: row.ToReview, Starred: row.Starred}
	}
	return counts, nil
}
