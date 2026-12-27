package clipboard

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	tag         = "clipboard"
	neverStored = "no-store"
	longestText = 100 << 10
	bodyLimit   = 1 << 20
)

type Clip struct {
	ID         string    `json:"id" format:"uuid"`
	DeviceID   string    `json:"deviceId" doc:"Where it was copied"`
	DeviceName string    `json:"deviceName"`
	Text       string    `json:"text" doc:"Empty for a picture"`
	Sensitive  bool      `json:"sensitive,omitempty" doc:"It looks like a password or a code, and somebody sent it on purpose. An app hides it until it is asked, and marks it so when it puts it into a clipboard"`
	CopiedAt   time.Time `json:"copiedAt"`
	ExpiresAt  time.Time `json:"expiresAt" doc:"When the hub forgets it"`

	Picture *ClipPicture `json:"picture,omitempty" doc:"What it is, when it is no text"`
}

type KindInput struct {
	Pictures bool `query:"pictures" doc:"Pictures, too. Without this only texts are found, because an older app knows nothing else"`
}

type ListInput struct {
	core.PageInput
	KindInput
	Search string `query:"search" maxLength:"100" doc:"Only what contains this. It never finds something sensitive"`
}

type ShareInput struct {
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one text. The same request sent again with it answers with that clip instead of sharing it once more"`
	Body           struct {
		Text      string `json:"text" minLength:"1" maxLength:"102400" doc:"At most 100 KB"`
		Sensitive bool   `json:"sensitive,omitempty" doc:"Share it although it looks like a password or a code. It is forgotten after 10 minutes"`
	}
}

func (i *ShareInput) Resolve(huma.Context) []error {
	if len(i.Body.Text) > longestText {
		return []error{&huma.ErrorDetail{Location: "body.text", Message: "expected at most 100 KB"}}
	}
	if strings.TrimSpace(i.Body.Text) == "" {
		return []error{&huma.ErrorDetail{Location: "body.text", Message: "expected text that is not blank"}}
	}
	return nil
}

type PathInput struct {
	ClipID string `path:"clipId" format:"uuid"`
}

type output[T any] struct {
	CacheControl string `header:"Cache-Control"`
	Body         T
}

type created struct {
	CacheControl string `header:"Cache-Control"`
	Location     string `header:"Location"`
	Body         Clip
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-clips", http.MethodGet, "/clips", tag, "List what was copied on the caller's devices, newest first", http.StatusOK), s.list)
	newest := core.Operation("get-latest-clip", http.MethodGet, "/clips/latest", tag, "Read what was copied last", http.StatusOK)
	newest.Description = "For a device that puts it into its clipboard by itself, so it is a picture only while clipboardPicturesByThemselves is on."
	huma.Register(api, newest, s.latest)
	sharing := core.Operation("share-clip", http.MethodPost, "/clips", tag, "Share a copied text with the caller's other devices", http.StatusCreated)
	sharing.MaxBodyBytes = bodyLimit
	huma.Register(api, sharing, s.create)
	huma.Register(api, core.Operation("delete-clip", http.MethodDelete, "/clips/{clipId}", tag, "Forget one copied text", http.StatusNoContent), s.delete)
	s.registerPins(api)
	s.registerPictures(api)
	huma.Register(api, core.Operation("delete-clips", http.MethodDelete, "/clips", tag, "Forget everything that the caller copied, except what is pinned", http.StatusNoContent), s.deleteAll)
}

func (s *Service) list(ctx context.Context, input *ListInput) (*output[core.Page[Clip]], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	if _, err := s.allowed(ctx); err != nil {
		return nil, err
	}
	found := s.shelf.before(owner.Login, before, strings.TrimSpace(input.Search), input.Pictures, input.Limit+1, s.now())
	page := core.NewPage(found, input.Limit, toClip, func(one clip) uuid.UUID { return one.id })
	return &output[core.Page[Clip]]{CacheControl: neverStored, Body: page}, nil
}

func (s *Service) latest(ctx context.Context, input *KindInput) (*output[Clip], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	allowed, err := s.allowed(ctx)
	if err != nil {
		return nil, err
	}
	if err := allowed.texts(); err != nil {
		return nil, err
	}
	found, exists := s.shelf.fetchNewest(owner.Login, input.Pictures && allowed.byThemselves, s.now())
	if !exists {
		return nil, errNoClip
	}
	return &output[Clip]{CacheControl: neverStored, Body: toClip(found)}, nil
}

func (s *Service) create(ctx context.Context, input *ShareInput) (*created, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	kept, err := s.share(ctx, owner, input.Body.Text, input.IdempotencyKey, input.Body.Sensitive)
	if err != nil {
		return nil, err
	}
	shown := toClip(kept)
	return &created{CacheControl: neverStored, Location: httpx.BasePath + "/clips/" + shown.ID, Body: shown}, nil
}

func (s *Service) delete(ctx context.Context, input *PathInput) (*core.Empty, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(input.ClipID)
	if err != nil || !s.shelf.remove(owner.Login, id) {
		return nil, errGone()
	}
	s.tell()
	return nil, nil
}

func (s *Service) deleteAll(ctx context.Context, _ *core.Empty) (*core.Empty, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	if s.shelf.empty(owner.Login) {
		s.tell()
	}
	return nil, nil
}

func errGone() error {
	return huma.Error404NotFound("this text is not there any more")
}

func ownerOf(ctx context.Context) (identity.Caller, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return identity.Caller{}, huma.Error401Unauthorized("the caller is unknown")
	}
	if caller.Login == "" {
		return identity.Caller{}, huma.Error403Forbidden("a clipboard belongs to a person, and this device has no login")
	}
	return caller, nil
}

func toClip(one clip) Clip {
	shown := Clip{
		ID: one.id.String(), DeviceID: one.deviceID, DeviceName: one.deviceName, Text: one.text,
		Sensitive: one.sensitive, CopiedAt: one.copiedAt, ExpiresAt: one.expiresAt,
	}
	if one.picture != nil {
		shown.Picture = &one.picture.ClipPicture
	}
	return shown
}
