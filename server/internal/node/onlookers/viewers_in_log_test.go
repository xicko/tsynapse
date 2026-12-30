package onlookers

import (
	"encoding/json"
	"net/netip"
	"testing"
)

func logLine(t *testing.T, message string) []byte {
	t.Helper()
	line, err := json.Marshal(map[string]any{"timestamp": "2026-05-04 14:00:00.123456+0200", "eventMessage": message, "processID": 7})
	if err != nil {
		t.Fatal(err)
	}
	return line
}

func TestTheLogNamesTheAddressOfAViewer(t *testing.T) {
	t.Parallel()
	const came = "Authentication: SUCCEEDED :: User Name: "
	for message, want := range map[string]string{
		came + "somebody :: Viewer Address: 100.64.0.1 :: Type: RSA-SRP":                                  "100.64.0.1",
		came + "a :: Viewer Address: 100.64.0.9 :: Type: DH :: Viewer Address: 203.0.113.9 :: Type: DH":   "203.0.113.9",
		came + "somebody :: Viewer Address: fe80::1%en0 :: Type: DH":                                      "fe80::1",
		came + "somebody :: Viewer Address: a-name :: Type: DH":                                           "",
		"Authentication: FAILED :: User Name: somebody :: Viewer Address: 100.64.0.2 :: Type: DH":         "",
		"a line with Authentication: SUCCEEDED :: User Name: b :: Viewer Address: 100.64.0.3 :: Type: DH": "",
	} {
		address, isViewer := viewerIn(logLine(t, message))
		if isViewer != (want != "") || isViewer && address != netip.MustParseAddr(want) {
			t.Errorf("%q gives %s, %v, want %q", message, address, isViewer, want)
		}
	}
	for _, line := range []string{`Filtering the log data using "eventMessage BEGINSWITH"`, `{"count":7,"finished":1}`, ""} {
		if address, isViewer := viewerIn([]byte(line)); isViewer {
			t.Errorf("%q gives %s", line, address)
		}
	}
}
