package devices

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const tag = "devices"

type Battery struct {
	Level      int       `json:"level" minimum:"0" maximum:"100"`
	Charging   bool      `json:"charging" doc:"True while the device has power from outside, also when it is full or held at a limit"`
	MeasuredAt time.Time `json:"measuredAt"`
}

type DeviceConfig struct {
	Name               string `json:"name,omitempty" doc:"Chosen by the owner. It wins over the MagicDNS name in displayName"`
	BatterySyncEnabled bool   `json:"batterySyncEnabled"`
	AlertsEnabled      bool   `json:"alertsEnabled"`
	MACAddress         string `json:"macAddress,omitempty" doc:"Typed by the owner. It wins over networkCards"`
	ADBPort            int    `json:"adbPort,omitempty" doc:"Typed by the owner. It wins over foundAdbPort"`
}

type Device struct {
	ID           string       `json:"id" doc:"Tailscale's stable node id"`
	Name         string       `json:"name" doc:"The MagicDNS name"`
	DisplayName  string       `json:"displayName" doc:"The name in the config, or the first label of the MagicDNS name"`
	Hostname     string       `json:"hostname"`
	OS           string       `json:"os"`
	OwnerLogin   string       `json:"ownerLogin,omitempty"`
	Addresses    []string     `json:"addresses" nullable:"false"`
	Tags         []string     `json:"tags" nullable:"false"`
	Online       bool         `json:"online"`
	Current      bool         `json:"current" doc:"True for the device making the request"`
	LastSeenAt   *time.Time   `json:"lastSeenAt,omitempty"`
	KeyExpiresAt *time.Time   `json:"keyExpiresAt,omitempty"`
	KeyExpired   bool         `json:"keyExpired,omitempty" doc:"The device left the tailnet, because its Tailscale key expired"`
	Battery      *Battery     `json:"battery,omitempty"`
	Config       DeviceConfig `json:"config"`

	Facts        *DeviceFacts  `json:"facts,omitempty" doc:"What the device says about itself. Missing until it did"`
	FoundADBPort *FoundADBPort `json:"foundAdbPort,omitempty" doc:"The ADB port that was found automatically. It is used unless config.adbPort is set"`
	LastWake     *Wake         `json:"lastWake,omitempty" doc:"The last attempt to wake it, for an hour"`
	HostsHub     bool          `json:"hostsHub,omitempty" doc:"True for the computer that the hub runs on"`
	Power        *Power        `json:"power,omitempty" doc:"What can be done with its power. Only while its node is connected and offers it"`
	PowerChange  *PowerChange  `json:"powerChange,omitempty" doc:"The last request to sleep, shut down or restart, until it is back or for fifteen minutes"`
	NetworkCards []NetworkCard `json:"networkCards,omitempty" nullable:"false" doc:"Found automatically, the best one first. Waking uses them unless config.macAddress is set"`
}

type Wake struct {
	StartedAt  time.Time  `json:"startedAt"`
	FinishedAt *time.Time `json:"finishedAt,omitempty" doc:"Missing while the hub still waits for the device"`
	CameOnline bool       `json:"cameOnline"`
	Sure       bool       `json:"sure" doc:"True when a computer on the same network sent the packets. Otherwise they may have missed the device"`
}

type DeviceList struct {
	Items    []Device   `json:"items" nullable:"false"`
	SyncedAt *time.Time `json:"syncedAt,omitempty" doc:"When Tailscale last told the hub about the devices"`
	Outdated bool       `json:"outdated,omitempty" doc:"The hub has not heard from Tailscale for minutes, so what is online may be wrong"`
}

type PathInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

type UpdateDeviceConfigInput struct {
	PathInput
	Body struct {
		Name               *string `json:"name,omitempty" doc:"An empty string removes it" maxLength:"64"`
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

type ReportADBPortInput struct {
	PathInput
	Body struct {
		Port              int32 `json:"port" minimum:"0" maximum:"65535" doc:"Zero when ADB is closed"`
		WirelessDebugging bool  `json:"wirelessDebugging,omitempty" doc:"True for the port of Android's Wireless debugging"`
	}
}

type Me struct {
	Login       string `json:"login"`
	DisplayName string `json:"displayName"`
	DeviceID    string `json:"deviceId"`
	DeviceName  string `json:"deviceName"`
	HubID       string `json:"hubId" format:"uuid" doc:"Stays the same when the hub gets another address or moves with its database"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-me", http.MethodGet, "/me", tag, "Read who the caller is", http.StatusOK), s.getMe)
	huma.Register(api, core.Operation("list-devices", http.MethodGet, "/devices", tag, "List the tailnet devices", http.StatusOK), s.listDevices)
	huma.Register(api, core.Operation("get-device", http.MethodGet, "/devices/{deviceId}", tag, "Read a device", http.StatusOK), s.getDevice)
	huma.Register(api, core.Operation("update-device-config", http.MethodPatch, "/devices/{deviceId}/config", tag, "Change a device config", http.StatusOK), s.updateConfig)
	huma.Register(api, core.Operation("report-battery", http.MethodPut, "/devices/{deviceId}/battery", tag, "Report the calling device battery", http.StatusNoContent), s.putBattery)
	huma.Register(api, core.Operation("report-adb-port", http.MethodPut, "/devices/{deviceId}/adb-port", tag, "Report the ADB port of the calling device", http.StatusNoContent), s.putADBPort)
	huma.Register(api, core.Operation("report-facts", http.MethodPut, "/devices/{deviceId}/facts", tag, "Report what the calling device is", http.StatusNoContent), s.putFacts)
	huma.Register(api, core.Operation("list-sought-computers", http.MethodGet, "/devices/{deviceId}/neighbours", tag, "List the computers whose network card the calling phone can look for", http.StatusOK), s.getNeighbours)
	huma.Register(api, core.Operation("report-neighbours", http.MethodPut, "/devices/{deviceId}/neighbours", tag, "Report the network cards that the calling phone found beside it", http.StatusNoContent), s.putNeighbours)
	huma.Register(api, core.Operation("wake-device", http.MethodPost, "/devices/{deviceId}/wake", tag, "Send wake-on-LAN packets, then watch in lastWake whether the device comes online", http.StatusAccepted), s.postWake)
	huma.Register(api, core.Operation("change-device-power", http.MethodPost, "/devices/{deviceId}/power", tag, "Put a computer to sleep, shut it down, restart it or lock it, then watch in powerChange whether it leaves", http.StatusAccepted), s.postPower)
}

func (s *Service) getMe(ctx context.Context, _ *core.Empty) (*core.Output[Me], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, huma.Error401Unauthorized("the caller is unknown")
	}
	hubID, err := s.hubID(ctx)
	if err != nil {
		return nil, err
	}
	return &core.Output[Me]{Body: Me{
		Login:       caller.Login,
		DisplayName: caller.DisplayName,
		DeviceID:    caller.DeviceID,
		DeviceName:  caller.DeviceName,
		HubID:       hubID,
	}}, nil
}

func (s *Service) listDevices(ctx context.Context, _ *core.Empty) (*core.Output[DeviceList], error) {
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, err
	}
	found, err := s.queries.ListCards(ctx, "")
	if err != nil {
		return nil, err
	}
	cards := map[string][]store.DeviceCard{}
	for _, card := range found {
		cards[card.DeviceID] = append(cards[card.DeviceID], card)
	}
	wakes, err := s.wakes(ctx)
	if err != nil {
		return nil, err
	}
	caller, _ := identity.FromContext(ctx)
	body := DeviceList{Items: make([]Device, 0, len(rows))}
	for _, row := range rows {
		body.Items = append(body.Items, s.toDevice(store.GetDeviceRow(row), cards[row.Device.ID], caller, wakes))
		if body.SyncedAt == nil || row.Device.SyncedAt.After(*body.SyncedAt) {
			body.SyncedAt = &row.Device.SyncedAt
		}
	}
	body.Outdated = body.SyncedAt != nil && s.isOutdated(*body.SyncedAt)
	return &core.Output[DeviceList]{Body: body}, nil
}

func (s *Service) getDevice(ctx context.Context, input *PathInput) (*core.Output[Device], error) {
	row, err := s.find(ctx, input.DeviceID)
	if err != nil {
		return nil, toProblem(err)
	}
	cards, err := s.queries.ListCards(ctx, row.Device.ID)
	if err != nil {
		return nil, err
	}
	wakes, err := s.wakes(ctx)
	if err != nil {
		return nil, err
	}
	caller, _ := identity.FromContext(ctx)
	return &core.Output[Device]{Body: s.toDevice(row, cards, caller, wakes)}, nil
}

func (s *Service) updateConfig(ctx context.Context, input *UpdateDeviceConfigInput) (*core.Output[DeviceConfig], error) {
	config, err := s.changeConfig(ctx, input)
	if err != nil {
		return nil, toProblem(err)
	}
	return &core.Output[DeviceConfig]{Body: config}, nil
}

func (s *Service) putBattery(ctx context.Context, input *ReportBatteryInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	if err := s.ReportBattery(ctx, input.DeviceID, nodelink.BatteryReport(input.Body)); err != nil {
		return nil, toProblem(err)
	}
	return &core.Empty{}, nil
}

func (s *Service) putADBPort(ctx context.Context, input *ReportADBPortInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	if err := s.reportADBPort(ctx, input.DeviceID, input.Body.Port, input.Body.WirelessDebugging); err != nil {
		return nil, toProblem(err)
	}
	return &core.Empty{}, nil
}

func (s *Service) postWake(ctx context.Context, input *PathInput) (*core.Empty, error) {
	if err := s.wake(ctx, input.DeviceID); err != nil {
		return nil, toProblem(err)
	}
	return &core.Empty{}, nil
}

func toProblem(err error) error {
	switch {
	case errors.Is(err, core.ErrNotFound):
		return huma.Error404NotFound("this device is not on the tailnet")
	case errors.Is(err, errBatterySyncOff):
		return huma.Error409Conflict(errBatterySyncOff.Error())
	case errors.Is(err, errInvalidBattery):
		return huma.Error422UnprocessableEntity(errInvalidBattery.Error())
	case errors.Is(err, errFutureBattery):
		return huma.Error422UnprocessableEntity(errFutureBattery.Error())
	default:
		return err
	}
}

func (s *Service) toDevice(row store.GetDeviceRow, cards []store.DeviceCard, caller identity.Caller, wakes bool) Device {
	device := Device{
		ID:           row.Device.ID,
		Name:         row.Device.Name,
		DisplayName:  toCoreDevice(row).DisplayName(),
		Hostname:     row.Device.Hostname,
		OS:           row.Device.Os,
		OwnerLogin:   row.Device.OwnerLogin,
		Addresses:    make([]string, 0, len(row.Device.Addresses)),
		Tags:         row.Device.Tags,
		Online:       row.Device.Online && !s.power.isGone(row.Device.ID),
		Current:      row.Device.ID == caller.DeviceID,
		LastSeenAt:   row.Device.LastSeenAt,
		KeyExpiresAt: row.Device.KeyExpiresAt,
		KeyExpired:   row.Device.KeyExpired,
		Config:       toConfig(row),
		Facts:        toFacts(row),
		FoundADBPort: toFoundADBPort(row),
		LastWake:     toWake(row, s.dependencies.Now()),
		HostsHub:     s.hostsHub(row.Device.ID),
		Power:        s.toPower(row, cards, wakes),
		PowerChange:  s.toPowerChange(row.Device.ID),
		NetworkCards: toCards(cards),
	}
	for _, address := range row.Device.Addresses {
		device.Addresses = append(device.Addresses, address.String())
	}
	if row.BatteryLevel != nil && row.BatteryCharging != nil && row.BatteryMeasuredAt != nil {
		device.Battery = &Battery{
			Level:      int(*row.BatteryLevel),
			Charging:   *row.BatteryCharging,
			MeasuredAt: *row.BatteryMeasuredAt,
		}
	}
	return device
}
