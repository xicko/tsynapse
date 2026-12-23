package wake

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	routerCard = "00:00:5e:00:53:fe"
	otherCard  = "00:00:5e:00:53:02"
)

func neighbourAt(t *testing.T, link int, address, hardware string) neighbour {
	t.Helper()
	return neighbour{link: link, address: netip.MustParseAddr(address), hardware: hardwareAddress(t, hardware)}
}

func TestTheCardOfANeighbour(t *testing.T) {
	t.Parallel()
	const target = "192.0.2.40"
	home := outletOf("en0", "192.0.2.17/24", routerCard)
	way := func(used string, named ...string) directPath {
		found := directPath{}
		found.used, _ = netip.ParseAddr(used)
		for _, address := range named {
			found.named = append(found.named, netip.MustParseAddr(address))
		}
		return found
	}
	tests := map[string]struct {
		way        directPath
		neighbours []neighbour
		want       string
	}{
		"is read":                      {way(target, "198.51.100.7", target), []neighbour{neighbourAt(t, 0, target, macAddress)}, macAddress},
		"reached only through a relay": {way("", target), []neighbour{neighbourAt(t, 0, target, macAddress)}, ""},
		"behind another computer":      {way(target, "198.18.0.2"), []neighbour{neighbourAt(t, 0, target, macAddress)}, ""},
		"on another network":           {way("198.51.100.7", "198.51.100.7"), []neighbour{neighbourAt(t, 0, "198.51.100.7", macAddress)}, ""},
		"not in the table":             {way(target, target), []neighbour{neighbourAt(t, 0, "192.0.2.41", macAddress)}, ""},
		"seen through another card":    {way(target, target), []neighbour{neighbourAt(t, 7, target, macAddress)}, ""},
		"with an address that changes": {way(target, target), []neighbour{neighbourAt(t, 0, target, "02:00:5e:00:53:01")}, ""},
		"that is the router":           {way(target, target), []neighbour{neighbourAt(t, 0, target, routerCard), neighbourAt(t, 0, "192.0.2.1", routerCard)}, ""},
		"that answers for others":      {way(target, target), []neighbour{neighbourAt(t, 0, target, otherCard), neighbourAt(t, 0, "192.0.2.41", otherCard)}, ""},
		"twice at one address":         {way(target, target), []neighbour{neighbourAt(t, 0, target, macAddress), neighbourAt(t, 0, target, otherCard)}, ""},
		"that is this computer":        {way("192.0.2.17", "192.0.2.17"), []neighbour{neighbourAt(t, 0, "192.0.2.17", macAddress)}, ""},
	}
	for name, test := range tests {
		executor := &Executor{
			look: func(context.Context) (survey, error) {
				found := surveyOf(home)
				found.neighbours = append(found.neighbours, test.neighbours...)
				return found, nil
			},
			pathTo: func(context.Context, netip.Addr) (directPath, error) { return test.way, nil },
			logger: slog.New(slog.DiscardHandler),
		}
		answer, err := executor.neighbour(t.Context(), json.RawMessage(`{"address":"100.64.0.9"}`), nil)
		found, isFound := answer.(nodelink.WakeFound)
		if err != nil || !isFound {
			t.Fatalf("%s: %v, %v", name, answer, err)
		}
		if (found.Card != nil) != (test.want != "") {
			t.Fatalf("%s: card = %+v, want %q", name, found.Card, test.want)
		}
		if found.Card != nil && (found.Card.MACAddress != test.want || found.Card.Address.String() != target+"/24" || found.Card.Router != routerCard) {
			t.Fatalf("%s: card = %+v", name, found.Card)
		}
	}
}

func TestOnlyDevicesOfTheTailnetAreLookedFor(t *testing.T) {
	t.Parallel()
	executor := &Executor{
		pathTo: func(context.Context, netip.Addr) (directPath, error) {
			return directPath{}, errors.New("tailscale is away")
		},
		logger: slog.New(slog.DiscardHandler),
	}
	for body, code := range map[string]nodelink.Code{
		`{"address":"192.0.2.40"}`: nodelink.CodeInvalid,
		`{"address":"nobody"}`:     nodelink.CodeInvalid,
		`{}`:                       nodelink.CodeInvalid,
		`{"address":"100.64.0.9"}`: nodelink.CodeUnavailable,
	} {
		if _, err := executor.neighbour(t.Context(), json.RawMessage(body), nil); !nodelink.HasCode(err, code) {
			t.Errorf("%s: %v, want %s", body, err, code)
		}
	}
}

func TestThePathComesFromTailscale(t *testing.T) {
	t.Parallel()
	answers := map[string]string{
		"/localapi/v0/whois": `{"Node":{"ID":1,"Endpoints":["192.0.2.40:41641","198.51.100.7:1024"]},"UserProfile":{"ID":1}}`,
		"/localapi/v0/ping":  `{"IP":"100.64.0.9","Endpoint":"192.0.2.40:41641"}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write([]byte(answers[request.URL.Path]))
	}))
	t.Cleanup(server.Close)
	client := &local.Client{Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}}
	found, err := tailnet{client: client}.pathTo(t.Context(), netip.MustParseAddr("100.64.0.9"))
	if err != nil || found.used.String() != "192.0.2.40" || len(found.named) != 2 || found.named[1].String() != "198.51.100.7" {
		t.Fatalf("path = %+v, %v", found, err)
	}
}
