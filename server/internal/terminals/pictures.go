package terminals

import (
	"bytes"
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/picture"
)

const pictureTimeout = 2 * time.Minute

var (
	errOnlyComputers = huma.Error422UnprocessableEntity("a picture can only be pasted into a terminal of a computer, not of a phone")
	errNodeTooOld    = huma.Error503ServiceUnavailable("the tsyn on this computer is too old to take a picture. Update it")
)

type PastePictureInput struct {
	TerminalID string `path:"terminalId" format:"uuid"`
	picture.Upload
}

type PastedPicture struct {
	Text string `json:"text" doc:"The path of the picture on that computer, quoted for its shell, to paste into the terminal"`
}

func pictureOperation() huma.Operation {
	operation := core.Operation("paste-terminal-picture", http.MethodPost, "/terminals/{terminalId}/pictures", tag, "Send a picture to the computer of a terminal", http.StatusCreated)
	operation.Description = "PNG, JPEG, GIF or WebP, at most 10 MB. The hub keeps nothing of it. The computer deletes it after a day."
	operation.RequestBody = &huma.RequestBody{Required: true, Content: picture.Content(picture.BinaryType)}
	return operation
}

func (s *Service) pastePicture(ctx context.Context, input *PastePictureInput) (*core.Output[PastedPicture], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	target, err := s.find(ctx, owner, input.TerminalID)
	if err != nil {
		return nil, err
	}
	about := target.describe()
	if about.DeviceID != "" {
		return nil, errOnlyComputers
	}
	content, leave, err := s.pictures.Take(ctx, input.Upload)
	if err != nil {
		return nil, err
	}
	defer leave()
	ctx, cancel := context.WithTimeout(ctx, pictureTimeout)
	defer cancel()
	kept, err := s.passOn(ctx, about.NodeID, content)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errNodeTooOld
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	return &core.Output[PastedPicture]{Body: PastedPicture{Text: kept.Text}}, nil
}

func (s *Service) passOn(ctx context.Context, nodeID string, content []byte) (kept nodelink.TerminalPictureKept, err error) {
	stream, err := s.dependencies.Nodes.Open(ctx, nodeID, nodelink.MethodTerminalPicture, struct{}{})
	if err != nil {
		return kept, err
	}
	defer stream.Close()
	if err := nodelink.SendBuild(ctx, stream, bytes.NewReader(content), int64(len(content))); err != nil {
		return kept, err
	}
	return kept, stream.Result(ctx, &kept)
}
