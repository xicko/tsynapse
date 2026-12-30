package hub

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/care"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/database"
	"github.com/xicko/tsynapse/server/internal/devices"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/health"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/version"
	"github.com/xicko/tsynapse/server/internal/web"
)

const shutdownTimeout = 15 * time.Second

type Hub struct {
	config   config.Hub
	database *pgxpool.Pool
	tailnet  *local.Client
	events   *events.Stream
	modules  []core.Module
	care     *care.Service
	devices  *devices.Service
	framed   func(origins []string)
	answers  atomic.Pointer[[]string]
	logger   *slog.Logger
}

func New(settings config.Hub, pool *pgxpool.Pool, logger *slog.Logger) *Hub {
	tailnet := tailnetClient(settings)
	hub := &Hub{config: settings, database: pool, tailnet: tailnet, events: events.NewStream(version.Current(), logger), logger: logger}
	built := hub.build()
	hub.modules, hub.care, hub.devices = built.all(), built.care, built.devices
	hub.framed = func(origins []string) {
		built.agents.ShowPagesIn(origins)
		built.files.ShowPagesIn(origins)
	}
	return hub
}

func tailnetClient(settings config.Hub) *local.Client {
	return &local.Client{Socket: settings.TailscaleSocket, UseSocketOnly: settings.TailscaleSocket != ""}
}

func (h *Hub) Handler(ctx context.Context) (http.Handler, huma.API, error) {
	if err := h.devices.LoadAccess(ctx); err != nil {
		return nil, nil, err
	}
	options := httpx.Options{
		Version:        version.Current(),
		Logger:         h.logger,
		AllowedOrigins: h.config.Origins(),
		AllowedHosts:   h.config.AllowedHosts,
		Events:         h.events,
		Health:         health.Routes(func(ctx context.Context) error { return h.database.Ping(ctx) }, h.logger),
		Modules:        h.modules,
		Heard:          h.devices.Heard,
		Enter:          h.devices.Enter,
	}
	if h.config.WebDir != "" {
		page := os.DirFS(h.config.WebDir)
		options.Web = web.Handler(page, h.pageBefore(page))
	}
	if h.config.Environment == config.Development {
		me := identity.Caller{Login: "dev@localhost", DisplayName: "Developer", DeviceID: "nDEVELOPER", DeviceName: "localhost"}
		options.Resolver = identity.Fixed{Caller: me}
		options.Policy = identity.Policy{Logins: []string{me.Login}}
		options.AllowedHosts = append(options.AllowedHosts, "127.0.0.1", "localhost")
	} else {
		options.Resolver = identity.NewTailscale(h.tailnet)
		options.Policy = identity.Policy{Logins: h.config.AllowedLogins, Tags: h.config.AllowedTags}
		names, err := h.ownNames(ctx)
		if err != nil {
			return nil, nil, err
		}
		options.AllowedHosts = append(options.AllowedHosts, names...)
		origins := ownOrigins(names, h.config.Listen)
		options.AllowedOrigins = append(options.AllowedOrigins, origins...)
		h.framed(origins)
	}
	handler, api := httpx.NewRouter(options)
	return handler, api, nil
}

func (h *Hub) pageBefore(page fs.FS) fs.FS {
	own := web.Release{Name: version.Current(), BuiltAt: version.BuiltAt()}
	if own.BuiltAt == 0 || h.config.FilesDir == "" {
		return nil
	}
	before, err := web.Keep(h.config.FilesDir, own, page)
	if err != nil {
		h.logger.Warn("the first page after an update may open slowly", "error", err)
	}
	return before
}

func (h *Hub) Run(ctx context.Context) error {
	handler, _, err := h.Handler(ctx)
	if err != nil {
		return err
	}
	addresses, err := listenAddresses(ctx, h.config, h.tailnet)
	if err != nil {
		return err
	}
	start, err := h.care.Begin(ctx)
	if err != nil {
		return err
	}
	problem := h.serve(ctx, addresses, handler)
	start.End(ctx, problem)
	return problem
}

func (h *Hub) serve(ctx context.Context, addresses []string, handler http.Handler) error {
	var names []string
	if isOnOwnAddress(h.config) {
		own, err := h.ownNames(ctx)
		if err != nil {
			return err
		}
		names = own
	}
	listeners, err := listen(ctx, addresses, h.logger)
	if err != nil {
		return err
	}
	h.answerAt(listeners, names)
	group, ctx := errgroup.WithContext(ctx)
	for _, module := range h.modules {
		group.Go(func() error { return ignoreCancelled(module.Run(ctx)) })
	}
	if len(names) > 0 {
		group.Go(func() error { return watchNames(ctx, names, h.ownNames, namesInterval, namesPatience) })
	}
	server := httpx.NewServer(handler)
	for _, listener := range listeners {
		group.Go(func() error {
			h.logger.Info("listening", "address", listener.Addr().String(), "version", version.Current())
			if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
				return fmt.Errorf("serve: %w", err)
			}
			return nil
		})
	}
	group.Go(func() error {
		<-ctx.Done()
		stopping, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		return server.Shutdown(stopping)
	})
	return group.Wait()
}

func Migrate(ctx context.Context, settings config.Hub) error {
	if settings.Environment == config.Production {
		if err := database.CheckFits(ctx, settings.DatabaseURL); err != nil {
			return err
		}
	}
	return database.Migrate(ctx, settings.DatabaseURL)
}

func Start(ctx context.Context, settings config.Hub, logger *slog.Logger) error {
	if err := Migrate(ctx, settings); err != nil {
		return err
	}
	pool, err := database.Open(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	return New(settings, pool, logger).Run(ctx)
}

func Document() ([]byte, error) {
	logger := slog.New(slog.DiscardHandler)
	hub := New(config.Hub{}, nil, logger)
	_, api := httpx.NewRouter(httpx.Options{Version: "1", Logger: logger, Modules: hub.modules})
	return api.OpenAPI().MarshalJSON()
}

func ignoreCancelled(err error) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
