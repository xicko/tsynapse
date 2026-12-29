package nodelink

import (
	"net/netip"
	"time"
)

const TmuxAnswersWithin = 12 * time.Second

type Capability string

const (
	CapabilityBattery       Capability = "battery"
	CapabilityWake          Capability = "wake"
	CapabilityPower         Capability = "power"
	CapabilityADB           Capability = "adb"
	CapabilityTerminal      Capability = "terminal"
	CapabilityAgent         Capability = "agent"
	CapabilityFiles         Capability = "files"
	CapabilityNotifications Capability = "notifications"
)

const (
	MethodHello         = "node.hello"
	MethodOffer         = "node.offer"
	MethodTrust         = "node.trust"
	MethodRelease       = "node.release"
	MethodUpdate        = "node.update"
	MethodDisks         = "node.disks"
	MethodLogins        = "node.logins"
	MethodBatteryReport = "battery.report"
	MethodAgentEvents   = "agent.events"
	MethodAgentApproval = "agent.approval"
	MethodAgentSync     = "agent.sync"
	MethodTerminalSync  = "terminal.sync"
	MethodADBSync       = "adb.sync"

	MethodFilesWaiting   = "files.waiting"
	MethodFilesDelivered = "files.delivered"
	MethodFilesReceived  = "files.received"

	MethodNotificationsMirror      = "notifications.mirror"
	MethodNotificationsMirrorBatch = "notifications.mirrorBatch"

	MethodWakeCards     = "wake.cards"
	MethodWakeReadiness = "wake.readiness"

	MethodPowerOffer  = "power.offer"
	MethodPowerFailed = "power.failed"
	MethodPowerChange = "power.change"

	MethodWakeSend      = "wake.send"
	MethodWakeNeighbour = "wake.neighbour"
	MethodADBDevices    = "adb.devices"
	MethodADBConnect    = "adb.connect"
	MethodADBPair       = "adb.pair"
	MethodADBRun        = "adb.run"
	MethodADBOpen       = "adb.open"
	MethodADBJoin       = "adb.join"
	MethodADBClose      = "adb.close"
	MethodADBScreen     = "adb.screen"
	MethodTerminalOpen  = "terminal.open"
	MethodTerminalJoin  = "terminal.join"
	MethodTerminalClose = "terminal.close"
	MethodAgentStart    = "agent.start"
	MethodAgentSend     = "agent.send"
	MethodAgentStop     = "agent.stop"
	MethodAgentList     = "agent.providers"
	MethodAgentFolders  = "agent.folders"

	MethodAgentWatch     = "agent.watch"
	MethodAgentInterrupt = "agent.interrupt"

	MethodTerminalFolders = "terminal.folders"
	MethodTerminalPicture = "terminal.picture"
	MethodTerminalWatch   = "terminal.watchAgents"
	MethodTmuxList        = "terminal.tmuxList"
	MethodTmuxAttach      = "terminal.tmuxAttach"
	MethodTmuxChange      = "terminal.tmuxChange"
	MethodTmuxEnd         = "terminal.tmuxEnd"

	MethodAgentStartAttached = "agent.startAttached"
	MethodAgentSendAttached  = "agent.sendAttached"
	MethodAgentStartPlanned  = "agent.startPlanned"
	MethodAgentForget        = "agent.forget"

	MethodFilesExpect = "files.expect"
	MethodFilesLook   = "files.look"
)

type Hello struct {
	Version      string       `json:"version"`
	OS           string       `json:"os"`
	Arch         string       `json:"arch"`
	Capabilities []Capability `json:"capabilities"`

	Unavailable []Unavailable `json:"unavailable,omitempty"`
	Machine     *Machine      `json:"machine,omitempty"`
	Update      *Update       `json:"update,omitempty"`
}

type HubRelease struct {
	Version string `json:"version,omitempty"`
	Hold    bool   `json:"hold,omitempty"`
	Retry   bool   `json:"retry,omitempty"`
}

type Welcome struct {
	Release *HubRelease `json:"release,omitempty"`
}

type UpdateState string

const (
	UpdateNone       UpdateState = "none"
	UpdateWaiting    UpdateState = "waiting"
	UpdateRunning    UpdateState = "updating"
	UpdateFailed     UpdateState = "failed"
	UpdateImpossible UpdateState = "impossible"
	UpdateOff        UpdateState = "off"
)

type Update struct {
	State  UpdateState `json:"state"`
	Reason string      `json:"reason,omitempty"`
}

type TrustChanged struct {
	Capabilities []Capability `json:"capabilities"`
}

type Offer struct {
	Capabilities []Capability  `json:"capabilities"`
	Unavailable  []Unavailable `json:"unavailable,omitempty"`
}

type Unavailable struct {
	Capability Capability `json:"capability"`
	Reason     string     `json:"reason"`
}

type BatteryReport struct {
	Level      int       `json:"level"`
	Charging   bool      `json:"charging"`
	Holding    bool      `json:"holding,omitempty"`
	MeasuredAt time.Time `json:"measuredAt"`
}

type MirroredNotification struct {
	Platform     string    `json:"platform"`
	AppID        string    `json:"appId"`
	AppName      string    `json:"appName,omitempty"`
	Title        string    `json:"title,omitempty"`
	Body         string    `json:"body,omitempty"`
	Conversation string    `json:"conversation,omitempty"`
	PostedAt     time.Time `json:"postedAt"`
	Silent       bool      `json:"silent,omitempty"`
}

type MirroredItem struct {
	Sequence int64                `json:"sequence"`
	Content  MirroredNotification `json:"content"`
}

type MirrorBatch struct {
	QueueID   string         `json:"queueId"`
	SentAt    time.Time      `json:"sentAt"`
	Remaining int            `json:"remaining"`
	Items     []MirroredItem `json:"items"`
	MirrorReport
}

type MirrorReport struct {
	State        string     `json:"state,omitempty"`
	LeftOut      int64      `json:"leftOut,omitempty"`
	WaitingSince *time.Time `json:"waitingSince,omitempty"`
}

type MirrorReceipt struct {
	LastSequence int64 `json:"lastSequence"`
	Refused      int   `json:"refused,omitempty"`
}

type CardMedium string

const (
	MediumWired    CardMedium = "wired"
	MediumWireless CardMedium = "wireless"
	MediumUnknown  CardMedium = "unknown"
)

type WakeCard struct {
	MACAddress string       `json:"macAddress"`
	Name       string       `json:"name,omitempty"`
	Medium     CardMedium   `json:"medium"`
	Address    netip.Prefix `json:"address"`
	Router     string       `json:"router,omitempty"`
}

type WakeNetwork struct {
	Prefix netip.Prefix `json:"prefix"`
	Router string       `json:"router,omitempty"`
}

type WakeCards struct {
	Cards    []WakeCard    `json:"cards"`
	Networks []WakeNetwork `json:"networks,omitempty"`
}

type WakeCheckName string

const (
	WakeCheckCable         WakeCheckName = "cable"
	WakeCheckNetworkAccess WakeCheckName = "network-access"
	WakeCheckMagicPacket   WakeCheckName = "magic-packet"
	WakeCheckMayWake       WakeCheckName = "may-wake"
	WakeCheckFastStartup   WakeCheckName = "fast-startup"
	WakeCheckBattery       WakeCheckName = "battery"
)

type WakeCheckState string

const (
	WakeCheckOK      WakeCheckState = "ok"
	WakeCheckMissing WakeCheckState = "missing"
	WakeCheckLimited WakeCheckState = "limited"
	WakeCheckUnknown WakeCheckState = "unknown"
)

type WakeCheck struct {
	Name  WakeCheckName  `json:"name"`
	State WakeCheckState `json:"state"`
	Card  string         `json:"card,omitempty"`
}

type WakeReadiness struct {
	Checks []WakeCheck `json:"checks"`
}

type WakeSend struct {
	MACAddress   string        `json:"macAddress"`
	MACAddresses []string      `json:"macAddresses,omitempty"`
	Networks     []WakeNetwork `json:"networks,omitempty"`
}

type WakeSent struct {
	Absent bool `json:"absent,omitempty"`
}

type WakeLook struct {
	Address netip.Addr `json:"address"`
}

type WakeFound struct {
	Card *WakeCard `json:"card,omitempty"`
}

type TerminalOpen struct {
	Serial    string   `json:"serial,omitempty"`
	Command   []string `json:"command,omitempty"`
	Directory string   `json:"directory,omitempty"`
	Columns   uint16   `json:"columns"`
	Rows      uint16   `json:"rows"`
	KeepAs    string   `json:"keepAs,omitempty"`

	WithoutTmux bool   `json:"withoutTmux,omitempty"`
	Foreground  string `json:"foreground,omitempty"`
	Background  string `json:"background,omitempty"`
}

type TerminalJoin struct {
	TerminalID string `json:"terminalId"`
	After      int64  `json:"after"`
	Watched    bool   `json:"watched,omitempty"`
}

type TerminalClose struct {
	TerminalID string `json:"terminalId"`
}

type TerminalPictureKept struct {
	Text string `json:"text"`
}

type TerminalInput struct {
	Data         []byte `json:"data,omitempty"`
	Columns      uint16 `json:"columns,omitempty"`
	Rows         uint16 `json:"rows,omitempty"`
	Acknowledged int    `json:"acknowledged,omitempty"`
	Watched      *bool  `json:"watched,omitempty"`
}

type TerminalOutput struct {
	Data         []byte         `json:"data,omitempty"`
	Acknowledged int            `json:"acknowledged,omitempty"`
	Kept         *TerminalPlace `json:"kept,omitempty"`
	Running      *string        `json:"running,omitempty"`
	Tmux         *TmuxView      `json:"tmux,omitempty"`
}

type TerminalPlace struct {
	From  int64  `json:"from"`
	Seen  int64  `json:"seen"`
	Modes string `json:"modes,omitempty"`
}

type TerminalSync struct {
	Terminals []string `json:"terminals"`
}

type TerminalSyncResult struct {
	Close []string `json:"close"`
}

type TerminalExit struct {
	ExitCode int `json:"exitCode"`
}

type AgentProvider struct {
	Name    string       `json:"name"`
	Version string       `json:"version"`
	Problem string       `json:"problem,omitempty"`
	Models  []AgentModel `json:"models,omitempty"`
	Efforts []string     `json:"efforts,omitempty"`
	Offers  []string     `json:"offers,omitempty"`
	Limits  []AgentLimit `json:"limits,omitempty"`
	Plans   bool         `json:"plans,omitempty"`
}

type AgentModel struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Efforts []string `json:"efforts,omitempty"`
}

type TerminalFolders struct {
	Prefix string `json:"prefix"`
}

type TerminalFolderList struct {
	Folders  []string `json:"folders"`
	Complete bool     `json:"complete"`
}

type AgentProviders struct {
	Providers []AgentProvider `json:"providers"`
	Roots     []string        `json:"roots"`
	Missing   []string        `json:"missing,omitempty"`
}

type AgentStart struct {
	SessionID      string `json:"sessionId"`
	Run            int64  `json:"run"`
	Provider       string `json:"provider"`
	Directory      string `json:"directory"`
	Prompt         string `json:"prompt"`
	Model          string `json:"model,omitempty"`
	Effort         string `json:"effort,omitempty"`
	ApprovalPolicy string `json:"approvalPolicy"`
	ResumeToken    string `json:"resumeToken,omitempty"`
	LastEvent      int64  `json:"lastEvent"`
	AnswerSeconds  int64  `json:"answerSeconds,omitempty"`
	MessageID      string `json:"messageId,omitempty"`
	GoOn           bool   `json:"goOn,omitempty"`
	Suggests       bool   `json:"suggests,omitempty"`
	Asks           bool   `json:"asks,omitempty"`
	Plans          bool   `json:"plans,omitempty"`
	DeviceID       string `json:"deviceId,omitempty"`

	Attachments []AgentAttachment `json:"attachments,omitempty"`

	Worktree *AgentWorktreeWish `json:"worktree,omitempty"`

	Fork *AgentFork `json:"fork,omitempty"`

	Question bool `json:"question,omitempty"`

	Recap string `json:"recap,omitempty"`

	Rewound bool `json:"rewound,omitempty"`

	SkillsOff []string `json:"skillsOff,omitempty"`

	Crew   string `json:"crew,omitempty"`
	Phones bool   `json:"phones,omitempty"`
	Pages  bool   `json:"pages,omitempty"`

	Devices  bool `json:"devices,omitempty"`
	Pictures bool `json:"pictures,omitempty"`

	Notifications bool `json:"notifications,omitempty"`

	Leaves bool `json:"leaves,omitempty"`
}

type AgentAttachment struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MediaType string `json:"mediaType"`
	SizeBytes int64  `json:"sizeBytes"`
	SHA256    string `json:"sha256"`
}

type AgentStarted struct {
	Instance string         `json:"instance"`
	Worktree *AgentWorktree `json:"worktree,omitempty"`

	Directory string `json:"directory,omitempty"`
}

type AgentSend struct {
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
	Text      string `json:"text"`
	MessageID string `json:"messageId,omitempty"`

	Attachments []AgentAttachment `json:"attachments,omitempty"`
}

type AgentStop struct {
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
}

type AgentWatch struct {
	SessionID string `json:"sessionId"`
}

type AgentInterrupt struct {
	SessionID   string `json:"sessionId"`
	Run         int64  `json:"run"`
	SeenThrough int64  `json:"seenThrough,omitempty"`
}

type AgentForget struct {
	SessionID string `json:"sessionId"`
}

type AgentEvent struct {
	Number      int64      `json:"number"`
	Run         int64      `json:"run"`
	Kind        string     `json:"kind"`
	Text        string     `json:"text,omitempty"`
	Tool        string     `json:"tool,omitempty"`
	Detail      string     `json:"detail,omitempty"`
	State       string     `json:"state,omitempty"`
	ResumeToken string     `json:"resumeToken,omitempty"`
	ApprovalID  string     `json:"approvalId,omitempty"`
	Interrupted bool       `json:"interrupted,omitempty"`
	WaitsUntil  *time.Time `json:"waitsUntil,omitempty"`
	Background  *int64     `json:"background,omitempty"`
	Attachments []string   `json:"attachments,omitempty"`
	MessageID   string     `json:"messageId,omitempty"`
	At          time.Time  `json:"at"`

	Call    string        `json:"call,omitempty"`
	Action  string        `json:"action,omitempty"`
	About   string        `json:"about,omitempty"`
	Changes []AgentChange `json:"changes,omitempty"`
	Room    *AgentRoom    `json:"room,omitempty"`

	Settings *AgentSettings `json:"settings,omitempty"`
	Running  *AgentRunning  `json:"running,omitempty"`
	Acting   *AgentActing   `json:"acting,omitempty"`
	Tasks    *AgentTasks    `json:"tasks,omitempty"`
	Loops    *AgentLoops    `json:"loops,omitempty"`
	IsTask   bool           `json:"isTask,omitempty"`

	HelperID string       `json:"helperId,omitempty"`
	Helper   *AgentHelper `json:"helper,omitempty"`

	Place *AgentAnswerPlace `json:"place,omitempty"`
	Said  *AgentPromptPlace `json:"said,omitempty"`

	Names []AgentNamedFile `json:"names,omitempty"`

	Unknown *AgentUnknown `json:"unknown,omitempty"`

	SuggestedMessage string `json:"suggestedMessage,omitempty"`

	ChecksAgain bool `json:"checksAgain,omitempty"`
}

type AgentEvents struct {
	SessionID string       `json:"sessionId"`
	Events    []AgentEvent `json:"events"`
}

type AgentReceipt struct {
	LastEvent int64 `json:"lastEvent"`
}

type AgentApproval struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
	Tool      string `json:"tool"`
	Summary   string `json:"summary"`

	AnswerSeconds int64 `json:"answerSeconds,omitempty"`
	Repeatable    bool  `json:"repeatable,omitempty"`

	Kind      string          `json:"kind,omitempty"`
	Questions []AgentQuestion `json:"questions,omitempty"`

	Helper *AgentHelperName `json:"helper,omitempty"`

	Command *AgentShellCommand `json:"command,omitempty"`
}

type AgentShellCommand struct {
	Line       string `json:"line"`
	Repository string `json:"repository,omitempty"`
	Main       string `json:"main"`
	Folder     string `json:"folder"`
}

type AgentDecision struct {
	Allowed    bool   `json:"allowed"`
	Reason     string `json:"reason,omitempty"`
	Expired    bool   `json:"expired,omitempty"`
	ForSession bool   `json:"forSession,omitempty"`

	Answers []AgentAnswer `json:"answers,omitempty"`
}

type AgentRun struct {
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
}

type AgentSync struct {
	Instance      string     `json:"instance"`
	Running       []AgentRun `json:"running"`
	KnowsMessages bool       `json:"knowsMessages,omitempty"`
	KnowsQueue    bool       `json:"knowsQueue,omitempty"`

	Kept []string `json:"kept,omitempty"`

	Tracked []string `json:"tracked,omitempty"`

	Known []AgentKnown `json:"known,omitempty"`
}

type AgentSyncResult struct {
	Stop   []AgentRun `json:"stop"`
	Forget []string   `json:"forget,omitempty"`
	Gone   []string   `json:"gone,omitempty"`
}

type FileExpect struct {
	SenderID   string     `json:"senderId"`
	SenderName string     `json:"senderName,omitempty"`
	Key        string     `json:"key"`
	Name       string     `json:"name"`
	SizeBytes  int64      `json:"sizeBytes"`
	SHA256     string     `json:"sha256"`
	Address    netip.Addr `json:"address"`
	Group      *FileGroup `json:"group,omitempty"`
	Folder     string     `json:"folder,omitempty"`
	Shelf      *FileShelf `json:"shelf,omitempty"`
}

const ShelfScreenshot = "screenshot"

type FileShelf struct {
	Kind    string    `json:"kind"`
	TakenAt time.Time `json:"takenAt"`
}

type FileGroup struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Count int32  `json:"count"`
}

type FileExpected struct {
	UploadID    string    `json:"uploadId"`
	Port        uint16    `json:"port"`
	SenderKey   string    `json:"senderKey"`
	ReceiverKey string    `json:"receiverKey"`
	ExpiresAt   time.Time `json:"expiresAt"`
	Shelved     bool      `json:"shelved,omitempty"`
}

type WaitingFile struct {
	FileID     string     `json:"fileId"`
	SenderID   string     `json:"senderId"`
	SenderName string     `json:"senderName,omitempty"`
	Key        string     `json:"key,omitempty"`
	Name       string     `json:"name"`
	SizeBytes  int64      `json:"sizeBytes"`
	SHA256     string     `json:"sha256"`
	Group      *FileGroup `json:"group,omitempty"`
	Folder     string     `json:"folder,omitempty"`
}

type FilesAfter struct {
	FileID string `json:"fileId,omitempty"`
}

type WaitingFiles struct {
	Items []WaitingFile `json:"items"`
	More  bool          `json:"more,omitempty"`
}

type FileDelivered struct {
	FileID  string `json:"fileId"`
	Problem string `json:"problem,omitempty"`
}

type FileReceived struct {
	SenderID   string `json:"senderId"`
	Key        string `json:"key"`
	Name       string `json:"name"`
	SizeBytes  int64  `json:"sizeBytes"`
	SecondsAgo int64  `json:"secondsAgo,omitempty"`

	Group *FileGroup `json:"group,omitempty"`
}
