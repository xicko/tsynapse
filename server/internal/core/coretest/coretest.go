package coretest

import (
	"cmp"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"tailscale.com/client/local"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var Caller = identity.Caller{
	Login:       "me@example.com",
	DisplayName: "Me",
	DeviceID:    "n1",
	DeviceName:  "laptop.example.ts.net",
}

var Machine = identity.Caller{DeviceID: "n9", DeviceName: "server.example.ts.net", Tags: []string{"tag:server"}}

type Fixture struct {
	Tailnet      *Tailnet
	Dependencies core.Dependencies
	Events       *Events
	Nodes        *Nodes
	Devices      *Devices
	Push         *Push
	Settings     *Settings
	Audit        *Audit
	Security     *Security
	Backups      *Backups
	Phones       *Phones
	Places       *Places
	AppNames     AppNames
	Projects     AgentProjects
	Releases     *Releases
	Contents     *Contents
	Files        *Files
	Accounts     *Accounts
}

func New(database *pgxpool.Pool) *Fixture {
	fixture := &Fixture{
		Tailnet:  &Tailnet{Value: &ipnstate.Status{}},
		Events:   &Events{},
		Nodes:    &Nodes{Handlers: map[string]NodeHandler{}},
		Devices:  &Devices{},
		Push:     &Push{},
		Settings: &Settings{Values: core.SettingsValues{AlertsEnabled: true, WakeEnabled: true, AgentAnswer: 8 * time.Hour, QuietWhileInUse: true, AgentHistory: 90 * 24 * time.Hour, AgentsGoOn: true}},
		Audit:    &Audit{},
		Security: &Security{},
		Backups:  &Backups{},
		Phones:   &Phones{},
		Places:   &Places{},
		AppNames: AppNames{},
		Projects: AgentProjects{},
		Releases: &Releases{},
		Contents: &Contents{},
		Files:    &Files{},
		Accounts: &Accounts{},
	}
	fixture.Dependencies = core.Dependencies{
		Database: database,
		Tailnet:  fixture.Tailnet,
		Events:   fixture.Events,
		Nodes:    fixture.Nodes,
		Devices:  fixture.Devices,
		Push:     fixture.Push,
		Settings: fixture.Settings,
		Audit:    fixture.Audit,
		Security: fixture.Security,
		Backups:  fixture.Backups,
		Phones:   fixture.Phones,
		Places:   fixture.Places,
		AppNames: fixture.AppNames,
		Projects: fixture.Projects,
		Releases: fixture.Releases,
		Contents: fixture.Contents,
		Files:    fixture.Files,
		Accounts: fixture.Accounts,
		Logger:   slog.New(slog.DiscardHandler),
		Now:      time.Now,
	}
	return fixture
}

func Serve(t *testing.T, module core.Module, caller identity.Caller) humatest.TestAPI {
	t.Helper()
	router := chi.NewRouter()
	_, api := humatest.New(t, huma.DefaultConfig("test", "1"))
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithContext(ctx, identity.WithCaller(ctx.Context(), caller)))
	})
	module.Register(api, router)
	return api
}

func Decode[T any](t *testing.T, body []byte) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return value
}

func WantStatus(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("status = %d %s, want %d %s", got, http.StatusText(got), want, http.StatusText(want))
	}
}

type Phones struct {
	Ready core.LivePhone
	Err   error
}

func (p *Phones) ReadyForLive(_ context.Context, _ string, arguments []string) (core.LivePhone, error) {
	ready := p.Ready
	ready.Command = "shell"
	if len(arguments) > 0 {
		ready.Command = arguments[0]
	}
	return ready, p.Err
}

func (p *Phones) ReadyForScreen(context.Context, string) (core.LivePhone, error) {
	return p.Ready, p.Err
}

type Accounts struct {
	Room []core.AgentPlace
}

func (a *Accounts) WithRoom(context.Context) ([]core.AgentPlace, error) {
	return a.Room, nil
}

type Places struct {
	Hub  string
	Near map[string][]string
	At   map[netip.Addr]string
	Out  map[netip.Addr][]string
	Err  error
}

func (p *Places) DeviceAt(_ context.Context, address netip.Addr, _ string, _ time.Time) (string, error) {
	if deviceID, isKnown := p.At[address]; isKnown {
		return deviceID, p.Err
	}
	return "", cmp.Or(p.Err, core.ErrNotFound)
}

func (p *Places) ReachesFrom(_ context.Context, deviceID string, address netip.Addr, _ time.Time) (bool, error) {
	return slices.Contains(p.Out[address], deviceID), p.Err
}

func (p *Places) HubDevice() string {
	return p.Hub
}

func (p *Places) Beside(_ context.Context, deviceID string) ([]string, error) {
	return p.Near[deviceID], p.Err
}

type AppNames map[string]string

func (n AppNames) NamesOf(context.Context, []string) (map[string]string, error) {
	return n, nil
}

type AgentProjects map[uuid.UUID]uuid.UUID

func (p AgentProjects) ProjectsOf(context.Context, []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	return p, nil
}

type Tailnet struct {
	Value     *ipnstate.Status
	Endpoints map[string][]string
	Err       error

	mutex sync.Mutex
	asked []string
}

func (t *Tailnet) Status(context.Context) (*ipnstate.Status, error) {
	return t.Value, nil
}

func (t *Tailnet) WhoIs(_ context.Context, remoteAddress string) (*apitype.WhoIsResponse, error) {
	t.mutex.Lock()
	t.asked = append(t.asked, remoteAddress)
	t.mutex.Unlock()
	if t.Err != nil {
		return nil, t.Err
	}
	named, found := t.Endpoints[remoteAddress]
	if !found {
		return nil, local.ErrPeerNotFound
	}
	node := &tailcfg.Node{}
	for _, endpoint := range named {
		node.Endpoints = append(node.Endpoints, netip.MustParseAddrPort(endpoint))
	}
	return &apitype.WhoIsResponse{Node: node}, nil
}

func (t *Tailnet) TakeAsked() []string {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	taken := t.asked
	t.asked = nil
	return taken
}

type Events struct {
	mutex     sync.Mutex
	published []events.Type
	data      []any
}

func (e *Events) Publish(eventType events.Type, data any) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.published, e.data = append(e.published, eventType), append(e.data, data)
}

func (e *Events) Published() []events.Type {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return slices.Clone(e.published)
}

func (e *Events) Data() []any {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return slices.Clone(e.data)
}

type Releases struct {
	Version string
}

func (r *Releases) Release() string {
	return r.Version
}

type NodeHandler func(nodeID string, parameters any) (any, error)

type Nodes struct {
	Linked   []string
	Capable  map[nodelink.Capability][]string
	Handlers map[string]NodeHandler
}

func (n *Nodes) NodeIDs() []string {
	return slices.Clone(n.Linked)
}

func (n *Nodes) WithCapability(capability nodelink.Capability) []string {
	return n.Capable[capability]
}

func (n *Nodes) Call(_ context.Context, nodeID, method string, parameters, result any) error {
	handler, found := n.Handlers[method]
	if !found {
		return nodelink.ErrDisconnected
	}
	answer, err := handler(nodeID, parameters)
	if err != nil || result == nil {
		return err
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, result)
}

func (n *Nodes) Open(context.Context, string, string, any) (*nodelink.Stream, error) {
	return nil, nodelink.ErrDisconnected
}

type Devices struct {
	Items []core.Device

	mutex     sync.Mutex
	machines  map[string]ReportedMachine
	batteries []ReportedBattery
	used      []string
	phones    []string

	controlled map[string]int
}

type ReportedBattery struct {
	nodelink.BatteryReport
	DeviceID string
}

type ReportedMachine struct {
	nodelink.Machine
	AppVersion string
}

func (d *Devices) Find(_ context.Context, deviceID string) (core.Device, error) {
	for _, device := range d.Items {
		if device.ID == deviceID {
			return device, nil
		}
	}
	return core.Device{}, core.ErrNotFound
}

func (d *Devices) List(context.Context) ([]core.Device, error) {
	return d.Items, nil
}

func (d *Devices) PhonesInUse() []string {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return slices.Clone(d.phones)
}

func (d *Devices) QuietingPhones() []string {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return slices.Clone(d.used)
}

func (d *Devices) UsePhones(deviceIDs ...string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.phones = deviceIDs
}

func (d *Devices) Use(deviceIDs ...string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.used = deviceIDs
}

func (d *Devices) Control(deviceID string) (letGo func()) {
	d.addHands(deviceID, 1)
	return sync.OnceFunc(func() { d.addHands(deviceID, -1) })
}

func (d *Devices) addHands(deviceID string, more int) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.controlled == nil {
		d.controlled = map[string]int{}
	}
	d.controlled[deviceID] += more
}

func (d *Devices) Hands(deviceID string) (count int, wasEver bool) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	count, wasEver = d.controlled[deviceID]
	return count, wasEver
}

func (d *Devices) ReportBattery(_ context.Context, deviceID string, report nodelink.BatteryReport) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.batteries = append(d.batteries, ReportedBattery{BatteryReport: report, DeviceID: deviceID})
	return nil
}

func (d *Devices) Batteries() []ReportedBattery {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return slices.Clone(d.batteries)
}

func (d *Devices) ReportMachine(_ context.Context, deviceID string, machine nodelink.Machine, appVersion string) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.machines == nil {
		d.machines = map[string]ReportedMachine{}
	}
	d.machines[deviceID] = ReportedMachine{Machine: machine, AppVersion: appVersion}
	return nil
}

func (d *Devices) Machine(deviceID string) (ReportedMachine, bool) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	found, known := d.machines[deviceID]
	return found, known
}

type Push struct {
	mutex     sync.Mutex
	messages  []core.Message
	withdrawn []string
	spared    []string
	nudged    map[core.NudgeAbout][]string
	work      []map[string]string
}

func (p *Push) ShowWork(data map[string]string, _ time.Time) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.work = append(p.work, data)
}

func (p *Push) ShownWork() []map[string]string {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return slices.Clone(p.work)
}

func (p *Push) Nudge(deviceID string, about core.NudgeAbout) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.nudged == nil {
		p.nudged = map[core.NudgeAbout][]string{}
	}
	p.nudged[about] = append(p.nudged[about], deviceID)
}

func (p *Push) Nudged(about core.NudgeAbout) []string {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return slices.Clone(p.nudged[about])
}

func (p *Push) Withdraw(keys ...string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.withdrawn = append(p.withdrawn, keys...)
}

func (p *Push) WithdrawItems(items ...string) {
	p.Withdraw(items...)
}

func (p *Push) WithdrawFrom(deviceID, key string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.spared = append(p.spared, deviceID+" "+key)
}

func (p *Push) WithdrawnFrom() []string {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return slices.Clone(p.spared)
}

func (p *Push) Withdrawn() []string {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return slices.Clone(p.withdrawn)
}

func (p *Push) Send(_ context.Context, message core.Message) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.messages = append(p.messages, message)
	return nil
}

func (p *Push) Sent() []core.Message {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return slices.Clone(p.messages)
}

type Settings struct {
	Values core.SettingsValues
}

func (s *Settings) Current(context.Context) (core.SettingsValues, error) {
	return s.Values, nil
}

type AuditEntry struct {
	Action  string
	Target  string
	Outcome core.Outcome
}

type Audit struct {
	mutex   sync.Mutex
	entries []AuditEntry
}

func (a *Audit) Record(_ context.Context, action, target string, outcome core.Outcome) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.entries = append(a.entries, AuditEntry{Action: action, Target: target, Outcome: outcome})
	return nil
}

func (a *Audit) Entries() []AuditEntry {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return slices.Clone(a.entries)
}

type Security struct {
	IsBroken bool

	mutex sync.Mutex
	noted []core.SecurityEvent
}

func (s *Security) Note(_ context.Context, happened ...core.SecurityEvent) bool {
	if s.IsBroken {
		return false
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.noted = append(s.noted, happened...)
	return true
}

func (s *Security) NoteUse(ctx context.Context, kind core.SecurityKind, deviceID string) {
	s.Note(ctx, core.UseOf(ctx, kind, deviceID))
}

func (s *Security) WantNoted(t *testing.T, want ...core.SecurityEvent) {
	t.Helper()
	if got := s.TakeNoted(); !slices.Equal(got, want) {
		t.Fatalf("noted %+v, want %+v", got, want)
	}
}

func (s *Security) TakeNoted() []core.SecurityEvent {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	taken := s.noted
	s.noted = nil
	return taken
}

type Backups struct {
	Spare        int64
	Released     []int64
	WhenReleased func()
}

func (b *Backups) Releasable(context.Context) int64 {
	return b.Spare
}

func (b *Backups) Release(_ context.Context, free int64) {
	b.Released = append(b.Released, free)
	if b.WhenReleased != nil {
		b.WhenReleased()
	}
}

type Trust struct {
	Nodes []core.TrustedNode
}

func (t *Trust) TrustedWith(context.Context, nodelink.Capability) ([]core.TrustedNode, error) {
	return t.Nodes, nil
}
