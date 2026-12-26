package terminals

import (
	"bytes"
	"context"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	picturesAtOnce = 3
	pictureWait    = 20 * time.Second
	pictureArrival = 30 * time.Second
	pictureTimeout = 2 * time.Minute
	binaryType     = "application/octet-stream"
)

var (
	errWrongType     = huma.Error415UnsupportedMediaType("send the picture as " + binaryType)
	errPictureLarge  = huma.Error413RequestEntityTooLarge("a picture may have at most 10 MB")
	errNoPicture     = huma.Error422UnprocessableEntity("there is no picture")
	errOnlyComputers = huma.Error422UnprocessableEntity("a picture can only be pasted into a terminal of a computer, not of a phone")
	errManyPictures  = huma.Error503ServiceUnavailable("other pictures are still on their way. Try again in a moment")
	errNodeTooOld    = huma.Error503ServiceUnavailable("the tsyn on this computer is too old to take a picture. Update it")
)

type PastePictureInput struct {
	TerminalID string `path:"terminalId" format:"uuid"`
	request    huma.Context
}

func (i *PastePictureInput) Resolve(ctx huma.Context) []error {
	i.request = ctx
	if mediaType, _, err := mime.ParseMediaType(ctx.Header("Content-Type")); err != nil || mediaType != binaryType {
		return []error{errWrongType}
	}
	return nil
}

type PastedPicture struct {
	Text string `json:"text" doc:"The path of the picture on that computer, quoted for its shell, to paste into the terminal"`
}

func pictureOperation() huma.Operation {
	operation := core.Operation("paste-terminal-picture", http.MethodPost, "/terminals/{terminalId}/pictures", tag, "Send a picture to the computer of a terminal", http.StatusCreated)
	operation.Description = "PNG, JPEG, GIF or WebP, at most 10 MB. The hub keeps nothing of it. The computer deletes it after a day."
	operation.RequestBody = &huma.RequestBody{Required: true, Content: map[string]*huma.MediaType{
		binaryType: {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}},
	}}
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
	if !s.takesPicture(ctx) {
		return nil, errManyPictures
	}
	defer s.pictures.Release(1)
	_ = input.request.SetReadDeadline(time.Now().Add(pictureArrival))
	content, err := io.ReadAll(io.LimitReader(input.request.BodyReader(), nodelink.PictureLimit+1))
	switch {
	case err != nil:
		return nil, huma.Error400BadRequest("the picture did not arrive")
	case len(content) == 0:
		return nil, errNoPicture
	case len(content) > nodelink.PictureLimit:
		return nil, errPictureLarge
	}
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

func (s *Service) takesPicture(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, pictureWait)
	defer cancel()
	return s.pictures.Acquire(ctx, 1) == nil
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
