package adb

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const (
	jsonType       = "application/json"
	pinBodyLimit   = 4 << 10
	pinBodyTimeout = 5 * time.Second
)

type requestContext huma.Context

type bufferedRequest struct {
	requestContext
	body []byte
}

func (b bufferedRequest) BodyReader() io.Reader {
	return bytes.NewReader(b.body)
}

func hideRejectedPIN(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		body, valid := readPINBody(api, ctx)
		if !valid {
			_ = huma.WriteErr(api, ctx, http.StatusUnprocessableEntity, "send a PIN of 4 to 64 letters or digits")
			return
		}
		next(bufferedRequest{requestContext: ctx, body: body})
	}
}

func readPINBody(api huma.API, ctx huma.Context) ([]byte, bool) {
	reader := ctx.BodyReader()
	if reader == nil {
		return nil, false
	}
	_ = ctx.SetReadDeadline(time.Now().Add(pinBodyTimeout))
	body, err := io.ReadAll(io.LimitReader(reader, pinBodyLimit+1))
	_ = ctx.SetReadDeadline(time.Time{})
	if err != nil || len(body) > pinBodyLimit {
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
