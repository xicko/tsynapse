package webaddress

import (
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

var (
	unspecifiedAddresses = prefixes("0.0.0.0/8", "::/128")
	loopbackAddresses    = prefixes("127.0.0.0/8", "::1/128")
	linkLocalAddresses   = prefixes("169.254.0.0/16", "fe80::/10")
	groupAddresses       = prefixes("224.0.0.0/4", "255.255.255.255/32", "ff00::/8")
	metadataAddresses    = prefixes(
		"100.100.100.200/32",
		"168.63.129.16/32",
		"192.0.0.192/32",
		"fd00:ec2::/32",
		"fd20:ce::254/128",
	)
	tailscaleServiceAddresses = prefixes("100.100.100.100/32", "fd7a:115c:a1e0::53/128")
	localTranslationAddresses = prefixes("64:ff9b:1::/48")
	refusedAddresses          = slices.Concat(
		unspecifiedAddresses, loopbackAddresses, linkLocalAddresses, groupAddresses, metadataAddresses,
		tailscaleServiceAddresses, localTranslationAddresses,
	)
)

type wrapping struct {
	prefix   netip.Prefix
	position int
}

var (
	compatible = wrapping{prefix: netip.MustParsePrefix("::/96"), position: 12}
	stateless  = wrapping{prefix: netip.MustParsePrefix("::ffff:0:0:0/96"), position: 12}
	nat64      = wrapping{prefix: netip.MustParsePrefix("64:ff9b::/96"), position: 12}
	sixToFour  = wrapping{prefix: netip.MustParsePrefix("2002::/16"), position: 2}
	fourViaSix = wrapping{prefix: netip.MustParsePrefix("fd7a:115c:a1e0:b1a::/64"), position: 12}
	wrappings  = []wrapping{compatible, stateless, nat64, sixToFour, fourViaSix}
)

func prefixes(texts ...string) []netip.Prefix {
	parsed := make([]netip.Prefix, 0, len(texts))
	for _, text := range texts {
		parsed = append(parsed, netip.MustParsePrefix(text))
	}
	return parsed
}

func contains(list []netip.Prefix, address netip.Addr) bool {
	return slices.ContainsFunc(list, func(prefix netip.Prefix) bool { return prefix.Contains(address) })
}

func IsRefused(address netip.Addr) bool {
	address = address.WithZone("").Unmap()
	return contains(refusedAddresses, address) || contains(refusedAddresses, unwrap(address))
}

func unwrap(address netip.Addr) netip.Addr {
	for _, form := range wrappings {
		if form.prefix.Contains(address) {
			bytes := address.As16()
			return netip.AddrFrom4([4]byte(bytes[form.position:]))
		}
	}
	return address
}

func isRefusedHost(host string) bool {
	name := strings.TrimSuffix(strings.ToLower(host), ".")
	if name == "localhost" || strings.HasSuffix(name, ".localhost") {
		return true
	}
	address, err := netip.ParseAddr(host)
	return err == nil && IsRefused(address)
}

func IsWeb(scheme string) bool {
	return scheme == "http" || scheme == "https"
}

func Problem(value string) string {
	parsed, err := url.Parse(value)
	if err != nil || !IsWeb(parsed.Scheme) || parsed.Hostname() == "" {
		return "expected an http or https address"
	}
	if parsed.User != nil {
		return "a user name or password in the address is not allowed"
	}
	if port := parsed.Port(); port != "" {
		if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
			return "expected a port from 1 to 65535"
		}
	}
	if isRefusedHost(parsed.Hostname()) {
		return "loopback, link-local, multicast, cloud metadata and Tailscale service addresses are not allowed"
	}
	return ""
}
