package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type handlerFunc = func(http.Handler) http.Handler

func nameRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		id := uuid.NewString()
		response.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(request.Context(), middleware.RequestIDKey, id)
		next.ServeHTTP(response, request.WithContext(ctx))
	})
}

func recoverPanics(logger *slog.Logger) handlerFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					return
				}
				if err, isError := recovered.(error); isError && errors.Is(err, http.ErrAbortHandler) {
					panic(recovered)
				}
				logger.Error("panic", "error", recovered, "stack", string(debug.Stack()))
				httperror.WriteFor(response, request, http.StatusInternalServerError, "something went wrong")
			}()
			next.ServeHTTP(response, request)
		})
	}
}

func checkHost(allowed []string) handlerFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			if !slices.Contains(allowed, hostName(request.Host)) {
				httperror.WriteFor(response, request, http.StatusMisdirectedRequest, "this host name is not served here")
				return
			}
			next.ServeHTTP(response, request)
		})
	}
}

func checkOrigin(allowed []string) handlerFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			origin := request.Header.Get("Origin")
			if origin == "" || sameOrigin(origin, request.Host) {
				next.ServeHTTP(response, request)
				return
			}
			response.Header().Add("Vary", "Origin")
			if !slices.Contains(allowed, origin) {
				httperror.WriteFor(response, request, http.StatusForbidden, "this origin is not allowed")
				return
			}
			header := response.Header()
			header.Set("Access-Control-Allow-Origin", origin)
			header.Set("Access-Control-Expose-Headers", "Location, ETag, Upload-Offset, Upload-Status, Content-Range, Content-Disposition")
			if request.Method == http.MethodOptions && request.Header.Get("Access-Control-Request-Method") != "" {
				header.Set("Access-Control-Allow-Methods", "GET, HEAD, POST, PUT, PATCH, DELETE")
				header.Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key, Range, If-Range, Upload-Offset")
				header.Set("Access-Control-Max-Age", "600")
				response.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(response, request)
		})
	}
}

func authenticate(resolver identity.Resolver, policy identity.Policy, logger *slog.Logger) handlerFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			caller, err := resolver.Resolve(request.Context(), request.RemoteAddr)
			if errors.Is(err, identity.ErrUnknownPeer) {
				httperror.WriteFor(response, request, http.StatusUnauthorized, "the caller is not on this tailnet")
				return
			}
			if err != nil {
				if request.Context().Err() == nil {
					logger.Error("identify a caller", "error", err)
				}
				httperror.WriteFor(response, request, http.StatusServiceUnavailable, "the caller could not be identified")
				return
			}
			rememberVisitor(request.Context(), caller)
			if !policy.Allows(caller) {
				httperror.WriteFor(response, request, http.StatusForbidden, "this account may not use the hub")
				return
			}
			next.ServeHTTP(response, request.WithContext(identity.WithCaller(request.Context(), caller)))
		})
	}
}

func letIn(enter func(ctx context.Context, deviceID string) (context.Context, func(), bool)) handlerFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			caller, found := identity.FromContext(request.Context())
			if !found || enter == nil {
				next.ServeHTTP(response, request)
				return
			}
			visiting, leave, isOpen := enter(request.Context(), caller.DeviceID)
			if !isOpen {
				reader := wording.Nearest(request.Header.Get("Accept-Language"))
				detail := httperror.BeginLarge(wording.Known(core.AccessTaken).In(reader))
				httperror.WriteAs(response, core.ProblemType(core.NoAccess), http.StatusForbidden, detail)
				return
			}
			defer leave()
			next.ServeHTTP(response, request.WithContext(visiting))
		})
	}
}

func noteCallers(note func(deviceID string)) handlerFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			if caller, found := identity.FromContext(request.Context()); found && note != nil {
				note(caller.DeviceID)
			}
			next.ServeHTTP(response, request)
		})
	}
}

func keepNothing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(response, request)
	})
}

func noteLanguage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if wanted := request.Header.Get("Accept-Language"); wanted != "" {
			request = request.WithContext(wording.ForReader(request.Context(), wording.Nearest(wanted)))
		}
		next.ServeHTTP(response, request)
	})
}

func hostName(host string) string {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	return strings.ToLower(strings.Trim(host, "[]"))
}

func sameOrigin(origin, host string) bool {
	parsed, err := url.Parse(origin)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && strings.EqualFold(parsed.Host, host)
}
