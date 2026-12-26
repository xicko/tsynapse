package folders

import (
	"net/netip"

	"tailscale.com/net/tsaddr"
)

const (
	keptDays         = "30"
	fullLookSeconds  = 24 * 60 * 60
	noticedAfter     = 1
	freeRoomInGiga   = 1
	doNotTell        = -1
	withoutDiscovery = "dynamic"
)

const firstSettings = `<configuration version="51">
    <gui enabled="true" tls="false"><address>127.0.0.1:0</address></gui>
    <options>
        <listenAddress>tcp://127.0.0.1:0</listenAddress>
        <globalAnnounceEnabled>false</globalAnnounceEnabled>
        <localAnnounceEnabled>false</localAnnounceEnabled>
        <relaysEnabled>false</relaysEnabled>
        <natEnabled>false</natEnabled>
        <startBrowser>false</startBrowser>
        <urAccepted>-1</urAccepted>
        <crashReportingEnabled>false</crashReportingEnabled>
        <announceLANAddresses>false</announceLANAddresses>
        <autoUpgradeIntervalH>0</autoUpgradeIntervalH>
        <stunServer></stunServer>
    </options>
</configuration>
`

var ignored = "(?d).DS_Store\n(?d)Thumbs.db\n(?d)desktop.ini\n" + repository + "\n"

type options struct {
	ListenAddresses       []string `json:"listenAddresses"`
	GlobalAnnounceEnabled bool     `json:"globalAnnounceEnabled"`
	LocalAnnounceEnabled  bool     `json:"localAnnounceEnabled"`
	RelaysEnabled         bool     `json:"relaysEnabled"`
	NATEnabled            bool     `json:"natEnabled"`
	StartBrowser          bool     `json:"startBrowser"`
	UsageReports          int      `json:"urAccepted"`
	CrashReportingEnabled bool     `json:"crashReportingEnabled"`
	AutoUpgradeIntervalH  int      `json:"autoUpgradeIntervalH"`
}

type device struct {
	ID              string   `json:"deviceID"`
	Name            string   `json:"name,omitempty"`
	Addresses       []string `json:"addresses,omitempty"`
	AllowedNetworks []string `json:"allowedNetworks,omitempty"`
}

type sharedWith struct {
	ID string `json:"deviceID"`
}

type versioning struct {
	Type   string            `json:"type"`
	Params map[string]string `json:"params"`
}

type freeRoom struct {
	Value int    `json:"value"`
	Unit  string `json:"unit"`
}

type folder struct {
	ID               string       `json:"id"`
	Label            string       `json:"label"`
	Path             string       `json:"path"`
	Type             string       `json:"type"`
	Devices          []sharedWith `json:"devices"`
	RescanIntervalS  int          `json:"rescanIntervalS"`
	FSWatcherEnabled bool         `json:"fsWatcherEnabled"`
	FSWatcherDelayS  int          `json:"fsWatcherDelayS"`
	Paused           bool         `json:"paused"`
	Versioning       versioning   `json:"versioning"`
	MinDiskFree      freeRoom     `json:"minDiskFree"`
}

type setup struct {
	options options
	devices []device
	folders []folder
}

type network struct {
	ranges []netip.Prefix
}

func tailnet() network {
	return network{ranges: []netip.Prefix{tsaddr.CGNATRange(), tsaddr.TailscaleULARange()}}
}

func (n network) has(address netip.Addr) bool {
	for _, one := range n.ranges {
		if one.Contains(address) {
			return true
		}
	}
	return false
}

func (n network) names() []string {
	names := make([]string, 0, len(n.ranges))
	for _, one := range n.ranges {
		names = append(names, one.String())
	}
	return names
}

func (n network) peer(id, name, address string) device {
	peer := device{ID: id, Name: name, Addresses: []string{withoutDiscovery}, AllowedNetworks: n.names()}
	if at, err := netip.ParseAddrPort(address); err == nil && n.has(at.Addr()) {
		peer.Addresses = []string{"tcp://" + at.String()}
	}
	return peer
}

func listeningAt(address netip.AddrPort) options {
	chosen := options{ListenAddresses: []string{}, UsageReports: doNotTell}
	if address.IsValid() {
		chosen.ListenAddresses = append(chosen.ListenAddresses, "tcp://"+address.String())
	}
	return chosen
}

func equalFolder(id, name, path string, engines []string, isPaused bool) folder {
	made := folder{
		ID: id, Label: name, Path: path, Type: "sendreceive", Devices: []sharedWith{},
		RescanIntervalS: fullLookSeconds, FSWatcherEnabled: true, FSWatcherDelayS: noticedAfter, Paused: isPaused,
		Versioning:  versioning{Type: "trashcan", Params: map[string]string{"cleanoutDays": keptDays}},
		MinDiskFree: freeRoom{Value: freeRoomInGiga, Unit: "GB"},
	}
	for _, engine := range engines {
		made.Devices = append(made.Devices, sharedWith{ID: engine})
	}
	return made
}
