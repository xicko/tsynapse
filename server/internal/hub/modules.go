package hub

import (
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/accounts"
	"github.com/xicko/tsynapse/server/internal/actions"
	"github.com/xicko/tsynapse/server/internal/adb"
	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apptrials"
	"github.com/xicko/tsynapse/server/internal/audit"
	"github.com/xicko/tsynapse/server/internal/backups"
	"github.com/xicko/tsynapse/server/internal/cameras"
	"github.com/xicko/tsynapse/server/internal/care"
	"github.com/xicko/tsynapse/server/internal/clipboard"
	"github.com/xicko/tsynapse/server/internal/consents"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices"
	"github.com/xicko/tsynapse/server/internal/devicetools"
	"github.com/xicko/tsynapse/server/internal/explorer"
	"github.com/xicko/tsynapse/server/internal/filerequests"
	"github.com/xicko/tsynapse/server/internal/files"
	"github.com/xicko/tsynapse/server/internal/filesearch"
	"github.com/xicko/tsynapse/server/internal/folders"
	"github.com/xicko/tsynapse/server/internal/jobs"
	"github.com/xicko/tsynapse/server/internal/licenses"
	"github.com/xicko/tsynapse/server/internal/load"
	"github.com/xicko/tsynapse/server/internal/lookout"
	"github.com/xicko/tsynapse/server/internal/maps"
	"github.com/xicko/tsynapse/server/internal/mocklocations"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes"
	"github.com/xicko/tsynapse/server/internal/notes"
	"github.com/xicko/tsynapse/server/internal/notifications"
	"github.com/xicko/tsynapse/server/internal/onlookers"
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
	"github.com/xicko/tsynapse/server/internal/vitals"
)

type modules struct {
	accounts      *accounts.Service
	actions       *actions.Service
	adb           *adb.Service
	agents        *agents.Service
	appTrials     *apptrials.Service
	audit         *audit.Service
	backups       *backups.Service
	cameras       *cameras.Service
	care          *care.Service
	clipboard     *clipboard.Service
	consents      *consents.Service
	devices       *devices.Service
	deviceTools   *devicetools.Service
	fileRequests  *filerequests.Service
	files         *files.Service
	fileSearch    *filesearch.Service
	explorer      *explorer.Service
	folders       *folders.Service
	jobs          *jobs.Service
	load          *load.Service
	lookout       *lookout.Service
	maps          *maps.Service
	mockLocations *mocklocations.Service
	nodes         *nodes.Service
	notes         *notes.Service
	notifications *notifications.Service
	onlookers     *onlookers.Service
	packages      *packages.Service
	programs      *programs.Service
	push          *push.Service
	rules         *rules.Service
	screens       *screens.Service
	security      *security.Service
	settings      *settings.Service
	status        *status.Service
	tags          *tags.Service
	terminals     *terminals.Service
	testPhones    *testphones.Service
	vitals        *vitals.Service
}

func (h *Hub) build() *modules {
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
	m := &modules{}
	m.audit = audit.New(dependencies)
	dependencies.Audit = m.audit
	m.settings = settings.New(dependencies)
	dependencies.Settings = m.settings
	m.push = push.New(dependencies)
	dependencies.Push = m.push
	m.security = security.New(dependencies)
	dependencies.Security = m.security
	m.devices = devices.New(dependencies)
	dependencies.Devices, dependencies.Places = m.devices, m.devices
	m.consents = consents.New(dependencies)
	dependencies.Consents = m.consents
	m.backups = backups.New(dependencies)
	dependencies.Backups = m.backups
	m.programs = programs.New(dependencies)
	dependencies.Releases = m.programs
	m.files = files.New(dependencies)
	dependencies.Contents, dependencies.Files = m.files, m.files
	m.agents = agents.New(dependencies)
	dependencies.Prompts, dependencies.Projects = m.agents, m.agents
	m.accounts = accounts.New(dependencies)
	dependencies.Accounts = m.accounts
	m.load = load.New(dependencies)
	m.notifications = notifications.New(dependencies)
	dependencies.AppNames = m.notifications
	m.adb = adb.New(dependencies)
	dependencies.Phones = m.adb
	m.testPhones = testphones.New(dependencies, m.adb, m.agents)
	m.maps = maps.New(dependencies)
	m.mockLocations = mocklocations.New(dependencies, m.push, m.adb, m.agents, m.testPhones)
	m.terminals = terminals.New(dependencies)
	m.folders = folders.New(dependencies)
	m.fileRequests = filerequests.New(dependencies)
	m.lookout = lookout.New(dependencies, m.push, m.devices)
	m.jobs = jobs.New(dependencies, m.devices)
	m.vitals = vitals.New(dependencies)
	m.explorer = explorer.New(dependencies)
	m.onlookers = onlookers.New(dependencies)
	m.nodes = nodes.New(dependencies, registry, m.heardByNodes())
	m.actions = actions.New(dependencies, actions.Hands{Waker: m.devices, Jobs: m.jobs, Ringer: m.push, Pauser: m.load, Pages: m.push, Agents: m.agents})
	m.rules = rules.New(dependencies, m.devices, m.actions)
	m.tags = tags.New(dependencies, m.actions, m.rules)
	m.notes = notes.New(dependencies)
	m.clipboard = clipboard.New(dependencies)
	m.deviceTools = devicetools.New(dependencies, m.devices, m.nodes, m.notifications, m.rules, devicetools.Movers{Maps: m.maps, Locations: m.mockLocations, Held: m.testPhones})
	m.care = care.New(dependencies, m.checks())
	m.fileSearch = filesearch.New(dependencies)
	m.packages = packages.New(dependencies)
	m.screens = screens.New(dependencies)
	m.cameras = cameras.New(dependencies)
	m.screens.UseOnlookers(m.onlookers)
	m.appTrials = apptrials.New(dependencies, m.programs, m.testPhones, m.devices)
	m.status = status.New(dependencies, status.Sources{Computers: m.nodes, Notifications: m.notifications, Push: m.push, Backups: m.backups})
	h.introduce(m)
	return m
}

func (h *Hub) introduce(m *modules) {
	h.events.UseHubID(m.devices.HubID)
	m.devices.UseHubAddresses(h.addresses)
	m.adb.UseHubAddresses(h.addresses)

	m.push.UseDevices(m.devices)
	m.security.UseDevices(m.devices, m.devices)
	m.files.UseOwner(m.agents)
	m.agents.UseWeeks(m.accounts)
	m.agents.UseRooms(m.accounts)
	m.agents.UsePauses(m.load)
	m.agents.UseLoads(m.load)
	m.agents.UsePhones(m.testPhones)
	m.agents.UseDeviceTools(m.deviceTools)
	m.nodes.UseTestPhones(m.testPhones)
	m.devices.UseTestPhones(m.testPhones)
	m.devices.UseApps(m.push)
	m.devices.UseSites(m.agents)
	m.rules.UseTags(m.tags)
	m.rules.UseJobs(m.jobs)
	m.rules.KnowProblems(m.care.Labels())
	m.notes.UseScreens(m.push)
	m.settings.UseClipboard(m.clipboard)
	m.settings.UseSuggestions(m.agents)
	m.devices.UseHabits(m.vitals)
	m.devices.UseOnlookers(m.onlookers)
	m.security.UseScreenSight(m.onlookers)

	m.agents.UseTrust(m.nodes)
	m.backups.UseTrust(m.nodes)
	m.backups.UseAllowances(m.nodes, m.testPhones)
	m.folders.UseTrust(m.nodes)

	m.agents.UseApprovers(m.nodes)
	m.consents.UseApprovers(m.nodes)
	m.settings.UseConsents(m.consents, m.devices)
	m.agents.UseGivers(m.nodes)
	m.devices.UseGivers(m.nodes)
	m.jobs.UseGivers(m.nodes)
	m.lookout.UseGivers(m.nodes)
	m.settings.UseGivers(m.nodes)
	m.testPhones.UseGivers(m.nodes)

	m.push.TellDeliveries(m.jobs.NoteDeliveries)
	m.push.TellOpened(m.notifications.MarkOpened)
	m.agents.TellMoments(m.rules.Note)
	m.testPhones.TellEnded(m.mockLocations.EndOfSession)
	m.care.TellMoments(m.rules.Note)
	m.devices.TellMoments(m.rules.Note)
	m.jobs.TellMoments(m.rules.Note)
	m.notifications.TellMoments(m.rules.Note)
}

func (m *modules) heardByNodes() []core.LinkModule {
	return []core.LinkModule{
		m.devices, m.adb, m.security, m.agents, m.accounts, m.load, m.files, m.notifications, m.terminals,
		m.backups, m.fileRequests, m.folders, m.jobs, m.vitals, m.lookout, m.explorer, m.onlookers,
	}
}

func (m *modules) checks() []core.Check {
	return slices.Concat(
		m.devices.Checks(), m.nodes.Checks(), m.files.Checks(), m.push.Checks(), m.backups.Checks(), m.agents.Checks(),
		m.folders.Checks(), m.vitals.Checks(), m.lookout.Checks(),
	)
}

func (m *modules) all() []core.Module {
	return []core.Module{
		m.settings,
		m.audit,
		m.push,
		m.devices,
		m.nodes,
		m.adb,
		m.testPhones,
		m.mockLocations,
		m.maps,
		m.notifications,
		m.notes,
		m.clipboard,
		m.consents,
		m.jobs,
		m.tags,
		m.rules,
		m.files,
		m.fileSearch,
		m.explorer,
		m.fileRequests,
		m.packages,
		m.folders,
		m.terminals,
		m.screens,
		m.cameras,
		m.onlookers,
		m.agents,
		m.accounts,
		m.load,
		m.programs,
		m.appTrials,
		m.backups,
		m.care,
		m.security,
		licenses.Module{},
		m.vitals,
		m.lookout,
		m.status,
	}
}
