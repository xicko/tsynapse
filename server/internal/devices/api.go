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
	Holding    bool      `json:"holding,omitempty" doc:"True while the device has power from outside and does not charge its battery, although it is not full. The reason is not known: a limit of the owner, a module, or heat"`
	MeasuredAt time.Time `json:"measuredAt"`
}

type DeviceConfig struct {
	Name               string `json:"name,omitempty" doc:"Chosen by the owner. It wins over the MagicDNS name in displayName"`
	BatterySyncEnabled bool   `json:"batterySyncEnabled"`
	AlertsEnabled      bool   `json:"alertsEnabled"`
	MACAddress         string `json:"macAddress,omitempty" doc:"Typed by the owner. It wins over networkCards"`
	ADBPort            int    `json:"adbPort,omitempty" doc:"Typed by the owner. It wins over foundAdbPort"`
	AgentUse           string `json:"agentUse" required:"false" enum:"ask,allow,never" doc:"What agents may do with the device. With ask they see it, and the owner is asked before they do something with it. With allow nobody is asked. With never it does not exist for them"`
	AlwaysOn           string `json:"alwaysOn" required:"false" enum:"automatic,yes,no" doc:"Whether the hub says that this computer is gone. With automatic it does so when the computer was on nearly all the time in its last 7 days"`
	Character          string `json:"character,omitempty" doc:"The small animal that stands for the device, for example penguin. The hub gives each device another one while there are enough. With none it has the picture of its kind. Missing until the hub gave one. A client shows the picture of its kind for a name that it does not know"`
	Language           string `json:"language,omitempty" doc:"The language that the app on the device shows, as a tag of BCP 47 like mn. What the hub writes to the device comes in it, or in English when the hub does not have it. Missing until an app told it"`
}

type Device struct {
	ID          string `json:"id" doc:"Tailscale's stable node id"`
	Name        string `json:"name" doc:"The MagicDNS name"`
	DisplayName string `json:"displayName" doc:"The name in the config, or the first label of the MagicDNS name"`
	Hostname    string `json:"hostname"`
	OS          string `json:"os"`
	OwnerLogin  string `json:"ownerLogin,omitempty"`

	BelongsToOther bool `json:"belongsToOther,omitempty" doc:"True when its owner may not use this hub. The hub does nothing to such a device by itself"`

	Addresses    []string     `json:"addresses" nullable:"false"`
	Tags         []string     `json:"tags" nullable:"false"`
	Online       bool         `json:"online" doc:"True when Tailscale sees it or its node is connected to the hub, unless it said that it goes to sleep or shuts down"`
	Current      bool         `json:"current" doc:"True for the device making the request"`
	AccessTaken  *TakenAccess `json:"accessTaken,omitempty" doc:"The hub refuses this phone and sends it no messages, until another device gives the access back. Missing while it has access"`
	AppLock      *AppLock     `json:"appLock,omitempty" doc:"The last time that another device asked for the lock of the app on this phone. Missing until one did"`
	LostLine     bool         `json:"lostLine,omitempty" doc:"True when Tailscale has called it offline for more than 5 minutes while its node is connected to the hub, or while it answers the hub as a phone, so it is online. Tailscale on it has lost its line to its own server then, and a restart of Tailscale there brings it back"`
	LastSeenAt   *time.Time   `json:"lastSeenAt,omitempty"`
	KeyExpiresAt *time.Time   `json:"keyExpiresAt,omitempty"`
	KeyExpired   bool         `json:"keyExpired,omitempty" doc:"The device left the tailnet, because its Tailscale key expired"`
	Battery      *Battery     `json:"battery,omitempty"`
	Config       DeviceConfig `json:"config"`

	Facts            *DeviceFacts  `json:"facts,omitempty" doc:"What the device says about itself. Missing until it did"`
	FoundADBPort     *FoundADBPort `json:"foundAdbPort,omitempty" doc:"The ADB port that was found automatically. It is used unless config.adbPort is set"`
	DebuggingIsOff   bool          `json:"wirelessDebuggingIsOff,omitempty" doc:"True for a phone that a computer may control, but not now, because Wireless debugging went off there"`
	DebuggingMayBeOn bool          `json:"wirelessDebuggingMayBeOn,omitempty" doc:"With wirelessDebuggingIsOff: the phone cannot tell for certain, because Android 17 hides the switch. Then it is off, or it has a port that the phone did not find"`
	LastWake         *Wake         `json:"lastWake,omitempty" doc:"The last attempt to wake it, for an hour"`
	HostsHub         bool          `json:"hostsHub,omitempty" doc:"True for the computer that the hub runs on. It always stays on, so it can be neither woken nor turned off"`
	Power            *Power        `json:"power,omitempty" doc:"What can be done with its power. Only while its node is connected and offers it, and never for the computer that the hub runs on"`
	PowerChange      *PowerChange  `json:"powerChange,omitempty" doc:"The last request to sleep, shut down or restart, until it is back or for fifteen minutes"`
	NetworkCards     []NetworkCard `json:"networkCards,omitempty" nullable:"false" doc:"Found automatically, the best one first. Waking uses them unless config.macAddress is set"`

	Place            *Place         `json:"place,omitempty" doc:"The real network it is on, or was on last while it is off. Only for a caller of its owner"`
	Connection       *Connection    `json:"connection,omitempty" doc:"How the hub reaches it. Only for a caller of its owner, and while it is online"`
	PhoneState       *PhoneState    `json:"phoneState,omitempty" doc:"The storage of a phone and since when it runs. Missing until its app told it. Only for a caller of its owner"`
	InUseSince       *time.Time     `json:"inUseSince,omitempty" doc:"Somebody uses it now, and began then. Missing while nobody does and while the hub does not know. Only for a caller of its owner, and while it is online"`
	ControlledBy     []Onlooker     `json:"controlledBy,omitempty" nullable:"false" doc:"Who watches or controls its screen now, the longest first. Missing while nobody does and while the hub does not know. Only for a caller of its owner"`
	WakeHelp         *WakeHelp      `json:"wakeHelp,omitempty" doc:"Who would wake it now. Only for a computer, and not for the one that the hub runs on"`
	WakeReadiness    *WakeReadiness `json:"wakeReadiness,omitempty" doc:"What its node read about being woken while it was on. Only for a computer, and not for the one that the hub runs on"`
	CannotWakeOthers bool           `json:"cannotWakeOthers,omitempty" doc:"Its system does not let its node use the local network, so it can send no signal that wakes another computer. Only a Mac has this, and only after its node said it"`
	ExitNode         bool           `json:"exitNode,omitempty" doc:"Other devices may send all their traffic through it"`
	OfferedNetworks  []string       `json:"offeredNetworks,omitempty" nullable:"false" doc:"Networks that other devices reach through it"`
	JoinedAt         *time.Time     `json:"joinedAt,omitempty" doc:"Since when it belongs to the tailnet"`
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
		AgentUse           *string `json:"agentUse,omitempty" enum:"ask,allow,never" doc:"Every device of the owner can make it stricter. Only one that may trust a computer can give agents more"`
		AlwaysOn           *string `json:"alwaysOn,omitempty" enum:"automatic,yes,no"`
		Character          *string `json:"character,omitempty" doc:"The name of an animal, or none for the picture of its kind" maxLength:"32" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$"`
		Language           *string `json:"language,omitempty" doc:"A tag of BCP 47 like mn. Told by the app on the device itself. An empty string removes it" maxLength:"35" pattern:"^$|^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$"`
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
		IsOff             bool  `json:"wirelessDebuggingIsOff,omitempty" doc:"True when Wireless debugging is off and the phone has no other way to open ADB"`
		MayBeOn           bool  `json:"wirelessDebuggingMayBeOn,omitempty" doc:"With wirelessDebuggingIsOff: Android hides the switch from the app, and no port was found"`
	}
}

type Me struct {
	Login       string `json:"login"`
	DisplayName string `json:"displayName"`
	DeviceID    string `json:"deviceId"`
	DeviceName  string `json:"deviceName"`
	HubID       string `json:"hubId" format:"uuid" doc:"Stays the same when the hub gets another address or moves with its database"`

	HubAddresses []string `json:"hubAddresses" required:"false" nullable:"false" doc:"Every address in the tailnet at which this hub answers, the usual one first and its MagicDNS name last. Another number can work while a VPN takes the usual one. Empty when the hub listens nowhere else than on its own computer"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-me", http.MethodGet, "/me", tag, "Read who the caller is", http.StatusOK), s.getMe)
	huma.Register(api, core.Operation("list-devices", http.MethodGet, "/devices", tag, "List the tailnet devices", http.StatusOK), s.listDevices)
	huma.Register(api, core.Operation("get-device", http.MethodGet, "/devices/{deviceId}", tag, "Read a device", http.StatusOK), s.getDevice)
	huma.Register(api, core.Operation("update-device-config", http.MethodPatch, "/devices/{deviceId}/config", tag, "Change a device config", http.StatusOK), s.updateConfig)
	huma.Register(api, core.Operation("update-place", http.MethodPatch, "/places/{placeId}", tag, "Name a place, or say whether it is home", http.StatusNoContent), s.patchPlace)
	huma.Register(api, core.Operation("get-presence", http.MethodGet, "/presence", tag, "Read whether the owner is at home", http.StatusOK), s.getPresence)
	huma.Register(api, core.Operation("update-presence", http.MethodPatch, "/presence", tag, "Say which phone the owner carries", http.StatusNoContent), s.patchPresence)
	huma.Register(api, core.Operation("put-activity", http.MethodPut, "/devices/{deviceId}/activity", tag, "Say whether somebody uses the calling device now", http.StatusNoContent), s.putActivity)
	huma.Register(api, core.Operation("report-battery", http.MethodPut, "/devices/{deviceId}/battery", tag, "Report the calling device battery", http.StatusNoContent), s.putBattery)
	huma.Register(api, core.Operation("report-phone-state", http.MethodPut, "/devices/{deviceId}/phone-state", tag, "Report the storage of the calling phone and how long it runs", http.StatusNoContent), s.putPhoneState)
	huma.Register(api, core.Operation("get-battery-history", http.MethodGet, "/devices/{deviceId}/battery-history", tag, "Read how the battery of a device went in the last 7 days. Only for its owner", http.StatusOK), s.batteryHistory)
	huma.Register(api, core.Operation("report-adb-port", http.MethodPut, "/devices/{deviceId}/adb-port", tag, "Report the ADB port of the calling device", http.StatusNoContent), s.putADBPort)
	huma.Register(api, core.Operation("ask-wireless-debugging", http.MethodPost, "/devices/{deviceId}/wireless-debugging", tag, "Send a phone a message that opens the page of Wireless debugging in the settings of Android there", http.StatusAccepted), s.postWirelessDebugging)
	huma.Register(api, core.Operation("report-facts", http.MethodPut, "/devices/{deviceId}/facts", tag, "Report what the calling device is", http.StatusNoContent), s.putFacts)
	huma.Register(api, core.Operation("list-sought-computers", http.MethodGet, "/devices/{deviceId}/neighbours", tag, "List the computers whose network card the calling phone can look for", http.StatusOK), s.getNeighbours)
	huma.Register(api, core.Operation("report-neighbours", http.MethodPut, "/devices/{deviceId}/neighbours", tag, "Report the network cards that the calling phone found beside it", http.StatusNoContent), s.putNeighbours)
	huma.Register(api, core.Operation("wake-device", http.MethodPost, "/devices/{deviceId}/wake", tag, "Send wake-on-LAN packets, then watch in lastWake whether the device comes online", http.StatusAccepted), s.postWake)
	huma.Register(api, core.Operation("take-device-access", http.MethodDelete, "/devices/{deviceId}/access", tag, "Refuse everything that a lost phone asks the hub, end what it has open, and send it no messages. Only its owner can do it, from another device", http.StatusNoContent), s.deleteAccess)
	huma.Register(api, core.Operation("give-device-access", http.MethodPut, "/devices/{deviceId}/access", tag, "Let a phone use the hub again", http.StatusNoContent), s.putAccess)
	huma.Register(api, core.Operation("lock-device-app", http.MethodPost, "/devices/{deviceId}/app-lock", tag, "Lock the app on a lost phone, then watch in appLock whether the phone did it. Only for its owner", http.StatusAccepted), s.postAppLock)
	huma.Register(api, core.Operation("answer-device-app-lock", http.MethodPut, "/devices/{deviceId}/app-lock", tag, "Say whether the app on the calling phone is locked", http.StatusNoContent), s.putAppLock)
	huma.Register(api, core.Operation("change-device-power", http.MethodPost, "/devices/{deviceId}/power", tag, "Put a computer to sleep, shut it down, restart it or lock it, then watch in powerChange whether it leaves", http.StatusAccepted), s.postPower)
}

func (s *Service) getMe(ctx context.Context, _ *core.Empty) (*core.Output[Me], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, huma.Error401Unauthorized("the caller is unknown")
	}
	hubID, err := s.HubID(ctx)
	if err != nil {
		return nil, err
	}
	return &core.Output[Me]{Body: Me{
		Login:       caller.Login,
		DisplayName: caller.DisplayName,
		DeviceID:    caller.DeviceID,
		DeviceName:  caller.DeviceName,
		HubID:       hubID,

		HubAddresses: s.hubAddresses(),
	}}, nil
}

func (s *Service) listDevices(ctx context.Context, _ *core.Empty) (*core.Output[DeviceList], error) {
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, err
	}
	seen, err := s.view(ctx)
	if err != nil {
		return nil, err
	}
	body := DeviceList{Items: make([]Device, 0, len(rows))}
	for _, row := range rows {
		body.Items = append(body.Items, s.toDevice(store.GetDeviceRow(row), seen))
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
	seen, err := s.view(ctx)
	if err != nil {
		return nil, err
	}
	return &core.Output[Device]{Body: s.toDevice(row, seen)}, nil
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
	if err := s.reportADBPort(ctx, input.DeviceID, reportedPort(input.Body)); err != nil {
		return nil, toProblem(err)
	}
	return &core.Empty{}, nil
}

func (s *Service) postWake(ctx context.Context, input *PathInput) (*core.Empty, error) {
	if err := s.Wake(ctx, input.DeviceID); err != nil {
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
