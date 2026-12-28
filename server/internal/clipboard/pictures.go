package clipboard

import (
	"bytes"
	"context"
	"crypto/sha256"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/deadline"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/picture"
)

const (
	pictureKeptFor     = time.Hour
	picturesOffProblem = "clipboard-pictures-off"
	thumbnailType      = "image/jpeg"
	sendingPatience    = 30 * time.Second
)

var (
	pictureTypes = []string{"image/png", "image/jpeg"}

	errPicturesOff = core.Problem(http.StatusConflict, picturesOffProblem, "Pictures are not shared. Turn them on in the app, under Copied.")
	errNotAPicture = huma.Error422UnprocessableEntity("only a PNG or JPEG picture of up to 40 million pixels can be shared. Send any other one as a file")
	errNoThumbnail = huma.Error404NotFound("this picture cannot be made smaller")
)

type ClipPicture struct {
	MediaType string `json:"mediaType" enum:"image/png,image/jpeg"`
	SizeBytes int64  `json:"sizeBytes"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

type SharePictureInput struct {
	picture.Upload
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one picture. The same request sent again with it answers with that clip instead of sharing it once more"`
}

type GetPictureInput struct {
	PathInput
	Copying bool `query:"copying" doc:"It goes into the clipboard of the caller's device. A program there may share it again, encoded in another way, and what looks the same is not a new picture"`
}

type copiedPicture struct {
	ClipPicture
	content   []byte
	sum       [sha256.Size]byte
	thumbnail func() ([]byte, error)
}

func (s *Service) registerPictures(api huma.API) {
	sharing := core.Operation("share-clip-picture", http.MethodPost, "/clips/pictures", tag, "Share a copied picture with the caller's other devices", http.StatusCreated)
	sharing.Description = "PNG or JPEG, at most 10 MB. The hub keeps the last 5 in memory, for an hour."
	sharing.RequestBody = &huma.RequestBody{Required: true, Content: picture.Content(picture.BinaryType)}
	huma.Register(api, sharing, s.createPicture)

	reading := core.Operation("get-clip-picture", http.MethodGet, "/clips/{clipId}/picture", tag, "Get a copied picture", http.StatusOK)
	reading.Responses = map[string]*huma.Response{"200": {Description: "The whole picture", Content: picture.Content(pictureTypes...)}}
	huma.Register(api, reading, s.getPicture)

	shrinking := core.Operation("get-clip-thumbnail", http.MethodGet, "/clips/{clipId}/thumbnail", tag, "Get a copied picture with at most 320 pixels on each side", http.StatusOK)
	shrinking.Responses = map[string]*huma.Response{"200": {Description: "The small picture", Content: picture.Content(thumbnailType)}}
	huma.Register(api, shrinking, s.getThumbnail)
}

func (s *Service) createPicture(ctx context.Context, input *SharePictureInput) (*created, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	emptied := s.shelf.timesEmptied()
	allowed, err := s.allowed(ctx)
	if err != nil {
		return nil, err
	}
	if err := allowed.pictures(); err != nil {
		return nil, err
	}
	content, leave, err := s.door.Take(ctx, input.Upload)
	if err != nil {
		return nil, err
	}
	defer leave()
	copied, err := s.read(content)
	if err != nil {
		return nil, err
	}
	kept, isNew, err := s.add(ctx, owner, clip{picture: copied, key: input.IdempotencyKey, cameFrom: s.originOf(owner, copied)}, pictureKeptFor, emptied)
	if err != nil {
		return nil, err
	}
	if isNew && allowed.byThemselves {
		s.tellPhones(ctx, owner)
	}
	shown := toClip(kept)
	return &created{CacheControl: neverStored, Location: httpx.BasePath + "/clips/" + shown.ID, Body: shown}, nil
}

func (s *Service) originOf(caller identity.Caller, copied *copiedPicture) uuid.UUID {
	for _, one := range s.shelf.takenBy(caller, echo, s.now()) {
		if copied.looksLike(one.picture) {
			return one.id
		}
	}
	return uuid.Nil
}

func (p ClipPicture) isAsLargeAs(other ClipPicture) bool {
	isTurned := p.Width == other.Height && p.Height == other.Width
	return isTurned || p.Width == other.Width && p.Height == other.Height
}

func (p *copiedPicture) looksLike(other *copiedPicture) bool {
	if !p.isAsLargeAs(other.ClipPicture) {
		return false
	}
	mine, err := p.thumbnail()
	if err != nil {
		return false
	}
	theirs, err := other.thumbnail()
	return err == nil && picture.LookAlike(mine, theirs)
}

func (s *Service) read(content []byte) (*copiedPicture, error) {
	mediaType := http.DetectContentType(content)
	if !slices.Contains(pictureTypes, mediaType) {
		return nil, errNotAPicture
	}
	measured, err := picture.Measure(bytes.NewReader(content), mediaType)
	if err != nil {
		return nil, errNotAPicture
	}
	content = slices.Clip(content)
	return &copiedPicture{
		ClipPicture: ClipPicture{MediaType: mediaType, SizeBytes: int64(len(content)), Width: measured.Width, Height: measured.Height},
		content:     content,
		sum:         sha256.Sum256(content),
		thumbnail: sync.OnceValues(func() ([]byte, error) {
			s.drawing.Lock()
			defer s.drawing.Unlock()
			return picture.Shrink(bytes.NewReader(content), int64(len(content)), mediaType)
		}),
	}, nil
}

func (s *Service) getPicture(ctx context.Context, input *GetPictureInput) (*huma.StreamResponse, error) {
	owner, found, err := s.findPicture(ctx, &input.PathInput)
	if err != nil {
		return nil, err
	}
	if input.Copying {
		s.shelf.noteTaken(owner, found.id, s.now())
	}
	return s.show(found.picture.content, found.picture.MediaType), nil
}

func (s *Service) getThumbnail(ctx context.Context, input *PathInput) (*huma.StreamResponse, error) {
	_, found, err := s.findPicture(ctx, input)
	if err != nil {
		return nil, err
	}
	small, err := found.picture.thumbnail()
	if err != nil {
		return nil, errNoThumbnail
	}
	return s.show(small, thumbnailType), nil
}

func (s *Service) findPicture(ctx context.Context, input *PathInput) (owner identity.Caller, found clip, err error) {
	owner, err = ownerOf(ctx)
	if err != nil {
		return owner, clip{}, err
	}
	if _, err := s.allowed(ctx); err != nil {
		return owner, clip{}, err
	}
	found, err = s.findClip(owner, input)
	if err == nil && found.picture == nil {
		err = errGone()
	}
	return owner, found, err
}

func (s *Service) show(content []byte, mediaType string) *huma.StreamResponse {
	return &huma.StreamResponse{Body: func(response huma.Context) {
		response.SetHeader("Cache-Control", neverStored)
		response.SetHeader("Content-Length", strconv.Itoa(len(content)))
		response.SetHeader("Content-Type", mediaType)
		response.SetHeader("X-Content-Type-Options", "nosniff")
		response.SetStatus(http.StatusOK)
		if err := deadline.Send(response.Context(), response, bytes.NewReader(content), int64(len(content)), sendingPatience); err != nil {
			s.logger.Debug("a copied picture was not sent to its end", "error", err)
		}
	}}
}
