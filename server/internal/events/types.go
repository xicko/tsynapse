package events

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
	AgentTodosUpdated     Type = "agent.todos.updated"
	TestPhonesUpdated     Type = "test-phones.updated"
	TagsUpdated           Type = "tags.updated"
	BackupsUpdated        Type = "backups.updated"
	FoldersUpdated        Type = "folders.updated"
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
}

type NoteData struct {
	NoteID   string `json:"noteId"`
	DeviceID string `json:"deviceId,omitempty"`
}

type JobData struct {
	JobID string `json:"jobId"`
}

type FileGroupData struct {
	GroupID string `json:"groupId"`
}

type FileData struct {
	FileID string `json:"fileId"`
}

type AgentSessionData struct {
	SessionID string `json:"sessionId"`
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
