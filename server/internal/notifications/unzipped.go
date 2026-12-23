package notifications

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

type request = huma.Context

type unzippedRequest struct {
	request
	body io.Reader
}

func (r unzippedRequest) BodyReader() io.Reader {
	return r.body
}

func unzipped(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		switch strings.ToLower(ctx.Header("Content-Encoding")) {
		case "", "identity":
			next(ctx)
		case "gzip":
			body, err := gzip.NewReader(ctx.BodyReader())
			if err != nil {
				_ = huma.WriteErr(api, ctx, http.StatusBadRequest, "the body is not valid gzip")
				return
			}
			next(unzippedRequest{request: ctx, body: body})
		default:
			_ = huma.WriteErr(api, ctx, http.StatusUnsupportedMediaType, "a body may only be compressed with gzip")
		}
	}
}
