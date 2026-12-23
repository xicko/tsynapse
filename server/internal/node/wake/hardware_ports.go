package wake

import (
	"net"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func parseHardwarePorts(ports, details string, interfaces []networkInterface) []hardwareCard {
	mediums := parseInterfaceTypes(details)
	var cards []hardwareCard
	var name, device string
	for line := range strings.Lines(ports) {
		label, value, _ := strings.Cut(strings.TrimSpace(line), ": ")
		switch label {
		case "Hardware Port":
			name, device = value, ""
		case "Device":
			device = value
		case "Ethernet Address":
			address, err := net.ParseMAC(value)
			link, listed := linkNamed(interfaces, device)
			medium, physical := mediums[device]
			if err == nil && listed && physical {
				cards = append(cards, hardwareCard{name: name, medium: medium, address: address, links: []int{link}})
			}
		}
	}
	return cards
}

func parseInterfaceTypes(details string) map[string]nodelink.CardMedium {
	mediums := map[string]nodelink.CardMedium{}
	device := ""
	for line := range strings.Lines(details) {
		if !strings.HasPrefix(line, "\t") {
			device, _, _ = strings.Cut(line, ":")
			continue
		}
		kind, found := strings.CutPrefix(strings.TrimSpace(line), "type: ")
		switch {
		case !found:
		case kind == "Wi-Fi":
			mediums[device] = nodelink.MediumWireless
		case strings.HasSuffix(kind, "Ethernet"):
			mediums[device] = nodelink.MediumWired
		}
	}
	return mediums
}
