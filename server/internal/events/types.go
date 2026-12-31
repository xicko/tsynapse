package events

import "time"

type Type string

const (
	Ready                 Type = "ready"
	Heartbeat             Type = "heartbeat"
	DeviceUpdated         Type = "device.updated"
	DevicesSynced         Type = "devices.synced"
	NodeUpdated           Type = "node.updated"
	PresenceUpdated       Type = "presence.updated"
	NotificationCreated   Type = "notification.created"
	NotificationDeleted   Type = "notification.deleted"
	NotificationDismissed Type = "notification.dismissed"
	NoteCreated           Type = "note.created"
	NoteDeleted           Type = "note.deleted"
	NoteDelivered         Type = "note.delivered"
	JobUpdated            Type = "job.updated"
	SettingsUpdated       Type = "settings.updated"
	FileCreated           Type = "file.created"
	FileUpdated           Type = "file.updated"
	FileDeleted           Type = "file.deleted"
	FileGroupUpdated      Type = "file.group.updated"
	FileGroupDeleted      Type = "file.group.deleted"
	FileArrived           Type = "file.arrived"
	FileArrivalsCleared   Type = "file.arrivals.cleared"
	AgentSessionUpdated   Type = "agent.session.updated"
	AgentSessionDeleted   Type = "agent.session.deleted"
	AgentEventCreated     Type = "agent.event.created"
	AgentHelperUpdated    Type = "agent.helper.updated"
	AgentApprovalUpdated  Type = "agent.approval.updated"
	AgentAccountsUpdated  Type = "agent.accounts.updated"
	AgentLimitsUpdated    Type = "agent.limits.updated"
	AgentProjectUpdated   Type = "agent.project.updated"
	AgentClonesUpdated    Type = "agent.clones.updated"
	AgentTodosUpdated     Type = "agent.todos.updated"
	AgentArtifactsUpdated Type = "agent.artifacts.updated"
	TestPhonesUpdated     Type = "test-phones.updated"
	MockLocationUpdated   Type = "mock-location.updated"
	AppTrialUpdated       Type = "app-trial.updated"
	TagsUpdated           Type = "tags.updated"
	RulesUpdated          Type = "rules.updated"
	BackupsUpdated        Type = "backups.updated"
	FoldersUpdated        Type = "folders.updated"
	ExplorerJobUpdated    Type = "explorer.job.updated"
	ConsentsUpdated       Type = "consents.updated"
	ProblemUpdated        Type = "problem.updated"
	SecurityUpdated       Type = "security.updated"
	TerminalsUpdated      Type = "terminals.updated"
	ClipboardUpdated      Type = "clipboard.updated"
	MessageAnnounced      Type = "message.announced"
	MessageWithdrawn      Type = "message.withdrawn"
)

type ReadyData struct {
	Release          string `json:"release,omitempty"`
	HubID            string `json:"hubId,omitempty"`
	HeartbeatSeconds int    `json:"heartbeatSeconds"`
}

type DeviceData struct {
	DeviceID string `json:"deviceId"`
}

type NodeData struct {
	NodeID string `json:"nodeId"`
}

type NotificationData struct {
	NotificationID string `json:"notificationId"`
	DeviceID       string `json:"deviceId,omitempty"`
	HoldsCode      bool   `json:"holdsCode,omitempty"`
}

type NoteData struct {
	NoteID      string `json:"noteId"`
	DeviceID    string `json:"deviceId,omitempty"`
	RecipientID string `json:"recipientId,omitempty"`
}

type JobData struct {
	JobID string `json:"jobId"`
}

type ExplorerJobData struct {
	DeviceID string `json:"deviceId"`
	JobID    string `json:"jobId"`
	IsNews   bool   `json:"isNews,omitempty" doc:"It took long and ended, and nobody stopped it. The app in front says so, because a push message is left out there"`
}

type FileGroupData struct {
	GroupID string `json:"groupId"`
}

type FileData struct {
	FileID string `json:"fileId"`
}

type AgentSessionData struct {
	SessionID string               `json:"sessionId"`
	Numbers   *AgentSessionNumbers `json:"numbers,omitempty"`
}

type AgentSessionNumbers struct {
	LastSequence int64               `json:"lastSequence,omitempty"`
	UpdatedAt    *time.Time          `json:"updatedAt,omitempty"`
	Room         *AgentSessionRoom   `json:"room,omitempty"`
	Tokens       *AgentSessionTokens `json:"tokens,omitempty"`
}

type AgentSessionRoom struct {
	Used int64 `json:"used"`
	Size int64 `json:"size"`
}

type AgentSessionTokens struct {
	Input      int64 `json:"input"`
	CacheWrite int64 `json:"cacheWrite"`
	CacheRead  int64 `json:"cacheRead"`
	Output     int64 `json:"output"`
}

type AgentEventData struct {
	SessionID string `json:"sessionId"`
	Sequence  int64  `json:"sequence"`
}

type AgentHelperData struct {
	SessionID string `json:"sessionId"`
	Revision  int64  `json:"revision"`
}

type AgentApprovalData struct {
	ApprovalID string `json:"approvalId"`
	SessionID  string `json:"sessionId"`
}

type AgentProjectData struct {
	ProjectID string `json:"projectId"`
}

type AgentTodosData struct {
	SessionID string `json:"sessionId"`
}

type AgentArtifactsData struct {
	SessionID string `json:"sessionId"`
}
