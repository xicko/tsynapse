package webaddress

import (
	"net/netip"
	"testing"
)

func TestRefusedAddresses(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"127.0.0.1":              true,
		"127.255.255.254":        true,
		"::1":                    true,
		"0.0.0.0":                true,
		"::":                     true,
		"169.254.0.1":            true,
		"169.254.169.254":        true,
		"fe80::1":                true,
		"fe80::1%en0":            true,
		"100.100.100.200":        true,
		"168.63.129.16":          true,
		"192.0.0.192":            true,
		"fd00:ec2::254":          true,
		"fd20:ce::254":           true,
		"224.0.0.1":              true,
		"255.255.255.255":        true,
		"ff02::1":                true,
		"::ffff:127.0.0.1":       true,
		"::ffff:169.254.169.254": true,
		"::7f00:1":               true,
		"64:ff9b::a9fe:a9fe":     true,
		"64:ff9b::7f00:1":        true,
		"64:ff9b::808:808":       false,
		"8.8.8.8":                false,
		"10.0.0.5":               false,
		"192.168.0.20":           false,
		"100.64.0.9":             false,
		"::ffff:8.8.8.8":         false,
		"2606:4700:4700::1111":   false,
		"fd7a:115c:a1e0::9":      false,

		"100.100.100.100":                  true,
		"100.100.100.101":                  false,
		"fd7a:115c:a1e0::53":               true,
		"::ffff:0:169.254.169.254":         true,
		"::ffff:0:10.0.0.5":                false,
		"64:ff9b:1::a9fe:a9fe":             true,
		"64:ff9b:1:a9fe:a9:fe00::":         true,
		"64:ff9b:1:7f00:0:100:808:808":     true,
		"2002:a9fe:a9fe::":                 true,
		"2002:7f00:1::1":                   true,
		"2002:808:808::7f00:1":             false,
		"fd7a:115c:a1e0:b1a:0:7:a9fe:a9fe": true,
		"fd7a:115c:a1e0:b1a:0:7:7f00:1":    true,
		"fd7a:115c:a1e0:b1a:0:7:6464:6464": true,
		"fd7a:115c:a1e0:b1a:0:7:a00:5":     false,
	}
	for text, want := range cases {
		if got := IsRefused(netip.MustParseAddr(text)); got != want {
			t.Errorf("IsRefused(%s) = %v, want %v", text, got, want)
		}
	}
}
