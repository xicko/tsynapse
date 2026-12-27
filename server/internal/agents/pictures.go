package agents

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	kindPicture = "picture"

	picturesInTurn    = 20
	picturesOfSession = 100 << 20
	pictureTextLimit  = 300
)

const (
	errPictureRefused  = crewRefusalError("The hub cannot show this picture. It takes PNG, JPEG, GIF and WebP with at most 8,000 pixels on a side.")
	errManyPictures    = crewRefusalError("You have shown 20 pictures in this turn, and more would bury the chat. Say the rest in text.")
	errTooManyPictures = crewRefusalError("This session has shown 100 MB of pictures, and the hub keeps no more. Say it in text.")
	errPictureLost     = crewRefusalError("The hub did not get this picture. Show it again.")
)

func (s *Service) showPicture(ctx context.Context, asking seat, shown nodelink.AgentPictureShown) (string, error) {
	if asking.session.ApprovalPolicy == readOnlyPolicy {
		return "", errOnlyReading
	}
	picture, err := s.arrivedFrom(ctx, asking.session.NodeID, shown.AttachmentID)
	if errors.Is(err, errUnknownAttachment) {
		return "", errPictureLost
	}
	if err != nil {
		return "", err
	}
	if !isPicture(picture.MediaType) {
		return "", errPictureRefused
	}
	text := shorten.Line(shown.Text, pictureTextLimit)
	if text == "" {
		text = shorten.Line(picture.Name, pictureTextLimit)
	}
	event := store.CreateAgentEventsParams{Kind: kindPicture, Body: text, Attachments: []uuid.UUID{picture.ID}}
	left := withContent(artifact{kind: artifactPicture, title: text}, picture)
	err = s.showInChat(ctx, asking, event, left, func(ctx context.Context, made *change) error {
		used, err := made.queries.MeasureShownPictures(ctx, made.session.ID)
		switch {
		case err != nil:
			return fmt.Errorf("measure the pictures of a session: %w", err)
		case used.ThisTurn >= picturesInTurn:
			return errManyPictures
		case used.SizeBytes+picture.SizeBytes > picturesOfSession:
			return errTooManyPictures
		}
		return s.attach(ctx, made.queries, made.session.ID, event.Attachments)
	})
	if err != nil {
		return "", err
	}
	return "The owner sees the picture in the chat.", nil
}
