package adb

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const (
	jsonType          = "application/json"
	secretBodyLimit   = 16 << 10
	secretBodyTimeout = 5 * time.Second
)

type requestContext huma.Context

type bufferedRequest struct {
	requestContext
	body []byte
}

func (b bufferedRequest) BodyReader() io.Reader {
	return bytes.NewReader(b.body)
}

func hideRejected(api huma.API, wanted string) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		body, valid := readSecretBody(api, ctx)
		if !valid {
			_ = huma.WriteErr(api, ctx, http.StatusUnprocessableEntity, wanted)
			return
		}
		next(bufferedRequest{requestContext: ctx, body: body})
	}
}

func readSecretBody(api huma.API, ctx huma.Context) ([]byte, bool) {
	reader := ctx.BodyReader()
	if reader == nil {
		return nil, false
	}
	_ = ctx.SetReadDeadline(time.Now().Add(secretBodyTimeout))
	body, err := io.ReadAll(io.LimitReader(reader, secretBodyLimit+1))
	_ = ctx.SetReadDeadline(time.Time{})
	if err != nil || len(body) > secretBodyLimit {
		return nil, false
	}
	contentType := ctx.Header("Content-Type")
	if contentType == "" {
		contentType = jsonType
	}
	var value any
	if err := api.Unmarshal(contentType, body, &value); err != nil {
		return nil, false
	}
	schema := ctx.Operation().RequestBody.Content[jsonType].Schema
	result := &huma.ValidateResult{}
	huma.Validate(api.OpenAPI().Components.Schemas, schema, huma.NewPathBuffer(nil, 0), huma.ModeWriteToServer, value, result)
	return body, len(result.Errors) == 0
}
