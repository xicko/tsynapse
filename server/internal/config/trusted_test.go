package config

import (
	"reflect"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestLoadHubReadsTrustedNodes(t *testing.T) {
	for name, test := range map[string]struct {
		setting string
		want    TrustedNodes
	}{
		"nothing":                         {"", nil},
		"an id":                           {"adb:nTESTa1CNTRL", TrustedNodes{nodelink.CapabilityADB: {IDs: []string{"nTESTa1CNTRL"}}}},
		"a name":                          {"terminal:laptop.example.ts.net", TrustedNodes{nodelink.CapabilityTerminal: {Names: []string{"laptop.example.ts.net"}}}},
		"an id of another control server": {"agent:12", TrustedNodes{nodelink.CapabilityAgent: {IDs: []string{"12"}}}},
		"several": {
			"adb:nTESTa1CNTRL,agent:desk-2.example.ts.net,adb:laptop.example.ts.net",
			TrustedNodes{
				nodelink.CapabilityADB:   {IDs: []string{"nTESTa1CNTRL"}, Names: []string{"laptop.example.ts.net"}},
				nodelink.CapabilityAgent: {Names: []string{"desk-2.example.ts.net"}},
			},
		},
		"spaces, case and a last dot": {
			" ADB : nTESTa1CNTRL ,\n adb: Laptop.Example.TS.net. ",
			TrustedNodes{nodelink.CapabilityADB: {IDs: []string{"nTESTa1CNTRL"}, Names: []string{"laptop.example.ts.net"}}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			hub, err := loadWithTrusted(t, test.setting)
			if err != nil || !reflect.DeepEqual(hub.TrustedNodes, test.want) {
				t.Fatalf("LoadHub() read %v, %v, want %v", hub.TrustedNodes, err, test.want)
			}
		})
	}
}

func TestLoadHubRefusesBrokenTrustedNodes(t *testing.T) {
	const pair, capability, device = "is not a capability:node pair", "is not one of", "is neither a device id such as"
	for name, test := range map[string]struct{ setting, problem string }{
		"no capability":       {"laptop.example.ts.net", pair},
		"a blank capability":  {" :nTESTa1CNTRL", pair},
		"no node":             {"adb:", pair},
		"a trailing comma":    {"adb:nTESTa1CNTRL,", pair},
		"a typo":              {"abd:nTESTa1CNTRL", capability},
		"an open capability":  {"battery:nTESTa1CNTRL", capability},
		"every capability":    {"*:nTESTa1CNTRL", capability},
		"every node":          {"adb:*", device},
		"every node of a net": {"adb:*.example.ts.net", device},
		"a short name":        {"adb:laptop", device},
		"a capital name":      {"adb:Laptop", device},
		"a name in capitals":  {"adb:LAPTOP", device},
		"a numbered name":     {"adb:nas2", device},
		"a hyphenated name":   {"adb:laptop-2", device},
		"two nodes in one":    {"adb:nTESTa1CNTRL nTESTb2CNTRL", device},
		"an empty label":      {"adb:laptop..ts.net", device},
		"a tag":               {"adb:tag:server", device},
		"an IPv4 address":     {"adb:100.64.0.2", "is an address"},
		"an IPv6 address":     {"adb:fd7a:115c:a1e0::2", "is an address"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := loadWithTrusted(t, test.setting)
			if err == nil || !strings.Contains(err.Error(), "TSYN_TRUSTED_NODES") || !strings.Contains(err.Error(), test.problem) {
				t.Fatalf("LoadHub() = %v, want TSYN_TRUSTED_NODES and %q", err, test.problem)
			}
		})
	}
}

func loadWithTrusted(t *testing.T, setting string) (Hub, error) {
	t.Helper()
	t.Setenv("TSYN_DATABASE_URL", "postgres://localhost/tsynapse")
	t.Setenv("TSYN_ALLOWED_LOGINS", "me@example.com")
	t.Setenv("TSYN_TRUSTED_NODES", setting)
	return LoadHub()
}
