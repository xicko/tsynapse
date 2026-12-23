package wake

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const ethernet = net.FlagUp | net.FlagBroadcast | net.FlagMulticast | net.FlagRunning

func hardwareAddress(t *testing.T, text string) net.HardwareAddr {
	t.Helper()
	address, err := net.ParseMAC(text)
	if err != nil {
		t.Fatal(err)
	}
	return address
}

func link(t *testing.T, index int, name, address string, networks ...string) networkInterface {
	t.Helper()
	found := networkInterface{index: index, name: name, flags: ethernet}
	if address != "" {
		found.address = hardwareAddress(t, address)
	}
	for _, text := range networks {
		found.networks = append(found.networks, netip.MustParsePrefix(text))
	}
	return found
}

func describe(cards []card) []string {
	var lines []string
	for _, found := range cards {
		for _, network := range found.networks {
			line := fmt.Sprintf("%s %s %s %s %s", found.name, found.medium, found.address, network.address, network.router)
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines
}

const hardwarePorts = `
Hardware Port: Ethernet
Device: en0
Ethernet Address: 00:00:5e:00:53:01

Hardware Port: Ethernet Adapter (en5)
Device: en5
Ethernet Address: 00:00:5e:00:53:05

Hardware Port: USB 10/100/1000 LAN
Device: en9
Ethernet Address: 00:00:5e:00:53:09

Hardware Port: Thunderbolt Bridge
Device: bridge0
Ethernet Address: 00:00:5e:00:53:20

Hardware Port: Wi-Fi
Device: en1
Ethernet Address: 00:00:5e:00:53:11

Hardware Port: Thunderbolt 1
Device: en2
Ethernet Address: 00:00:5e:00:53:21

VLAN Configurations
===================
`

const interfaceDetails = `lo0: flags=8049<UP,LOOPBACK,RUNNING,MULTICAST> mtu 16384 index 1
	inet 127.0.0.1 netmask 0xff000000
en0: flags=8863<UP,BROADCAST,SMART,RUNNING,SIMPLEX,MULTICAST> mtu 1500 index 11
	ether 00:00:5e:00:53:01
	status: active
	type: Ethernet
en5: flags=8863<UP,BROADCAST,SMART,RUNNING,SIMPLEX,MULTICAST> mtu 1500 index 12
	status: inactive
	type: USB Ethernet
en9: flags=8863<UP,BROADCAST,SMART,RUNNING,SIMPLEX,MULTICAST> mtu 1500 index 13
	status: active
	type: USB Ethernet
en2: flags=8963<UP,BROADCAST,SMART,RUNNING,PROMISC,SIMPLEX,MULTICAST> mtu 1500 index 15
	type: IP over Thunderbolt
en1: flags=8863<UP,BROADCAST,SMART,RUNNING,SIMPLEX,MULTICAST> mtu 1500 index 19
	ether 02:00:5e:00:53:77
	type: Wi-Fi
bridge0: flags=8863<UP,BROADCAST,SMART,RUNNING,SIMPLEX,MULTICAST> mtu 1500 index 20
	status: inactive
`

func TestCardsOfAMac(t *testing.T) {
	t.Parallel()
	interfaces := []networkInterface{
		link(t, 11, "en0", "00:00:5e:00:53:01", "192.0.2.17/24"),
		link(t, 12, "en5", "00:00:5e:00:53:05"),
		link(t, 13, "en9", "00:00:5e:00:53:09", "169.254.7.7/16"),
		link(t, 15, "en2", "00:00:5e:00:53:21", "198.51.100.2/24"),
		link(t, 19, "en1", "02:00:5e:00:53:77", "192.0.2.18/24"),
		link(t, 20, "bridge0", "00:00:5e:00:53:20", "203.0.113.1/24"),
	}
	found := survey{
		cards:      parseHardwarePorts(hardwarePorts, interfaceDetails, interfaces),
		interfaces: interfaces,
		gateways:   []gateway{{link: 11, address: netip.MustParseAddr("192.0.2.1")}},
		neighbours: []neighbour{
			{link: 19, address: netip.MustParseAddr("192.0.2.1"), hardware: hardwareAddress(t, "00:00:5e:00:53:fe")},
			{link: 11, address: netip.MustParseAddr("192.0.2.1"), hardware: hardwareAddress(t, "00:00:5e:00:53:ff")},
		},
	}
	want := []string{
		"Ethernet wired 00:00:5e:00:53:01 192.0.2.17/24 00:00:5e:00:53:ff",
		"Wi-Fi wireless 00:00:5e:00:53:11 192.0.2.18/24",
	}
	if got := describe(found.usable()); !slices.Equal(got, want) {
		t.Fatalf("cards = %q, want %q", got, want)
	}
}

func networkClass(devices map[string]map[string]string) fstest.MapFS {
	class := fstest.MapFS{}
	for device, files := range devices {
		for name, content := range files {
			class[device+"/"+name] = &fstest.MapFile{Data: []byte(content + "\n")}
		}
	}
	return class
}

func TestCardsOfALinuxServer(t *testing.T) {
	t.Parallel()
	class := networkClass(map[string]map[string]string{
		"lo":      {"ifindex": "1", "type": "772", "address": "00:00:00:00:00:00"},
		"enp3s0":  {"ifindex": "2", "type": "1", "address": "00:00:5e:00:53:01", "device/vendor": "0x8086"},
		"wlan0":   {"ifindex": "3", "type": "1", "address": "02:00:5e:00:53:77", "device/vendor": "0x8086", "phy80211/macaddress": "00:00:5e:00:53:11"},
		"docker0": {"ifindex": "4", "type": "1", "address": "02:42:00:00:00:01", "bridge/bridge_id": "8000"},
		"veth12":  {"ifindex": "5", "type": "1", "address": "02:42:00:00:00:02", "master/ifindex": "4"},
		"wwan0":   {"ifindex": "6", "type": "65534", "address": "", "device/vendor": "0x2c7c"},
		"enp4s0":  {"ifindex": "7", "type": "1", "address": "02:00:5e:00:53:99", "device/vendor": "0x8086", "master/ifindex": "8"},
		"br0":     {"ifindex": "8", "type": "1", "address": "02:00:5e:00:53:98", "bridge/bridge_id": "8000"},
		"vnet0":   {"ifindex": "9", "type": "1", "address": "52:54:00:00:00:01", "device/vendor": "0x1af4"},
	})
	interfaces := []networkInterface{
		link(t, 2, "enp3s0", "00:00:5e:00:53:01", "192.0.2.17/24", "2001:db8::17/64"),
		link(t, 3, "wlan0", "02:00:5e:00:53:77", "198.51.100.8/24"),
		link(t, 4, "docker0", "02:42:00:00:00:01", "172.17.0.1/16"),
		link(t, 6, "wwan0", "", "100.80.1.2/32"),
		link(t, 7, "enp4s0", "02:00:5e:00:53:99"),
		link(t, 8, "br0", "02:00:5e:00:53:98", "203.0.113.5/24"),
		link(t, 9, "vnet0", "52:54:00:00:00:01", "10.0.0.5/24"),
	}
	permanent := map[int]net.HardwareAddr{7: hardwareAddress(t, "00:00:5e:00:53:04")}
	found := survey{
		cards:      parseNetworkClass(class, permanent),
		interfaces: interfaces,
		gateways: parseRouteTable("Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n"+
			"br0\t00000000\t017100CB\t0003\t0\t0\t100\t00000000\t0\t0\t0\n"+
			"br0\t007100CB\t00000000\t0001\t0\t0\t100\t00FFFFFF\t0\t0\t0\n"+
			"tun0\t00000000\t0101A8C0\t0003\t0\t0\t100\t00000000\t0\t0\t0\n", binary.LittleEndian, interfaces),
		neighbours: parseNeighbours("IP address       HW type     Flags       HW address            Mask     Device\n"+
			"203.0.113.1      0x1         0x2         00:00:5e:00:53:ff     *        br0\n"+
			"192.0.2.44       0x1         0x0         00:00:00:00:00:00     *        enp3s0\n", interfaces),
	}
	want := []string{
		"enp3s0 wired 00:00:5e:00:53:01 192.0.2.17/24",
		"enp4s0 wired 00:00:5e:00:53:04 203.0.113.5/24 00:00:5e:00:53:ff",
		"wlan0 wireless 00:00:5e:00:53:11 198.51.100.8/24",
	}
	if got := describe(found.usable()); !slices.Equal(got, want) {
		t.Fatalf("cards = %q, want %q", got, want)
	}
	if len(found.neighbours) != 1 {
		t.Fatalf("neighbours = %v, want no unfinished entry", found.neighbours)
	}
}

func TestACardBehindAVirtualSwitchKeepsItsNetwork(t *testing.T) {
	t.Parallel()
	found := survey{
		cards: []hardwareCard{{name: "Ethernet", medium: nodelink.MediumWired, address: hardwareAddress(t, "00:00:5e:00:53:01"), links: []int{5}}},
		interfaces: []networkInterface{
			link(t, 5, "Ethernet", "00:00:5e:00:53:01"),
			link(t, 9, "vEthernet (outside)", "00:00:5e:00:53:01", "192.0.2.17/24"),
			link(t, 12, "vEthernet (Default Switch)", "00:15:5d:00:00:01", "172.20.0.1/20"),
		},
	}
	if got, want := describe(found.usable()), []string{"Ethernet wired 00:00:5e:00:53:01 192.0.2.17/24"}; !slices.Equal(got, want) {
		t.Fatalf("cards = %q, want %q", got, want)
	}
}

func TestTheNetworkWithTheRouterComesFirst(t *testing.T) {
	t.Parallel()
	router := hardwareAddress(t, "00:00:5e:00:53:ff")
	found := survey{
		cards:      []hardwareCard{{name: "eth0", medium: nodelink.MediumWired, address: hardwareAddress(t, "00:00:5e:00:53:01"), links: []int{2}}},
		interfaces: []networkInterface{link(t, 2, "eth0", "00:00:5e:00:53:01", "198.51.100.8/24", "192.0.2.17/24")},
		gateways:   []gateway{{link: 2, address: netip.MustParseAddr("192.0.2.1")}},
		neighbours: []neighbour{{link: 2, address: netip.MustParseAddr("192.0.2.1"), hardware: router}},
	}
	want := []string{
		"eth0 wired 00:00:5e:00:53:01 192.0.2.17/24 00:00:5e:00:53:ff",
		"eth0 wired 00:00:5e:00:53:01 198.51.100.8/24",
	}
	if got := describe(found.usable()); !slices.Equal(got, want) {
		t.Fatalf("cards = %q, want %q", got, want)
	}
}

func addressRow(length uint32, hardware, address [4]byte, kind uint32) []byte {
	row := binary.NativeEndian.AppendUint32(nil, 7)
	row = binary.NativeEndian.AppendUint32(row, length)
	row = append(row, 0, 0, hardware[0], hardware[1], hardware[2], hardware[3], 0, 0)
	row = append(row, address[:]...)
	return binary.NativeEndian.AppendUint32(row, kind)
}

func TestParseAddressTable(t *testing.T) {
	t.Parallel()
	burnedIn := [4]byte{0x5e, 0x00, 0x53, 0x01}
	table := binary.NativeEndian.AppendUint32(nil, 3)
	table = append(table, addressRow(6, burnedIn, [4]byte{192, 0, 2, 1}, 3)...)
	table = append(table, addressRow(6, burnedIn, [4]byte{192, 0, 2, 2}, 2)...)
	table = append(table, addressRow(0, burnedIn, [4]byte{192, 0, 2, 3}, 3)...)
	table = append(table, addressRow(6, burnedIn, [4]byte{192, 0, 2, 4}, 3)...)
	got := parseAddressTable(table)
	if len(got) != 1 || got[0].link != 7 || got[0].address.String() != "192.0.2.1" || got[0].hardware.String() != "00:00:5e:00:53:01" {
		t.Fatalf("neighbours = %+v", got)
	}
	for _, broken := range [][]byte{nil, {1, 0}, table[:20]} {
		if got := parseAddressTable(broken); len(got) != 0 {
			t.Errorf("a broken table gave %+v", got)
		}
	}
}

func TestTheCardsOfThisComputerAreReal(t *testing.T) {
	t.Parallel()
	seen, err := look(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, found := range seen.usable() {
		if !isBurnedIn(found.address) || len(found.networks) == 0 || found.networks[0].address.Addr().IsLoopback() {
			t.Errorf("card = %+v", found)
		}
	}
}

func TestOutletsLeadSomewhereReal(t *testing.T) {
	t.Parallel()
	const router = "00:00:5e:00:53:ff"
	loopback := link(t, 1, "lo", "", "127.0.0.1/8")
	loopback.flags |= net.FlagLoopback
	down := link(t, 9, "eth9", "00:00:5e:00:53:09", "192.0.2.9/24")
	down.flags &^= net.FlagUp
	found := survey{
		cards: []hardwareCard{
			{name: "eth0", address: hardwareAddress(t, "00:00:5e:00:53:01"), links: []int{2, 3}},
			{name: "virtio", address: hardwareAddress(t, "02:00:5e:00:53:02"), links: []int{4}},
			{name: "eth9", address: hardwareAddress(t, "00:00:5e:00:53:09"), links: []int{9}},
		},
		interfaces: []networkInterface{
			loopback, down,
			link(t, 2, "eth0", "00:00:5e:00:53:01"),
			link(t, 3, "bridge", "00:00:5e:00:53:01", "192.0.2.17/24", "2001:db8::17/64"),
			link(t, 4, "virtio", "02:00:5e:00:53:02", "198.51.100.17/24"),
			link(t, 5, "docker0", "02:42:5e:00:53:05", "203.0.113.1/24"),
			link(t, 6, "container", "02:42:5e:00:53:06", "198.18.0.17/16"),
			link(t, 7, "tailscale0", "", "100.64.0.1/32"),
		},
		gateways:   []gateway{{link: 6, address: netip.MustParseAddr("198.18.0.1")}},
		neighbours: []neighbour{{link: 6, address: netip.MustParseAddr("198.18.0.1"), hardware: hardwareAddress(t, router)}},
	}
	var got []string
	for _, leading := range found.outlets() {
		got = append(got, strings.TrimSpace(fmt.Sprintf("%s %s %s", leading.name, leading.address, leading.router)))
	}
	want := []string{"bridge 192.0.2.17/24", "virtio 198.51.100.17/24", "container 198.18.0.17/16 " + router}
	if !slices.Equal(got, want) {
		t.Fatalf("outlets = %q, want %q", got, want)
	}
}
