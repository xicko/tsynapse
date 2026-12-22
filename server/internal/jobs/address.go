package jobs

import (
	"net/netip"
	"slices"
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
	refusedAddresses = slices.Concat(
		unspecifiedAddresses, loopbackAddresses, linkLocalAddresses, groupAddresses, metadataAddresses,
	)
	translatedAddresses = prefixes("64:ff9b::/96", "::/96")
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

func isRefusedAddress(address netip.Addr) bool {
	address = address.WithZone("").Unmap()
	if contains(refusedAddresses, address) {
		return true
	}
	if !contains(translatedAddresses, address) {
		return false
	}
	bytes := address.As16()
	return contains(refusedAddresses, netip.AddrFrom4([4]byte(bytes[12:])))
}

func isRefusedHost(host string) bool {
	name := strings.TrimSuffix(strings.ToLower(host), ".")
	if name == "localhost" || strings.HasSuffix(name, ".localhost") {
		return true
	}
	address, err := netip.ParseAddr(host)
	return err == nil && isRefusedAddress(address)
}
