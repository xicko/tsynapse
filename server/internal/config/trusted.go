package config

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	open        = []nodelink.Capability{nodelink.CapabilityBattery, nodelink.CapabilityWake, nodelink.CapabilityPower, nodelink.CapabilityNotifications, nodelink.CapabilityFiles}
	restricted  = []nodelink.Capability{nodelink.CapabilityADB, nodelink.CapabilityTerminal, nodelink.CapabilityAgent, nodelink.CapabilityFolders, nodelink.CapabilityExplorer, nodelink.CapabilityCamera}
	trustable   = append(slices.Clone(restricted), backuplink.Capability)
	deviceID    = regexp.MustCompile(`^(n[0-9A-Za-z]+[A-Z]|[0-9]+)$`)
	magicDNS    = regexp.MustCompile(`^[0-9a-z-]+(\.[0-9a-z-]+)+$`)
	errNoDevice = errors.New("is neither a device id such as nTESTa1CNTRL nor a full MagicDNS name such as laptop.example.ts.net")
	errAddress  = errors.New("is an address, use the device id or the full MagicDNS name")
)

func Capabilities() []string {
	names := make([]string, 0, len(open)+len(restricted))
	for _, capability := range slices.Concat(open, restricted) {
		names = append(names, string(capability))
	}
	return names
}

func (n Node) UnknownCapabilities() []string {
	known := Capabilities()
	return slices.DeleteFunc(slices.Clone(n.Capabilities), func(name string) bool { return slices.Contains(known, name) })
}

func namesIn(list []string) []string {
	names := make([]string, 0, len(list))
	for _, name := range list {
		if name = strings.ToLower(strings.TrimSpace(name)); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func NeedsTrust(capability string) bool {
	return slices.Contains(restricted, nodelink.Capability(capability))
}

type TrustedNodes map[nodelink.Capability]Trusted

type Trusted struct {
	IDs   []string
	Names []string
}

func (n *TrustedNodes) UnmarshalText(text []byte) error {
	trusted, err := parseTrustedNodes(string(text))
	if err != nil {
		return err
	}
	*n = trusted
	return nil
}

func parseTrustedNodes(list string) (TrustedNodes, error) {
	trusted := TrustedNodes{}
	for pair := range strings.SplitSeq(list, ",") {
		kind, device, _ := strings.Cut(pair, ":")
		capability, device := nodelink.Capability(strings.ToLower(strings.TrimSpace(kind))), strings.TrimSpace(device)
		if capability == "" || device == "" {
			return nil, fmt.Errorf("%q is not a capability:node pair", pair)
		}
		if !slices.Contains(trustable, capability) {
			return nil, fmt.Errorf("%q is not one of %v", kind, trustable)
		}
		if err := trusted.add(capability, device); err != nil {
			return nil, fmt.Errorf("%q %w", device, err)
		}
	}
	return trusted, nil
}

func (n TrustedNodes) add(capability nodelink.Capability, device string) error {
	if _, err := netip.ParseAddr(device); err == nil {
		return errAddress
	}
	nodes := n[capability]
	name := strings.ToLower(strings.TrimSuffix(device, "."))
	switch {
	case deviceID.MatchString(device):
		nodes.IDs = append(nodes.IDs, device)
	case magicDNS.MatchString(name):
		nodes.Names = append(nodes.Names, name)
	default:
		return errNoDevice
	}
	n[capability] = nodes
	return nil
}
