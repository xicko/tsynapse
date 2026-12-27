package picture

import (
	"context"
	"fmt"
	"io"
	"mime"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/sync/semaphore"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	BinaryType = "application/octet-stream"
	AtOnce     = 3

	turnWait = 20 * time.Second
	arrival  = 30 * time.Second
)

var (
	errWrongType = huma.Error415UnsupportedMediaType(fmt.Sprintf("send the picture as %s", BinaryType))
	errLarge     = huma.Error413RequestEntityTooLarge("a picture may have at most 10 MB")
	errNone      = huma.Error422UnprocessableEntity("there is no picture")
	errMany      = huma.Error503ServiceUnavailable("other pictures are still on their way. Try again in a moment")
	errBroken    = huma.Error400BadRequest("the picture did not arrive")
)

type Upload struct {
	request huma.Context
}

func (u *Upload) Resolve(request huma.Context) []error {
	u.request = request
	if mediaType, _, err := mime.ParseMediaType(request.Header("Content-Type")); err != nil || mediaType != BinaryType {
		return []error{errWrongType}
	}
	return nil
}

func read(request huma.Context) ([]byte, error) {
	_ = request.SetReadDeadline(time.Now().Add(arrival))
	content, err := io.ReadAll(io.LimitReader(request.BodyReader(), nodelink.PictureLimit+1))
	switch {
	case err != nil:
		return nil, errBroken
	case len(content) == 0:
		return nil, errNone
	case len(content) > nodelink.PictureLimit:
		return nil, errLarge
	}
	return content, nil
}

func Content(mediaTypes ...string) map[string]*huma.MediaType {
	described := map[string]*huma.MediaType{}
	for _, mediaType := range mediaTypes {
		described[mediaType] = &huma.MediaType{Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}
	}
	return described
}

type Door struct {
	turns *semaphore.Weighted
}

func NewDoor() Door {
	return Door{turns: semaphore.NewWeighted(AtOnce)}
}

func (d Door) Take(ctx context.Context, upload Upload) (content []byte, leave func(), err error) {
	if !d.enter(ctx) {
		return nil, nil, errMany
	}
	content, err = read(upload.request)
	if err != nil {
		d.leave()
		return nil, nil, err
	}
	return content, d.leave, nil
}

func (d Door) enter(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, turnWait)
	defer cancel()
	return d.turns.Acquire(ctx, 1) == nil
}

func (d Door) leave() {
	d.turns.Release(1)
}
