package hub

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"sync/atomic"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/accounts"
	"github.com/xicko/tsynapse/server/internal/actions"
	"github.com/xicko/tsynapse/server/internal/adb"
	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apptrials"
	"github.com/xicko/tsynapse/server/internal/audit"
	"github.com/xicko/tsynapse/server/internal/backups"
	"github.com/xicko/tsynapse/server/internal/care"
	"github.com/xicko/tsynapse/server/internal/clipboard"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/database"
	"github.com/xicko/tsynapse/server/internal/devices"
	"github.com/xicko/tsynapse/server/internal/devicetools"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/filerequests"
	"github.com/xicko/tsynapse/server/internal/files"
	"github.com/xicko/tsynapse/server/internal/filesearch"
	"github.com/xicko/tsynapse/server/internal/folders"
	"github.com/xicko/tsynapse/server/internal/health"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/jobs"
	"github.com/xicko/tsynapse/server/internal/licenses"
	"github.com/xicko/tsynapse/server/internal/load"
	"github.com/xicko/tsynapse/server/internal/lookout"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes"
	"github.com/xicko/tsynapse/server/internal/notes"
	"github.com/xicko/tsynapse/server/internal/notifications"
	"github.com/xicko/tsynapse/server/internal/packages"
	"github.com/xicko/tsynapse/server/internal/programs"
	"github.com/xicko/tsynapse/server/internal/push"
	"github.com/xicko/tsynapse/server/internal/rules"
	"github.com/xicko/tsynapse/server/internal/screens"
	"github.com/xicko/tsynapse/server/internal/security"
	"github.com/xicko/tsynapse/server/internal/settings"
	"github.com/xicko/tsynapse/server/internal/status"
	"github.com/xicko/tsynapse/server/internal/tags"
	"github.com/xicko/tsynapse/server/internal/terminals"
	"github.com/xicko/tsynapse/server/internal/testphones"
	"github.com/xicko/tsynapse/server/internal/version"
	"github.com/xicko/tsynapse/server/internal/vitals"
	"github.com/xicko/tsynapse/server/internal/web"
)

const shutdownTimeout = 15 * time.Second

type Hub struct {
	config   config.Hub
	database *pgxpool.Pool
	tailnet  *local.Client
	events   *events.Hub
	modules  []core.Module
	care     *care.Service
	heard    func(deviceID string)
	framed   func(origins []string)
	answers  atomic.Pointer[[]string]
	logger   *slog.Logger
}

func New(settings config.Hub, pool *pgxpool.Pool, logger *slog.Logger) *Hub {
	tailnet := tailnetClient(settings)
	hub := &Hub{config: settings, database: pool, tailnet: tailnet, events: events.NewHub(version.Current(), logger), logger: logger}
	hub.modules = hub.buildModules()
	return hub
}

func tailnetClient(settings config.Hub) *local.Client {
	return &local.Client{Socket: settings.TailscaleSocket, UseSocketOnly: settings.TailscaleSocket != ""}
}

func (h *Hub) buildModules() []core.Module {
	registry := nodelink.NewRegistry()
	dependencies := core.Dependencies{
		Config:   h.config,
		Database: h.database,
		Tailnet:  h.tailnet,
		Events:   h.events,
		Nodes:    registry,
		Logger:   h.logger,
		Now:      time.Now,
	}
	auditService := audit.New(dependencies)
	dependencies.Audit = auditService
	settingsService := settings.New(dependencies)
	dependencies.Settings = settingsService
	pushService := push.New(dependencies)
	dependencies.Push = pushService
	securityService := security.New(dependencies)
	dependencies.Security = securityService
	devicesService := devices.New(dependencies)
	dependencies.Devices = devicesService
	dependencies.Places = devicesService
	devicesService.UseHubAddresses(h.addresses)
	pushService.UseDevices(devicesService)
	securityService.UseDevices(devicesService, devicesService)
	h.events.UseHubID(devicesService.HubID)
	backupsService := backups.New(dependencies)
	dependencies.Backups = backupsService
	programsService := programs.New(dependencies)
	dependencies.Releases = programsService
	filesService := files.New(dependencies)
	dependencies.Contents, dependencies.Files = filesService, filesService
	agentsService := agents.New(dependencies)
	dependencies.Prompts = agentsService
	dependencies.Projects = agentsService
	filesService.UseOwner(agentsService)
	accountsService := accounts.New(dependencies)
	dependencies.Accounts = accountsService
	agentsService.UseWeeks(accountsService)
	agentsService.UseRooms(accountsService)
	loadService := load.New(dependencies)
	agentsService.UsePauses(loadService)
	notificationsService := notifications.New(dependencies)
	dependencies.AppNames = notificationsService
	adbService := adb.New(dependencies)
	adbService.UseHubAddresses(h.addresses)
	dependencies.Phones = adbService
	testPhonesService := testphones.New(dependencies, adbService, agentsService)
	agentsService.UsePhones(testPhonesService)
	terminalsService := terminals.New(dependencies)
	foldersService := folders.New(dependencies)
	fileRequestsService := filerequests.New(dependencies)
	lookoutService := lookout.New(dependencies, pushService, devicesService)
	jobsService := jobs.New(dependencies, devicesService)
	vitalsService := vitals.New(dependencies)
	nodesService := nodes.New(dependencies, registry, []core.LinkModule{devicesService, adbService, securityService, agentsService, accountsService, loadService, filesService, notificationsService, terminalsService, backupsService, fileRequestsService, foldersService, jobsService, vitalsService, lookoutService})
	backupsService.UseTrust(nodesService)
	foldersService.UseTrust(nodesService)
	pushService.TellDeliveries(jobsService.NoteDeliveries)
	actionsService := actions.New(dependencies, actions.Hands{Waker: devicesService, Jobs: jobsService, Ringer: pushService, Pauser: loadService, Pages: pushService, Agents: agentsService})
	rulesService := rules.New(dependencies, devicesService, actionsService)
	devicesService.TellMoments(rulesService.Note)
	notificationsService.TellMoments(rulesService.Note)
	tagsService := tags.New(dependencies, actionsService, rulesService)
	rulesService.UseTags(tagsService)
	rulesService.UseJobs(jobsService)
	jobsService.TellMoments(rulesService.Note)
	agentsService.TellMoments(rulesService.Note)
	testPhonesService.UseGivers(nodesService)
	nodesService.UseTestPhones(testPhonesService)
	devicesService.UseGivers(nodesService)
	settingsService.UseGivers(nodesService)
	agentsService.UseGivers(nodesService)
	agentsService.UseTrust(nodesService)
	jobsService.UseGivers(nodesService)
	lookoutService.UseGivers(nodesService)
	notesService := notes.New(dependencies)
	notesService.UseScreens(pushService)
	clipboardService := clipboard.New(dependencies)
	settingsService.UseClipboard(clipboardService)
	settingsService.UseSuggestions(agentsService)
	agentsService.UseDeviceTools(devicetools.New(dependencies, devicesService, nodesService, notificationsService, rulesService))
	devicesService.UseHabits(vitalsService)
	h.care = care.New(dependencies, slices.Concat(
		devicesService.Checks(), nodesService.Checks(), filesService.Checks(), pushService.Checks(), backupsService.Checks(), agentsService.Checks(), foldersService.Checks(), vitalsService.Checks(), lookoutService.Checks(),
	))
	h.care.TellMoments(rulesService.Note)
	rulesService.KnowProblems(h.care.Labels())
	h.heard = devicesService.Heard
	h.framed = func(origins []string) {
		agentsService.ShowPagesIn(origins)
		filesService.ShowPagesIn(origins)
	}

	return []core.Module{
		settingsService,
		auditService,
		pushService,
		devicesService,
		nodesService,
		adbService,
		testPhonesService,
		notificationsService,
		notesService,
		clipboardService,
		jobsService,
		tagsService,
		rulesService,
		filesService,
		filesearch.New(dependencies),
		fileRequestsService,
		packages.New(dependencies),
		foldersService,
		terminalsService,
		screens.New(dependencies),
		agentsService,
		accountsService,
		loadService,
		programsService,
		apptrials.New(dependencies, programsService, testPhonesService, devicesService),
		backupsService,
		h.care,
		securityService,
		licenses.Module{},
		vitalsService,
		lookoutService,
		status.New(dependencies, status.Sources{Computers: nodesService, Notifications: notificationsService, Push: pushService, Backups: backupsService}),
	}
}

func (h *Hub) Handler(ctx context.Context) (http.Handler, huma.API, error) {
	options := httpx.Options{
		Version:        version.Current(),
		Logger:         h.logger,
		AllowedOrigins: h.config.Origins(),
		AllowedHosts:   h.config.AllowedHosts,
		Events:         h.events,
		Health:         health.Routes(func(ctx context.Context) error { return h.database.Ping(ctx) }, h.logger),
		Modules:        h.modules,
		Heard:          h.heard,
	}
	if h.config.WebDir != "" {
		options.Web = web.Handler(os.DirFS(h.config.WebDir))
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
