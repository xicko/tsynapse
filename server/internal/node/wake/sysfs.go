package wake

import (
	"io/fs"
	"net"
	"path"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const ethernetType = "1"

func parseNetworkClass(class fs.FS, permanent map[int]net.HardwareAddr) []hardwareCard {
	entries, err := fs.ReadDir(class, ".")
	if err != nil {
		return nil
	}
	var cards []hardwareCard
	for _, entry := range entries {
		if found, usable := readCard(class, entry.Name(), permanent); usable {
			cards = append(cards, found)
		}
	}
	return cards
}

func readCard(class fs.FS, name string, permanent map[int]net.HardwareAddr) (hardwareCard, bool) {
	link, err := strconv.Atoi(attribute(class, name, "ifindex"))
	if err != nil || !exists(class, name, "device") || attribute(class, name, "type") != ethernetType {
		return hardwareCard{}, false
	}
	found := hardwareCard{name: name, medium: nodelink.MediumWired, address: permanent[link], links: []int{link}}
	current := attribute(class, name, "address")
	if exists(class, name, "phy80211") || exists(class, name, "wireless") {
		found.medium = nodelink.MediumWireless
		if burnedIn := attribute(class, name, "phy80211/macaddress"); burnedIn != "" {
			current = burnedIn
		}
	}
	if len(found.address) == 0 {
		if found.address, err = net.ParseMAC(current); err != nil {
			return hardwareCard{}, false
		}
	}
	above := name
	for range 4 {
		above = path.Join(above, "master")
		master, err := strconv.Atoi(attribute(class, above, "ifindex"))
		if err != nil {
			break
		}
		found.links = append(found.links, master)
	}
	return found, true
}

func attribute(class fs.FS, name, file string) string {
	content, err := fs.ReadFile(class, path.Join(name, file))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}

func exists(class fs.FS, name, file string) bool {
	_, err := fs.Stat(class, path.Join(name, file))
	return err == nil
}
