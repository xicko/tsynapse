package wake

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const macAddress = "00:00:5e:00:53:01"

func TestMagicPacket(t *testing.T) {
	t.Parallel()
	want := "ffffffffffff" + strings.Repeat("00005e005301", 16)
	for _, text := range []string{macAddress, "00-00-5E-00-53-01"} {
		packet, err := magicPacket(text)
		if err != nil || hex.EncodeToString(packet) != want || len(packet) != 102 {
			t.Errorf("%s: packet = %x, %v", text, packet, err)
		}
	}
	for _, text := range []string{"", "00:00:5e:00:53", "00:00:5e:00:53:01:02:03", "00:00:5e:00:53:zz"} {
		if packet, err := magicPacket(text); err == nil {
			t.Errorf("%q gave %x", text, packet)
		}
	}
}

func TestAPacketForEveryCard(t *testing.T) {
	t.Parallel()
	const second = "00:00:5e:00:53:02"
	tests := map[string]struct {
		request nodelink.WakeSend
		want    []string
	}{
		"an old hub":  {nodelink.WakeSend{MACAddress: macAddress}, []string{macAddress}},
		"a new hub":   {nodelink.WakeSend{MACAddress: macAddress, MACAddresses: []string{macAddress, second}}, []string{macAddress, second}},
		"a wrong one": {nodelink.WakeSend{MACAddress: macAddress, MACAddresses: []string{macAddress, "nope"}}, nil},
		"too many":    {nodelink.WakeSend{MACAddress: macAddress, MACAddresses: slices.Repeat([]string{second}, mostAddresses)}, nil},
	}
	for name, test := range tests {
		packets, err := magicPackets(test.request)
		if (err != nil) != (test.want == nil) || len(packets) != len(test.want) {
			t.Errorf("%s: %d packets, %v", name, len(packets), err)
			continue
		}
		for index, address := range test.want {
			if want, _ := magicPacket(address); !bytes.Equal(packets[index], want) {
				t.Errorf("%s: packet %d = %x", name, index, packets[index])
			}
		}
	}
}

func network(t *testing.T, text string) net.Addr {
	t.Helper()
	address, parsed, err := net.ParseCIDR(text)
	if err != nil {
		t.Fatal(err)
	}
	return &net.IPNet{IP: address, Mask: parsed.Mask}
}

func TestBroadcastRoutes(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		flags     net.Flags
		addresses []string
		want      []string
	}{
		"home network":       {ethernet, []string{"192.0.2.17/24", "2001:db8::17/64"}, []string{"192.0.2.17 192.0.2.255:9"}},
		"wide network":       {ethernet, []string{"198.18.5.6/15"}, []string{"198.18.5.6 198.19.255.255:9"}},
		"small network":      {ethernet, []string{"192.0.2.17/29"}, []string{"192.0.2.17 192.0.2.23:9"}},
		"two addresses":      {ethernet, []string{"192.0.2.1/25", "198.51.100.1/24"}, []string{"192.0.2.1 192.0.2.127:9", "198.51.100.1 198.51.100.255:9"}},
		"only version six":   {ethernet, []string{"2001:db8::17/64"}, nil},
		"no broadcast room":  {ethernet, []string{"100.64.0.1/32", "192.0.2.0/31"}, nil},
		"down":               {ethernet &^ net.FlagUp, []string{"192.0.2.17/24"}, nil},
		"loopback":           {ethernet | net.FlagLoopback, []string{"127.0.0.1/8"}, nil},
		"tunnel":             {net.FlagUp | net.FlagPointToPoint, []string{"100.64.0.1/10"}, nil},
		"without an address": {ethernet, nil, nil},
	}
	for name, test := range tests {
		var addresses []net.Addr
		for _, text := range test.addresses {
			addresses = append(addresses, network(t, text))
		}
		var got []string
		for _, found := range broadcastRoutes(test.flags, addresses) {
			got = append(got, found.source.String()+" "+found.destination.String())
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%s: routes = %q, want %q", name, got, test.want)
		}
	}
}

func listen(t *testing.T) (*net.UDPConn, route) {
	t.Helper()
	connection, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	destination := connection.LocalAddr().(*net.UDPAddr).AddrPort()
	return connection, route{source: netip.MustParseAddr("127.0.0.1"), destination: destination}
}

func send(t *testing.T, executor *Executor, body any) error {
	t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	_, err = executor.Handlers(nil)[nodelink.MethodWakeSend](t.Context(), encoded, nil)
	return err
}

func executorWith(routes []route, err error) *Executor {
	return &Executor{
		routes: func() ([]route, error) { return routes, err },
		logger: slog.New(slog.DiscardHandler),
	}
}

func TestSendReachesEveryNetwork(t *testing.T) {
	t.Parallel()
	first, firstRoute := listen(t)
	second, secondRoute := listen(t)
	broken := route{source: netip.MustParseAddr("192.0.2.1"), destination: firstRoute.destination}
	executor := executorWith([]route{broken, firstRoute, secondRoute}, nil)
	if err := send(t, executor, nodelink.WakeSend{MACAddress: macAddress}); err != nil {
		t.Fatal(err)
	}
	want, err := magicPacket(macAddress)
	if err != nil {
		t.Fatal(err)
	}
	for _, listener := range []*net.UDPConn{first, second} {
		if err := listener.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		buffer := make([]byte, 512)
		length, _, err := listener.ReadFromUDP(buffer)
		if err != nil || !bytes.Equal(buffer[:length], want) {
			t.Fatalf("received %x, %v", buffer[:length], err)
		}
	}
}

func TestSendFailures(t *testing.T) {
	t.Parallel()
	_, working := listen(t)
	broken := route{source: netip.MustParseAddr("192.0.2.1"), destination: working.destination}
	valid := nodelink.WakeSend{MACAddress: macAddress}
	tests := map[string]struct {
		executor *Executor
		body     any
		code     nodelink.Code
	}{
		"not a request": {executorWith([]route{working}, nil), "wake", nodelink.CodeInvalid},
		"bad address":   {executorWith([]route{working}, nil), nodelink.WakeSend{MACAddress: "nope"}, nodelink.CodeInvalid},
		"no network":    {executorWith(nil, nil), valid, nodelink.CodeUnavailable},
		"all broken":    {executorWith([]route{broken, broken}, nil), valid, nodelink.CodeUnavailable},
	}
	for name, test := range tests {
		if err := send(t, test.executor, test.body); !nodelink.HasCode(err, test.code) {
			t.Errorf("%s: got %v, want %s", name, err, test.code)
		}
	}
	unlisted := executorWith(nil, errors.New("not permitted"))
	if err := send(t, unlisted, valid); err == nil {
		t.Error("a wake without a list of networks succeeded")
	}
	if err := unlisted.Available(t.Context()); err == nil {
		t.Error("the capability is on without a list of networks")
	}
}

func TestSystemRoutesNeverUseLoopback(t *testing.T) {
	t.Parallel()
	routes, err := systemRoutes()
	if err != nil {
		t.Fatal(err)
	}
	for _, found := range routes {
		if found.source.IsLoopback() || !found.source.Is4() || found.destination.Port() != 9 {
			t.Errorf("route = %+v", found)
		}
	}
}
