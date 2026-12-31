package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	slowRequest     = 2 * time.Second
	largeTransfer   = 1 << 20
	longestAppName  = 60
	livenessPath    = "/livez"
	readinessPath   = "/readyz"
	mapTiles        = BasePath + "/map/tiles/"
	statusOfASocket = 0
	statusOfALeaver = 499
)

type visitor struct {
	caller identity.Caller
}

type visitorKey struct{}

func rememberVisitor(ctx context.Context, caller identity.Caller) {
	if known, found := ctx.Value(visitorKey{}).(*visitor); found {
		known.caller = caller
	}
}

func logRequests(logger *slog.Logger) handlerFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			started := time.Now()
			known := &visitor{}
			ctx := context.WithValue(request.Context(), visitorKey{}, known)
			wrapped := middleware.NewWrapResponseWriter(response, request.ProtoMajor)
			next.ServeHTTP(wrapped, request.WithContext(ctx))
			took := clock.AwakeSince(started)
			if (isHealthCheck(request) || isMap(request)) && wrapped.Status() < http.StatusBadRequest {
				return
			}
			level := slog.LevelInfo
			if took > slowRequest && !isTransfer(request, wrapped) {
				level = slog.LevelWarn
			}
			fields := []any{
				"id", middleware.GetReqID(request.Context()),
				"method", request.Method,
				"path", loggedPath(request),
				"status", statusFor(request, wrapped),
				"bytes", wrapped.BytesWritten(),
				"duration", took,
				"app", shorten.Bytes(request.UserAgent(), longestAppName),
			}
			if known.caller.DeviceID != "" {
				fields = append(fields, "device", known.caller.DeviceID, "name", known.caller.DeviceName)
			} else {
				fields = append(fields, "address", addressOf(request.RemoteAddr))
			}
			logger.Log(ctx, level, "request", fields...)
		})
	}
}

func statusFor(request *http.Request, response middleware.WrapResponseWriter) int {
	if response.Status() >= http.StatusInternalServerError && errors.Is(request.Context().Err(), context.Canceled) {
		return statusOfALeaver
	}
	return response.Status()
}

func isHealthCheck(request *http.Request) bool {
	return request.URL.Path == livenessPath || request.URL.Path == readinessPath
}

func isMap(request *http.Request) bool {
	return strings.HasPrefix(request.URL.Path, mapTiles)
}

func loggedPath(request *http.Request) string {
	if isMap(request) {
		return mapTiles
	}
	return request.URL.Path
}

func isTransfer(request *http.Request, response middleware.WrapResponseWriter) bool {
	status := response.Status()
	return status == http.StatusSwitchingProtocols || status == statusOfASocket ||
		request.ContentLength > largeTransfer || response.BytesWritten() > largeTransfer
}

func addressOf(remote string) string {
	if host, _, err := net.SplitHostPort(remote); err == nil {
		return host
	}
	return remote
}
