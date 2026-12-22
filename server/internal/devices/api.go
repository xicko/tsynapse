package devices

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "devices"

type Battery struct {
	Level      int       `json:"level" minimum:"0" maximum:"100"`
	Charging   bool      `json:"charging"`
	MeasuredAt time.Time `json:"measuredAt"`
}

type DeviceConfig struct {
	BatterySyncEnabled bool   `json:"batterySyncEnabled"`
	AlertsEnabled      bool   `json:"alertsEnabled"`
	MACAddress         string `json:"macAddress,omitempty" doc:"Needed for wake-on-LAN"`
	ADBPort            int    `json:"adbPort,omitempty" doc:"The wireless debugging port"`
}

type Device struct {
	ID           string       `json:"id" doc:"Tailscale's stable node id"`
	Name         string       `json:"name" doc:"The MagicDNS name"`
	DisplayName  string       `json:"displayName" doc:"The first label of the MagicDNS name"`
	Hostname     string       `json:"hostname"`
	OS           string       `json:"os"`
	OwnerLogin   string       `json:"ownerLogin,omitempty"`
	Addresses    []string     `json:"addresses" nullable:"false"`
	Tags         []string     `json:"tags" nullable:"false"`
	Online       bool         `json:"online"`
	Current      bool         `json:"current" doc:"True for the device making the request"`
	LastSeenAt   *time.Time   `json:"lastSeenAt,omitempty"`
	KeyExpiresAt *time.Time   `json:"keyExpiresAt,omitempty"`
	Battery      *Battery     `json:"battery,omitempty"`
	Config       DeviceConfig `json:"config"`
}

type DeviceList struct {
	Items []Device `json:"items" nullable:"false"`
}

type PathInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

type UpdateDeviceConfigInput struct {
	PathInput
	Body struct {
		BatterySyncEnabled *bool   `json:"batterySyncEnabled,omitempty"`
		AlertsEnabled      *bool   `json:"alertsEnabled,omitempty"`
		MACAddress         *string `json:"macAddress,omitempty" doc:"An empty string removes it" pattern:"^$|^([0-9A-Fa-f]{2}[:-]){5}[0-9A-Fa-f]{2}$"`
		ADBPort            *int    `json:"adbPort,omitempty" doc:"Zero removes it" minimum:"0" maximum:"65535"`
	}
}

type ReportBatteryInput struct {
	PathInput
	Body Battery
}

type Me struct {
	Login       string `json:"login"`
	DisplayName string `json:"displayName"`
	DeviceID    string `json:"deviceId"`
	DeviceName  string `json:"deviceName"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-me", http.MethodGet, "/me", tag, "Read who the caller is", http.StatusOK), core.NotImplemented[core.Empty, core.Output[Me]])
	huma.Register(api, core.Operation("list-devices", http.MethodGet, "/devices", tag, "List the tailnet devices", http.StatusOK), core.NotImplemented[core.Empty, core.Output[DeviceList]])
	huma.Register(api, core.Operation("get-device", http.MethodGet, "/devices/{deviceId}", tag, "Read a device", http.StatusOK), core.NotImplemented[PathInput, core.Output[Device]])
	huma.Register(api, core.Operation("update-device-config", http.MethodPatch, "/devices/{deviceId}/config", tag, "Change a device config", http.StatusOK), core.NotImplemented[UpdateDeviceConfigInput, core.Output[DeviceConfig]])
	huma.Register(api, core.Operation("report-battery", http.MethodPut, "/devices/{deviceId}/battery", tag, "Report the calling device battery", http.StatusNoContent), core.NotImplemented[ReportBatteryInput, core.Empty])
	huma.Register(api, core.Operation("wake-device", http.MethodPost, "/devices/{deviceId}/wake", tag, "Send a wake-on-LAN packet from every capable node", http.StatusAccepted), core.NotImplemented[PathInput, core.Empty])
}
