package onlookers

import (
	"net/netip"
	"slices"
	"testing"
)

const (
	printedOnMac = `Active Internet connections (including servers)
Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)          rxbytes      txbytes
tcp4       0      0  100.64.0.2.5900        100.64.0.9.51234       ESTABLISHED         9120      7340032
tcp4       0      0  100.64.0.2.5900        100.64.0.8.51235       ESTABLISHED          812          944
tcp6       0      0  fd7a:115c:a1e0::2.5900 fd7a:115c:a1e0::9.51236 ESTABLISHED        9120       131072
tcp6       0      0  fe80::1%en0.5900       fe80::9%en0.51237      ESTABLISHED         9120       131072
tcp4       0      0  100.64.0.2.5900        100.64.0.7.51238       TIME_WAIT           9120      7340032
tcp46      0      0  *.5900                 *.*                    LISTEN                 0            0
tcp4       0      0  100.64.0.2.49190       100.64.0.6.5900        ESTABLISHED      7340032         9120
`
	printedOnLinux = `0      0            100.64.0.2:3389         100.64.0.9:51234  cubic wscale:7,7 rto:204 rtt:3.4/1.1 bytes_sent:7341032 bytes_acked:7340032 bytes_received:9120 segs_out:90
0      0      [::ffff:100.64.0.2]:5901 [::ffff:100.64.0.8]:51235 cubic bytes_sent:944 bytes_acked:944
0      0      [fe80::1]%eth0:5900 [fe80::9]%eth0:51236 cubic bytes_acked:131072
0      0            127.0.0.1:5910         127.0.0.1:51237  cubic bytes_acked:131072
`
)

func TestTheConnectionsOfAMacAreRead(t *testing.T) {
	t.Parallel()
	want := []connection{
		{port: 5900, from: netip.MustParseAddr("100.64.0.9"), sent: 7340032},
		{port: 5900, from: netip.MustParseAddr("100.64.0.8"), sent: 944},
		{port: 5900, from: netip.MustParseAddr("fd7a:115c:a1e0::9"), sent: 131072},
		{port: 5900, from: netip.MustParseAddr("fe80::9"), sent: 131072},
		{port: 49190, from: netip.MustParseAddr("100.64.0.6"), sent: 9120},
	}
	if got := connectionsOfMac(printedOnMac); !slices.Equal(got, want) {
		t.Errorf("read %+v, want %+v", got, want)
	}
}

func TestTheConnectionsOfLinuxAreRead(t *testing.T) {
	t.Parallel()
	want := []connection{
		{port: 3389, from: netip.MustParseAddr("100.64.0.9"), sent: 7340032},
		{port: 5901, from: netip.MustParseAddr("100.64.0.8"), sent: 944},
		{port: 5900, from: netip.MustParseAddr("fe80::9"), sent: 131072},
		{port: 5910, from: netip.MustParseAddr("127.0.0.1"), sent: 131072},
	}
	if got := connectionsOfLinux(printedOnLinux); !slices.Equal(got, want) {
		t.Errorf("read %+v, want %+v", got, want)
	}
}
