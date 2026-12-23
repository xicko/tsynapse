package importer

import (
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	longestURL = 2000

	reasonOwnComputer = "it checks an address of the computer that runs tsync. Add it by hand with the tailnet address of that computer"
	reasonNoWebsite   = "tsynapse does not accept the address that it checks"
	reasonNeverAsked  = "tsynapse does not check link-local, multicast, cloud metadata and Tailscale service addresses"
)

var (
	ownAddresses   = prefixes("0.0.0.0/8", "127.0.0.0/8", "::/128", "::1/128")
	neverAddresses = prefixes(
		"169.254.0.0/16", "fe80::/10",
		"224.0.0.0/4", "255.255.255.255/32", "ff00::/8",
		"100.100.100.200/32", "168.63.129.16/32", "192.0.0.192/32", "fd00:ec2::/32", "fd20:ce::254/128",
		"100.100.100.100/32", "fd7a:115c:a1e0::53/128",
		"64:ff9b:1::/48",
	)
	carriers = []carrier{
		{prefix: netip.MustParsePrefix("::/96"), position: 12},
		{prefix: netip.MustParsePrefix("::ffff:0:0:0/96"), position: 12},
		{prefix: netip.MustParsePrefix("64:ff9b::/96"), position: 12},
		{prefix: netip.MustParsePrefix("2002::/16"), position: 2},
		{prefix: netip.MustParsePrefix("fd7a:115c:a1e0:b1a::/64"), position: 12},
	}
)

type carrier struct {
	prefix   netip.Prefix
	position int
}

func prefixes(texts ...string) []netip.Prefix {
	parsed := make([]netip.Prefix, 0, len(texts))
	for _, text := range texts {
		parsed = append(parsed, netip.MustParsePrefix(text))
	}
	return parsed
}

func addressOf(text string) (address, problem string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", "it checks the wake nodes of tsync and has no address. tsynapse watches its nodes by itself"
	}
	parsed, err := url.Parse(text)
	if err != nil || parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.Hostname() == "" ||
		parsed.User != nil || len(text) > longestURL || !utf8.ValidString(text) || !isPort(parsed.Port()) {
		return "", reasonNoWebsite
	}
	if problem := problemOfHost(parsed.Hostname()); problem != "" {
		return "", problem
	}
	return text, ""
}

func problemOfHost(host string) string {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return reasonOwnComputer
	}
	number, err := netip.ParseAddr(host)
	if err != nil {
		return ""
	}
	number = number.WithZone("").Unmap()
	carried := carriedBy(number)
	switch {
	case isIn(ownAddresses, number) || isIn(ownAddresses, carried):
		return reasonOwnComputer
	case isIn(neverAddresses, number) || isIn(neverAddresses, carried):
		return reasonNeverAsked
	default:
		return ""
	}
}

func isIn(list []netip.Prefix, address netip.Addr) bool {
	return slices.ContainsFunc(list, func(prefix netip.Prefix) bool { return prefix.Contains(address) })
}

func carriedBy(address netip.Addr) netip.Addr {
	for _, form := range carriers {
		if form.prefix.Contains(address) {
			bytes := address.As16()
			return netip.AddrFrom4([4]byte(bytes[form.position:]))
		}
	}
	return address
}

func isPort(text string) bool {
	if text == "" {
		return true
	}
	number, err := strconv.ParseUint(text, 10, 16)
	return err == nil && number > 0
}
