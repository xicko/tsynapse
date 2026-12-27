package wake

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"strings"
	"syscall"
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

func outletOf(name, address, router string) outlet {
	found := outlet{name: name, address: netip.MustParsePrefix(address)}
	found.router, _ = net.ParseMAC(router)
	return found
}

func surveyOf(outlets ...outlet) survey {
	var found survey
	for index, wanted := range outlets {
		found.cards = append(found.cards, hardwareCard{name: wanted.name, links: []int{index}})
		found.interfaces = append(found.interfaces, networkInterface{index: index, name: wanted.name, flags: ethernet, networks: []netip.Prefix{wanted.address}})
		if len(wanted.router) > 0 {
			gate := wanted.address.Masked().Addr().Next()
			found.gateways = append(found.gateways, gateway{link: index, address: gate})
			found.neighbours = append(found.neighbours, neighbour{link: index, address: gate, hardware: wanted.router})
		}
	}
	return found
}

func TestBroadcastAddress(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]string{
		"192.0.2.17/24": "192.0.2.255", "198.18.5.6/15": "198.19.255.255", "192.0.2.17/29": "192.0.2.23", "192.0.2.1/25": "192.0.2.127",
	} {
		if got := outletOf("eth0", address, "").broadcast(); got.String() != want {
			t.Errorf("%s: broadcast = %s, want %s", address, got, want)
		}
	}
}

type networks struct {
	t         *testing.T
	listeners map[string]*net.UDPConn
	broken    map[string]error
}

func newNetworks(t *testing.T, names ...string) *networks {
	t.Helper()
	found := &networks{t: t, listeners: map[string]*net.UDPConn{}, broken: map[string]error{}}
	for _, name := range names {
		listener, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = listener.Close() })
		found.listeners[name] = listener
	}
	return found
}

func (n *networks) open(ctx context.Context, target outlet) (net.Conn, error) {
	if err := n.broken[target.name]; err != nil {
		return nil, err
	}
	var dialer net.Dialer
	return dialer.DialContext(ctx, "udp4", n.listeners[target.name].LocalAddr().String())
}

func (n *networks) received(name string) []byte {
	n.t.Helper()
	listener := n.listeners[name]
	if err := listener.SetReadDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
		n.t.Fatal(err)
	}
	buffer := make([]byte, 512)
	length, _, err := listener.ReadFromUDP(buffer)
	if err != nil {
		return nil
	}
	return buffer[:length]
}

func (n *networks) executor(system string, outlets ...outlet) *Executor {
	return &Executor{
		system: system,
		look:   func(context.Context) (survey, error) { return surveyOf(outlets...), nil },
		open:   n.open,
		logger: slog.New(slog.DiscardHandler),
	}
}

func send(t *testing.T, executor *Executor, body any) (nodelink.WakeSent, error) {
	t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	answer, err := executor.Handlers(nil)[nodelink.MethodWakeSend](t.Context(), encoded, nil)
	sent, _ := answer.(nodelink.WakeSent)
	return sent, err
}

func wakeOn(networks ...nodelink.WakeNetwork) nodelink.WakeSend {
	return nodelink.WakeSend{MACAddress: macAddress, Networks: networks}
}

func networkOf(address, router string) nodelink.WakeNetwork {
	return nodelink.WakeNetwork{Prefix: netip.MustParsePrefix(address), Router: router}
}

func TestPacketsGoOnlyIntoTheNamedNetworks(t *testing.T) {
	t.Parallel()
	const router, otherRouter = "00:00:5e:00:53:ff", "00:00:5e:00:53:fe"
	home := outletOf("home", "192.0.2.17/24", router)
	office := outletOf("office", "198.51.100.17/24", otherRouter)
	quiet := outletOf("quiet", "203.0.113.17/24", "")
	tests := map[string]struct {
		request nodelink.WakeSend
		want    nodelink.WakeSent
		reached []string
	}{
		"any network":    {wakeOn(), nodelink.WakeSent{}, []string{"home", "office", "quiet"}},
		"one network":    {wakeOn(networkOf("192.0.2.0/24", router)), nodelink.WakeSent{}, []string{"home"}},
		"two networks":   {wakeOn(networkOf("203.0.113.0/24", ""), networkOf("198.51.100.0/24", otherRouter)), nodelink.WakeSent{}, []string{"office", "quiet"}},
		"another router": {wakeOn(networkOf("192.0.2.0/24", otherRouter)), nodelink.WakeSent{Absent: true}, nil},
		"another size":   {wakeOn(networkOf("192.0.2.0/25", router)), nodelink.WakeSent{Absent: true}, nil},
	}
	want, err := magicPacket(macAddress)
	if err != nil {
		t.Fatal(err)
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			networks := newNetworks(t, "home", "office", "quiet")
			got, err := send(t, networks.executor("linux", home, office, quiet), test.request)
			if err != nil || got != test.want {
				t.Fatalf("answer = %+v, %v, want %+v", got, err, test.want)
			}
			for name := range networks.listeners {
				received := networks.received(name)
				if wanted := slices.Contains(test.reached, name); wanted != bytes.Equal(received, want) || wanted != (received != nil) {
					t.Errorf("%s received %x", name, received)
				}
			}
		})
	}
}

func TestOneWorkingNetworkIsEnough(t *testing.T) {
	t.Parallel()
	networks := newNetworks(t, "wired")
	networks.broken["wireless"] = syscall.ENETDOWN
	var log strings.Builder
	executor := networks.executor("linux", outletOf("wireless", "192.0.2.18/24", ""), outletOf("wired", "192.0.2.17/24", ""))
	executor.logger = slog.New(slog.NewTextHandler(&log, nil))
	if _, err := send(t, executor, wakeOn()); err != nil {
		t.Fatal(err)
	}
	if networks.received("wired") == nil {
		t.Fatal("the working network got nothing")
	}
	if !strings.Contains(log.String(), "open wireless") {
		t.Errorf("log = %q", log.String())
	}
}

func TestAFailureThatIsReturnedIsNotLogged(t *testing.T) {
	t.Parallel()
	networks := newNetworks(t)
	networks.broken["wired"] = syscall.ENETDOWN
	var log strings.Builder
	executor := networks.executor("linux", outletOf("wired", "192.0.2.17/24", ""))
	executor.logger = slog.New(slog.NewTextHandler(&log, nil))
	if _, err := send(t, executor, wakeOn()); err == nil || log.Len() > 0 {
		t.Errorf("error = %v, log = %q", err, log.String())
	}
}

func TestSendFailures(t *testing.T) {
	t.Parallel()
	networks := newNetworks(t, "eth0")
	networks.broken["down"] = syscall.ENETDOWN
	networks.broken["denied"] = syscall.EHOSTUNREACH
	working := networks.executor("linux", outletOf("eth0", "192.0.2.17/24", ""))
	denied := outletOf("denied", "192.0.2.17/24", "")
	unread := networks.executor("linux")
	unread.look = func(context.Context) (survey, error) { return survey{}, errors.New("not permitted") }
	tests := map[string]struct {
		executor *Executor
		body     any
		code     nodelink.Code
		message  string
	}{
		"not a request":      {working, "wake", nodelink.CodeInvalid, "not valid"},
		"bad address":        {working, nodelink.WakeSend{MACAddress: "nope"}, nodelink.CodeInvalid, "MAC address"},
		"no network":         {networks.executor("linux"), wakeOn(), nodelink.CodeUnavailable, "no network"},
		"unreadable":         {unread, wakeOn(), nodelink.CodeUnavailable, "not permitted"},
		"down":               {networks.executor("darwin", outletOf("down", "192.0.2.17/24", "")), wakeOn(), nodelink.CodeUnavailable, "down"},
		"denied by macOS":    {networks.executor("darwin", denied), wakeOn(), nodelink.CodeUnavailable, "Privacy & Security > Local Network"},
		"no route elsewhere": {networks.executor("linux", denied), wakeOn(), nodelink.CodeUnavailable, "could not be sent"},
	}
	for name, test := range tests {
		_, err := send(t, test.executor, test.body)
		if !nodelink.HasCode(err, test.code) || !strings.Contains(err.Error(), test.message) {
			t.Errorf("%s: got %v, want %s with %q", name, err, test.code, test.message)
		}
	}
}

func TestMacOSIsAskedWithoutSending(t *testing.T) {
	t.Parallel()
	home := outletOf("home", "192.0.2.17/24", "")
	for system, want := range map[string]int{"darwin": 1, "linux": 0, "windows": 0} {
		networks := newNetworks(t, "home")
		opened := 0
		executor := networks.executor(system, home)
		executor.open = func(ctx context.Context, target outlet) (net.Conn, error) {
			opened++
			return networks.open(ctx, target)
		}
		executor.askForLocalNetwork(t.Context())
		if opened != want || networks.received("home") != nil {
			t.Errorf("%s: opened %d connections, want %d and no packet", system, opened, want)
		}
	}
	networks := newNetworks(t)
	networks.broken["home"] = syscall.EHOSTUNREACH
	var log strings.Builder
	executor := networks.executor("darwin", home)
	executor.logger = slog.New(slog.NewTextHandler(&log, nil))
	executor.askForLocalNetwork(t.Context())
	if !strings.Contains(log.String(), "Local Network") {
		t.Errorf("log = %q", log.String())
	}
}
