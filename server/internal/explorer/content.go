package explorer

import (
	"bytes"
	"context"
	"net/http"
	"regexp"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/deadline"
	"github.com/xicko/tsynapse/server/internal/fileanswer"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	thumbnailType  = "image/jpeg"
	largestDrawing = 256 << 10
	keptForAWeek   = "private, max-age=604800, immutable"
	askEachTime    = "private, no-cache"
)

var (
	errNoView      = core.Problem(http.StatusUnsupportedMediaType, "explorer:no-view", "This file cannot be shown here. It can be downloaded")
	errNoThumbnail = core.Problem(http.StatusNotFound, "explorer:no-thumbnail", "This file has no small picture")
	errChanged     = core.Problem(http.StatusConflict, kindOf(nodelink.CodeExplorerStale), "The file changed meanwhile. Open it again")

	versions = regexp.MustCompile(`^[0-9A-Za-z_-]{1,64}$`)
)

type ContentInput struct {
	SpotInput

	View        bool   `query:"view" doc:"To look at it: a picture, a video, a sound, a PDF or a text. Without it the file is a download"`
	Range       string `header:"Range"`
	IfRange     string `header:"If-Range"`
	IfNoneMatch string `header:"If-None-Match"`
}

type ThumbnailInput struct {
	SpotInput

	Version string `query:"version" maxLength:"64" doc:"Any word that changes with the file, such as its changedAt. With it a browser keeps the picture for a week"`
}

type ThumbnailOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Options      string `header:"X-Content-Type-Options"`
	Body         []byte
}

func (s *Service) content(ctx context.Context, input *ContentInput) (*huma.StreamResponse, error) {
	spot, err := input.spot()
	if err != nil {
		return nil, err
	}
	var opened nodelink.ExplorerOpened
	if err := s.ask(ctx, input.DeviceID, nodelink.MethodExplorerOpen, spot, &opened); err != nil {
		return nil, err
	}
	if !versions.MatchString(opened.Version) || opened.SizeBytes < 0 {
		return nil, core.Problem(http.StatusBadGateway, kindOf(nodelink.CodeExplorerFailed), "The hub could not read the answer of the device")
	}
	if err := s.needPhoneToOpen(ctx, input.DeviceID, opened.IsPrivate); err != nil {
		return nil, err
	}
	etag := `"` + opened.Version + `"`
	header := fileanswer.ToSave(opened.Name)
	if input.View {
		viewType, err := fileanswer.ViewType(opened.Name, bytes.NewReader(opened.Start))
		if err != nil {
			return nil, err
		}
		if viewType == fileanswer.NoView {
			return nil, errNoView
		}
		if input.IfNoneMatch == etag {
			return fileanswer.Unchanged(etag), nil
		}
		header = fileanswer.ToShow(opened.Name, viewType)
	}
	part, err := fileanswer.PartOf(fileanswer.Asked{Range: input.Range, IfRange: input.IfRange, ETag: etag}, opened.SizeBytes)
	if err != nil {
		return nil, err
	}
	if part.Length == 0 {
		return &huma.StreamResponse{Body: func(response huma.Context) { part.Begin(response, header) }}, nil
	}
	return s.pass(ctx, input.DeviceID, nodelink.ExplorerRead{ExplorerSpot: spot, Version: opened.Version, Offset: part.Start, Length: part.Length}, func(response huma.Context) { part.Begin(response, header) })
}

func (s *Service) pass(ctx context.Context, deviceID string, wanted nodelink.ExplorerRead, begin func(response huma.Context)) (*huma.StreamResponse, error) {
	ticket, coming, err := s.tickets.issue(deviceID, wanted.Length)
	if err != nil {
		return nil, err
	}
	wanted.Ticket = ticket
	if err := s.ask(ctx, deviceID, nodelink.MethodExplorerRead, wanted, nil); err != nil {
		coming.finish()
		if core.HasProblem(err, kindOf(nodelink.CodeExplorerStale)) {
			return nil, errChanged
		}
		return nil, err
	}
	content, err := coming.wait(ctx)
	if err != nil {
		coming.finish()
		return nil, err
	}
	return &huma.StreamResponse{Body: func(response huma.Context) {
		defer coming.finish()
		begin(response)
		if err := deadline.Send(response.Context(), response, content, wanted.Length, quietFor); err != nil {
			s.dependencies.Logger.Debug("a file of a device was not read to its end", "device", deviceID, "error", err)
		}
	}}, nil
}

func (s *Service) thumbnail(ctx context.Context, input *ThumbnailInput) (*ThumbnailOutput, error) {
	spot, err := input.spot()
	if err != nil {
		return nil, err
	}
	var drawn nodelink.ExplorerThumbnail
	if err := s.askFor(ctx, picturePatience, input.DeviceID, nodelink.MethodExplorerThumbnail, spot, &drawn); err != nil {
		return nil, err
	}
	if err := s.needPhoneToOpen(ctx, input.DeviceID, drawn.IsPrivate); err != nil {
		return nil, err
	}
	if len(drawn.JPEG) > largestDrawing || !bytes.HasPrefix(drawn.JPEG, []byte{0xFF, 0xD8, 0xFF}) {
		return nil, errNoThumbnail
	}
	caching := askEachTime
	if input.Version != "" {
		caching = keptForAWeek
	}
	return &ThumbnailOutput{ContentType: thumbnailType, CacheControl: caching, Options: "nosniff", Body: drawn.JPEG}, nil
}
