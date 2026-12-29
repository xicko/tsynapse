package logins

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func logLine(t *testing.T, message string) string {
	t.Helper()
	line, err := json.Marshal(map[string]any{"timestamp": "2026-05-04 14:00:00.123456+0200", "eventMessage": message, "processID": 7})
	if err != nil {
		t.Fatal(err)
	}
	return string(line)
}

func TestWhoeverSharesTheScreenIsSeen(t *testing.T) {
	t.Parallel()
	const came = "Authentication: SUCCEEDED :: User Name: "
	lines := []string{
		`Filtering the log data using "eventMessage BEGINSWITH \"Authentication: \""`,
		logLine(t, came+"somebody :: Viewer Address: 100.64.0.1 :: Type: RSA-SRP"),
		logLine(t, came+"a :: Viewer Address: 100.64.0.9 :: Type: DH :: Viewer Address: 203.0.113.9 :: Type: DH"),
		logLine(t, came+"somebody :: Viewer Address: fe80::1%en0 :: Type: DH"),
		logLine(t, came+"somebody :: Viewer Address: a-name :: Type: DH"),
		logLine(t, "Authentication: FAILED :: User Name: somebody :: Viewer Address: 100.64.0.2 :: Type: DH"),
		logLine(t, "a line with Authentication: SUCCEEDED :: User Name: b :: Viewer Address: 100.64.0.3 :: Type: DH"),
		`{"timestamp":"yesterday","eventMessage":"Authentication: SUCCEEDED :: User Name: b :: Viewer Address: 100.64.0.4 :: Type: DH"}`,
		`{"count":7,"finished":1}`,
	}
	ended := errors.New("ended")
	source := &sharedScreen{follow: func(_ context.Context, each func(line []byte)) error {
		for _, line := range lines {
			each([]byte(line))
		}
		return ended
	}}
	var began int
	var seen []nodelink.Login
	err := source.watch(t.Context(), func() { began++ }, func(one session) { seen = append(seen, one.login) })
	if !errors.Is(err, ended) || began != 1 {
		t.Errorf("it began %d times and ended with %v", began, err)
	}
	at := time.Date(2026, 5, 4, 12, 0, 0, 123456000, time.UTC)
	var want []nodelink.Login
	for _, address := range []string{"100.64.0.1", "203.0.113.9", "fe80::1"} {
		want = append(want, nodelink.Login{Service: nodelink.LoginScreen, Address: netip.MustParseAddr(address), At: at})
	}
	want = append(want, nodelink.Login{Service: nodelink.LoginScreen, At: at})
	if !slices.Equal(seen, want) {
		t.Errorf("saw %+v, want %+v", seen, want)
	}
}
