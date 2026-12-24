package status

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

type HubStatus struct {
	Version      string        `json:"version"`
	StartedAt    time.Time     `json:"startedAt"`
	Disk         *HubDisk      `json:"disk,omitempty" doc:"The disk with the files. Absent when it cannot be measured"`
	Database     HubDatabase   `json:"database"`
	Storage      []HubStorage  `json:"storage,omitempty" nullable:"false" doc:"What takes the room on the disk of the hub, the largest first"`
	LastBackupAt *time.Time    `json:"lastBackupAt,omitempty" doc:"Absent when the hub knows of no backup"`
	Push         []PushWay     `json:"push" nullable:"false" doc:"The ways that are set up"`
	Computers    []HubComputer `json:"computers" nullable:"false"`
	Devices      []HubDevice   `json:"devices" nullable:"false" doc:"The devices that have told the hub something"`
	Text         string        `json:"text" doc:"All of this to read or to pass on. It has the names of devices, and no address, login, note or notification"`
}

type HubDisk struct {
	FreeBytes  int64 `json:"freeBytes"`
	TotalBytes int64 `json:"totalBytes"`
}

type HubDatabase struct {
	SizeBytes       int64           `json:"sizeBytes"`
	Connections     int32           `json:"connections" doc:"In use now"`
	MostConnections int32           `json:"mostConnections"`
	LargestTables   []DatabaseTable `json:"largestTables" nullable:"false"`
}

type DatabaseTable struct {
	Name      string `json:"name"`
	SizeBytes int64  `json:"sizeBytes" doc:"With its indexes"`
}

type HubStorage struct {
	Kind      string `json:"kind" enum:"files,backups,notifications,agents,jobs,notes,devices,audit,imports,changes,database" doc:"Files are their content, their thumbnails and what was attached for agents. Backups are what only a backup still holds. Changes are the log that the database writes before it changes a table. Database is everything else in it"`
	SizeBytes int64  `json:"sizeBytes" doc:"With the indexes"`
}

type PushWay struct {
	Name     string     `json:"name"`
	State    string     `json:"state" enum:"unknown,works,fails,refused"`
	WorkedAt *time.Time `json:"workedAt,omitempty" doc:"Since the start of the hub"`
}

type HubComputer struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Linked   bool   `json:"linked"`
}

type HubDevice struct {
	DeviceID        string     `json:"deviceId"`
	Name            string     `json:"name"`
	Online          bool       `json:"online"`
	AppVersion      string     `json:"appVersion,omitempty"`
	HeardAt         *time.Time `json:"heardAt,omitempty" doc:"Its last request since the start of the hub"`
	BatteryAt       *time.Time `json:"batteryAt,omitempty"`
	NotificationsAt *time.Time `json:"notificationsAt,omitempty" doc:"When it last reported its notifications, also when there were none"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-hub-status", http.MethodGet, "/hub/status", "hub", "How the hub is doing", http.StatusOK), s.get)
}
