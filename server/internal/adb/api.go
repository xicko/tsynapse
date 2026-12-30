package adb

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const tag = "adb"

type ADBConnection struct {
	DeviceID string `json:"deviceId,omitempty" doc:"Absent when the serial is not a tailnet device, and until a phone on a cable has proved which one it is"`
	NodeID   string `json:"nodeId" doc:"The node that holds the connection"`
	Serial   string `json:"serial"`
	State    string `json:"state" enum:"device,offline,unauthorized,other"`
	Model    string `json:"model,omitempty"`
	Cable    bool   `json:"cable,omitempty" doc:"The device is on the cable of this computer, so no port is needed"`

	Fingerprint string `json:"fingerprint,omitempty" doc:"What the phone shows as the fingerprint of this computer while it asks whether to allow it"`
}

type ADBConnectionList struct {
	Items []ADBConnection `json:"items" nullable:"false"`
}

type PathInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

type RunADBInput struct {
	PathInput
	Body struct {
		Arguments []string `json:"arguments" minItems:"1" maxItems:"64" doc:"The arguments after adb, one item each"`
	}
}

type ADBResult struct {
	NodeID    string `json:"nodeId"`
	ExitCode  int    `json:"exitCode"`
	Output    string `json:"output"`
	Truncated bool   `json:"truncated" doc:"Something in the middle of the output is left out. A node of an older version leaves out the end"`
	TimedOut  bool   `json:"timedOut,omitempty" doc:"The command was stopped after 30 seconds, and output holds what it printed until then"`
}

type UnlockDeviceInput struct {
	PathInput
	Body struct {
		PIN string `json:"pin" minLength:"4" maxLength:"64" pattern:"^[0-9A-Za-z]+$" writeOnly:"true"`
	}
}

type PairADBInput struct {
	PathInput
	Body struct {
		NodeID string `json:"nodeId" maxLength:"64" doc:"The computer to pair, one of those that the hub lists for the device"`
		Port   uint16 `json:"port" minimum:"1" maximum:"65535" doc:"The port in the window with the code, not the one of Wireless debugging itself"`
		Code   string `json:"code" minLength:"6" maxLength:"6" pattern:"^[0-9]{6}$" writeOnly:"true"`
	}
}

type ADBPairing struct {
	NodeID       string `json:"nodeId" doc:"The computer that the device knows now"`
	InItsNetwork bool   `json:"inItsNetwork,omitempty" doc:"The device did not answer over Tailscale, so the computer paired it in the network that both are in"`
}

type ADBPairingComputer struct {
	NodeID      string `json:"nodeId"`
	DisplayName string `json:"displayName"`
}

type ADBPairingComputerList struct {
	Items []ADBPairingComputer `json:"items" nullable:"false"`
}

type ProveCableInput struct {
	Body struct {
		Word string `json:"word" minLength:"1" maxLength:"64" writeOnly:"true"`
	}
}

type DeviceInputInput struct {
	PathInput
	Body struct {
		Kind     string `json:"kind" enum:"key,text,tap,swipe"`
		Key      string `json:"key,omitempty" pattern:"^[A-Z0-9_]{1,40}$" doc:"An Android key event name or number"`
		Text     string `json:"text,omitempty" maxLength:"1000"`
		X        int    `json:"x,omitempty" minimum:"0" maximum:"10000"`
		Y        int    `json:"y,omitempty" minimum:"0" maximum:"10000"`
		ToX      int    `json:"toX,omitempty" minimum:"0" maximum:"10000"`
		ToY      int    `json:"toY,omitempty" minimum:"0" maximum:"10000"`
		Duration int    `json:"durationMs,omitempty" minimum:"0" maximum:"10000"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	unlock := core.Operation("unlock-device", http.MethodPost, "/devices/{deviceId}/adb/unlock", tag, "Unlock an Android device", http.StatusNoContent)
	unlock.Middlewares = huma.Middlewares{hideRejected(api, "send a PIN of 4 to 64 letters or digits")}
	pair := core.Operation("pair-adb", http.MethodPost, "/devices/{deviceId}/adb/pair", tag, "Pair a computer with the Wireless debugging of an Android device", http.StatusOK)
	pair.Description = "The hub uses exactly the computer that is named. When the device does not answer over Tailscale and the computer is in the same network, it tries the device there. The code and the port are the ones that Android shows under \"Pair device with pairing code\"."
	pairing := core.Operation("list-adb-pairing-computers", http.MethodGet, "/devices/{deviceId}/adb/pair", tag, "List the computers that can be paired with an Android device", http.StatusOK)
	pairing.Description = "Trusted and connected ones, the best one first. Those that the device already knows come last."
	pair.Middlewares = huma.Middlewares{hideRejected(api, "send the computer, and the 6 digits and the port that the device shows")}

	prove := core.Operation("prove-adb-cable", http.MethodPost, proofPath, tag, "Prove which device is on a cable", http.StatusNoContent)
	prove.Description = "Sent by the phone itself, not by an app. The hub has a phone on the cable of a computer repeat a word here, and believes only the device that Tailscale names for the connection. A word counts once and for a few seconds."

	list := core.Operation("list-adb-connections", http.MethodGet, "/adb/connections", tag, "List ADB connections across nodes", http.StatusOK)
	list.Description = "A phone on a cable is in it while the computer uses the cable."
	check := core.Operation("check-adb-cables", http.MethodPost, "/adb/cable-checks", tag, "Look for phones on the cables of all computers, and list the ADB connections", http.StatusOK)
	check.Description = "A look can take the cable from another program for about 10 minutes, so an app asks for it only when somebody has to choose a phone, and not again and again."

	typing := core.Operation("send-device-input", http.MethodPost, "/devices/{deviceId}/adb/input", tag, "Press a key, type, tap or swipe", http.StatusNoContent)
	typing.Middlewares = huma.Middlewares{hideRejected(api, "send a key, a text of up to 1,000 characters, or places between 0 and 10,000")}

	huma.Register(api, list, s.list)
	huma.Register(api, check, s.checkCables)
	huma.Register(api, core.Operation("connect-adb", http.MethodPost, "/devices/{deviceId}/adb/connect", tag, "Connect ADB to a device over the tailnet", http.StatusOK), s.connectDevice)
	huma.Register(api, core.Operation("run-adb", http.MethodPost, "/devices/{deviceId}/adb/commands", tag, "Run an ADB command", http.StatusOK), s.run)
	huma.Register(api, unlock, s.unlock)
	huma.Register(api, pairing, s.listPairing)
	huma.Register(api, pair, s.pair)
	huma.Register(api, prove, s.hearProof)
	huma.Register(api, typing, s.sendInput)
	huma.Register(api, core.Operation("list-device-apps", http.MethodGet, "/devices/{deviceId}/apps", tag, "List the apps on an Android device", http.StatusOK), s.listApps)
	huma.Register(api, core.Operation("act-on-device-app", http.MethodPost, "/devices/{deviceId}/apps/{package}/actions", tag, "Open, stop, show or uninstall an app", http.StatusNoContent), s.actOnApp)
}

func (s *Service) list(ctx context.Context, _ *struct{}) (*core.Output[ADBConnectionList], error) {
	return s.listAfter(ctx, nodelink.ADBList{})
}

func (s *Service) checkCables(ctx context.Context, _ *struct{}) (*core.Output[ADBConnectionList], error) {
	return s.listAfter(ctx, nodelink.ADBList{LooksForCables: true})
}

func (s *Service) listAfter(ctx context.Context, search nodelink.ADBList) (*core.Output[ADBConnectionList], error) {
	connections, err := s.connections(ctx, search)
	if err != nil {
		return nil, err
	}
	return &core.Output[ADBConnectionList]{Body: ADBConnectionList{Items: connections}}, nil
}

func (s *Service) connectDevice(ctx context.Context, input *PathInput) (*core.Output[ADBConnection], error) {
	device, err := s.find(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	connection, err := s.connect(ctx, device)
	s.record(ctx, "adb.connect", device.deviceID, outcomeOf(err))
	if err != nil {
		return nil, err
	}
	return &core.Output[ADBConnection]{Body: connection}, nil
}
