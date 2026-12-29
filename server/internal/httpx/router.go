package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	BasePath         = "/api/v1"
	compressionLevel = 5
)

type Options struct {
	Version        string
	Logger         *slog.Logger
	Resolver       identity.Resolver
	Policy         identity.Policy
	AllowedOrigins []string
	AllowedHosts   []string
	Events         http.Handler
	Health         func(chi.Router)
	Web            http.Handler
	Modules        []core.Module
	Heard          func(deviceID string)
	Enter          func(ctx context.Context, deviceID string) (visiting context.Context, leave func(), isOpen bool)
}

func NewRouter(options Options) (http.Handler, huma.API) {
	router := chi.NewRouter()
	router.Use(limitBodies, nameRequests, logRequests(options.Logger), recoverPanics(options.Logger))
	if options.Health != nil {
		router.Group(options.Health)
	}

	var api huma.API
	router.Group(func(guarded chi.Router) {
		guarded.Use(
			checkHost(options.AllowedHosts),
			checkOrigin(options.AllowedOrigins),
			authenticate(options.Resolver, options.Policy, options.Logger),
			letIn(options.Enter),
			noteCallers(options.Heard),
		)
		guarded.Route(BasePath, func(versioned chi.Router) {
			versioned.Use(keepNothing, middleware.Compress(compressionLevel, "application/json", "application/problem+json"), noteLanguage)
			api = humachi.New(versioned, apiConfig(options.Version, options.Logger))
			if options.Events != nil {
				versioned.Method(http.MethodGet, "/events", options.Events)
			}
			for _, module := range options.Modules {
				module.Register(api, versioned)
			}
			versioned.NotFound(notFound)
			versioned.MethodNotAllowed(methodNotAllowed)
		})
		if options.Web != nil {
			guarded.Method(http.MethodGet, "/*", options.Web)
		}
	})
	return router, api
}

func apiConfig(version string, logger *slog.Logger) huma.Config {
	config := huma.DefaultConfig("tsynapse", version)
	config.Info.Description = "The tsynapse hub. The caller is identified by Tailscale, so requests carry no token."
	config.Servers = []*huma.Server{{URL: BasePath}}
	config.CreateHooks = nil
	config.Transformers = []huma.Transformer{
		concealCauses(logger), concealSecrets, nameWhatIsUnknown, inTheLanguageOfTheReader, ourWordsInTheLanguageOfTheReader, beginLarge,
	}
	config.RejectUnknownQueryParameters = true
	return config
}

func notFound(response http.ResponseWriter, request *http.Request) {
	httperror.WriteAs(response, core.ProblemType(unknownRoute), http.StatusNotFound, "no route for "+request.Method+" "+request.URL.Path)
}

func methodNotAllowed(response http.ResponseWriter, request *http.Request) {
	httperror.WriteFor(response, request, http.StatusMethodNotAllowed, request.Method+" is not allowed here")
}

func NewServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
}
