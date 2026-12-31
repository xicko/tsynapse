package core

import (
	"cmp"
	"context"
	"log/slog"
	"net/netip"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type Module interface {
	Register(api huma.API, sockets chi.Router)
	Run(ctx context.Context) error
}

type LinkModule interface {
	LinkHandlers(nodeID string) map[string]nodelink.Handler
}

type NodeWatcher interface {
	NodeChanged(ctx context.Context, nodeID string, used []nodelink.Capability)
}

type TrustWatcher interface {
	TrustEnded(ctx context.Context, nodeID string, capability nodelink.Capability)
}

type Dependencies struct {
	Config   config.Hub
	Database *pgxpool.Pool
	Tailnet  Tailnet
	Events   events.Publisher
	Nodes    Nodes
	Devices  Devices
	Places   Places
	Push     Push
	Settings Settings
	Audit    Audit
	Security Security
	Backups  Backups
	Contents Contents
	Files    Files
	Phones   Phones
	AppNames AppNames
	Releases Releases
	Prompts  AgentPrompts
	Projects AgentProjects
	Accounts AgentAccounts
	Consents Consents
	Logger   *slog.Logger
	Now      func() time.Time
}

func (d Dependencies) StillAllows(caller identity.Caller) bool {
	if d.Config.Environment == config.Development {
		return true
	}
	return identity.Policy{Logins: d.Config.AllowedLogins, Tags: d.Config.AllowedTags}.Allows(caller)
}

func (d Dependencies) IsOwner(caller identity.Caller, ownerLogin string) bool {
	if d.Config.Environment == config.Development {
		return true
	}
	return len(caller.Tags) == 0 && caller.Login != "" && (ownerLogin == "" || strings.EqualFold(ownerLogin, caller.Login))
}

func (d Dependencies) BelongsToOther(ownerLogin string) bool {
	return ownerLogin != "" && !d.StillAllows(identity.Caller{Login: ownerLogin})
}

type Tailnet interface {
	Status(ctx context.Context) (*ipnstate.Status, error)
	WhoIs(ctx context.Context, remoteAddress string) (*apitype.WhoIsResponse, error)
	Ping(ctx context.Context, address netip.Addr, kind tailcfg.PingType) (*ipnstate.PingResult, error)
}

type Nodes interface {
	NodeIDs() []string
	WithCapability(capability nodelink.Capability) []string
	Call(ctx context.Context, nodeID, method string, parameters, result any) error
	Open(ctx context.Context, nodeID, method string, parameters any) (*nodelink.Stream, error)
}

type Pauses interface {
	PausedNodes(ctx context.Context) ([]string, error)
}

type AgentLoads interface {
	LoadOf(ctx context.Context, nodeID string) (nodelink.AgentLoad, error)
}

type TrustedNode struct {
	ID          string
	Name        string
	Connected   bool
	FromSetting bool
}

type Trust interface {
	TrustedWith(ctx context.Context, capability nodelink.Capability) ([]TrustedNode, error)
}

type Allowances interface {
	Allowances(ctx context.Context) ([]wording.Text, error)
}

type Device struct {
	ID               string
	Name             string
	OwnName          string
	Hostname         string
	OS               string
	Address          netip.Addr
	PlaceAddress     netip.Addr
	Online           bool
	BatterySync      bool
	BatteryAt        time.Time
	AlertsEnabled    bool
	ADBPort          int
	ADBGuessed       bool
	ADBPairs         bool
	DebuggingIsOff   bool
	DebuggingMayBeOn bool
	AppVersion       string
	HeardAt          time.Time
	UsesHub          bool
	ReceivesFiles    bool

	ReceivesCopies  bool
	ReceivesChats   bool
	FetchesStraight bool
	AgentUse        string
	LastSeenAt      time.Time
	Battery         int
	Charging        bool
	OwnerLogin      string
	Language        wording.Language

	BelongsToOther bool
	HasNoAccess    bool
}

type Devices interface {
	Find(ctx context.Context, deviceID string) (Device, error)
	List(ctx context.Context) ([]Device, error)
	PhonesInUse() []string
	QuietingPhones() []string
	Control(deviceID string) (letGo func())
	IsControlled(deviceID string) bool
	ReportBattery(ctx context.Context, deviceID string, report nodelink.BatteryReport) error
	ReportMachine(ctx context.Context, deviceID string, machine nodelink.Machine, appVersion string) error
}

type Places interface {
	HubDevice() string
	Beside(ctx context.Context, deviceID string) ([]string, error)
	DeviceAt(ctx context.Context, address netip.Addr, seenBy string, at time.Time) (string, error)
	ReachesFrom(ctx context.Context, deviceID string, address netip.Addr, at time.Time) (bool, error)
}

const ScreenAction = "adb.screen"

type LivePhone struct {
	NodeID  string
	Serial  string
	Command string
}

type Phones interface {
	ReadyForLive(ctx context.Context, deviceID string, arguments []string) (LivePhone, error)
	ReadyForScreen(ctx context.Context, deviceID string) (LivePhone, error)
}

type AppNames interface {
	NamesOf(ctx context.Context, appIDs []string) (map[string]string, error)
}

type Message struct {
	Title           wording.Text      `json:"title"`
	Body            wording.Text      `json:"body"`
	Category        Category          `json:"category"`
	Key             string            `json:"key"`
	Bundle          string            `json:"bundle"`
	Reference       string            `json:"reference"`
	Urgent          bool              `json:"urgent"`
	Quiet           bool              `json:"quiet"`
	GivesWay        bool              `json:"givesWay"`
	OnComputers     bool              `json:"onComputers"`
	RingsAnyway     bool              `json:"ringsAnyway"`
	OnlyPushed      bool              `json:"onlyPushed"`
	HappenedAt      time.Time         `json:"happenedAt"`
	ExpiresAt       time.Time         `json:"expiresAt"`
	EndsAt          time.Time         `json:"endsAt"`
	Data            map[string]string `json:"data"`
	Shows           []string          `json:"shows"`
	ExcludeDeviceID string            `json:"excludeDeviceId"`
	OnlyDeviceID    string            `json:"onlyDeviceId"`
	AlreadyShownOn  []string          `json:"alreadyShownOn"`
	QuietOn         []string          `json:"quietOn"`
	OnlyIfUnread    bool              `json:"onlyIfUnread"`
}

type MessageScreens interface {
	ShowMessages(ctx context.Context) (deviceIDs []string, err error)
}

type NudgeAbout string

const (
	NudgeFiles     NudgeAbout = "files"
	NudgeClipboard NudgeAbout = "clipboard"
	NudgeAnswers   NudgeAbout = "answers"
	NudgeOffers    NudgeAbout = "offers"
	NudgeLock      NudgeAbout = "lock"
	NudgeOnlookers NudgeAbout = "onlookers"

	NudgeMockLocation NudgeAbout = "mock-location"
)

type Delivery struct {
	Provider string
	DeviceID string
	State    string
}

const (
	DeliveryWaiting = "waiting"
	DeliverySent    = "sent"
	DeliveryDropped = "dropped"
)

type Push interface {
	Send(ctx context.Context, message Message) error
	Withdraw(keys ...string)
	WithdrawItems(items ...string)
	WithdrawFrom(deviceID, key string)
	Nudge(deviceID string, about NudgeAbout)
	ShowWork(data map[string]string, until time.Time)
}

type SettingsValues struct {
	AlertsEnabled   bool
	WakeEnabled     bool
	AgentAnswer     time.Duration
	QuietWhileInUse bool
	AgentHistory    time.Duration
	AgentsGoOn      bool
	MorningAt       string
	TimeZone        string
	ClipboardShared bool

	ClipboardPictures  bool
	SumUpNotifications bool

	ClipboardPicturesByThemselves bool

	AgentsReadNotifications bool

	RingsOnPhoneInUse   bool
	RemoveDoneWorktrees bool
	ComputersApprove    bool

	AgentsSuggestMessages bool

	AgentPolicies         map[string]string
	AgentPolicyExceptions map[string]string
}

func (v SettingsValues) AgentPolicy(agent, nodeID string) string {
	return cmp.Or(v.AgentPolicyExceptions[nodeID], v.AgentPolicies[agent])
}

type AgentPlace struct {
	NodeID   string
	Provider string
}

type AgentAccounts interface {
	WithRoom(ctx context.Context) ([]AgentPlace, error)
}

type AgentRoom struct {
	Used       float64
	ResetsAt   *time.Time
	MeasuredAt time.Time
}

type AgentRooms interface {
	Rooms(ctx context.Context) (map[AgentPlace]AgentRoom, error)
}

type AgentWeeks interface {
	WeeksBegan(ctx context.Context) (map[AgentPlace]time.Time, error)
}

type Settings interface {
	Current(ctx context.Context) (SettingsValues, error)
}

type Clipboard interface {
	ForgetUnpinned()
	ForgetPictures()
}

type Suggestions interface {
	SuggestionsTurned(ctx context.Context, on bool)
}

type Outcome string

const (
	Succeeded  Outcome = "succeeded"
	Failed     Outcome = "failed"
	Refused    Outcome = "refused"
	Unanswered Outcome = "unanswered"
)

type Audit interface {
	Record(ctx context.Context, action, target string, outcome Outcome) error
}

type Releases interface {
	Release() string
}

type Backups interface {
	Releasable(ctx context.Context) int64
	Release(ctx context.Context, free int64)
}
