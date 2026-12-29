package agents

import (
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) runningSites(sessionID string) []AgentSite {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + sessionID + "/sites")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentSiteList](b.t, response.Body.Bytes()).Items
}

func TestWhatAnAgentRunsIsAskedFromItsComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	session := b.startOne()
	asked := b.answerWith(nodelink.MethodAgentSites, nodelink.AgentSites{Sites: []nodelink.AgentSite{{Port: 5173, IsOpen: true}, {Port: 6006}}}, nil)
	want := []AgentSite{{Port: 5173, IsOpen: true}, {Port: 6006}}
	if found := b.runningSites(session.ID); !slices.Equal(found, want) {
		t.Fatalf("found %+v, want %+v", found, want)
	}
	if ask, isAsk := (*asked)[0].(nodelink.AgentSitesAsk); !isAsk || ask.SessionID != session.ID || ask.DeviceID != phone.DeviceID {
		t.Fatalf("the computer was asked for %+v", (*asked)[0])
	}
	b.answerWith(nodelink.MethodAgentSites, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "not here"))
	if found := b.runningSites(session.ID); len(found) != 0 {
		t.Fatalf("an older computer runs %+v", found)
	}
	b.linked()
	if found := b.runningSites(session.ID); len(found) != 0 {
		t.Fatalf("a computer that is away runs %+v", found)
	}
}

func TestARunningPageOpensForTheDeviceThatAsks(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	view := func(status int) string {
		response := b.phone.Post("/agent-sessions/"+session.ID+"/sites/5173/views", map[string]any{"path": "/cart"})
		if response.Code != status {
			t.Fatalf("opening answered with %d, want %d: %s", response.Code, status, response.Body)
		}
		if status != http.StatusCreated {
			return ""
		}
		return coretest.Decode[AgentSiteView](t, response.Body.Bytes()).Address
	}
	view(http.StatusServiceUnavailable)

	address := netip.MustParseAddr("100.64.0.7")
	b.fixture.Devices.Items = []core.Device{{ID: workshop, Address: address}}
	const invitation = "http://100.64.0.7:40001/.tsynapse/open/abc/0"
	asked := b.answerWith(nodelink.MethodAgentOpenSite, nodelink.AgentSiteOpened{Address: invitation}, nil)
	if got := view(http.StatusCreated); got != invitation {
		t.Fatalf("it opens at %q", got)
	}
	want := nodelink.AgentSiteOpen{SessionID: session.ID, Port: 5173, Path: "/cart", DeviceID: phone.DeviceID, Address: address}
	if (*asked)[0] != any(want) {
		t.Fatalf("the computer was asked for %+v, want %+v", (*asked)[0], want)
	}
	for _, odd := range []string{"", "javascript:alert(1)", "https://100.64.0.7:40001/", "http://100.64.0.8:40001/", "http://elsewhere.test:80/", "http://me@100.64.0.7:40001/", "http://localhost:5173/"} {
		b.answerWith(nodelink.MethodAgentOpenSite, nodelink.AgentSiteOpened{Address: odd}, nil)
		view(http.StatusInternalServerError)
	}
	b.answerWith(nodelink.MethodAgentOpenSite, nil, nodelink.Errorf(nodelink.CodeNotFound, "nothing there"))
	view(http.StatusNotFound)
	b.answerWith(nodelink.MethodAgentOpenSite, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "not here"))
	view(http.StatusConflict)

	closed := b.answerWith(nodelink.MethodAgentCloseSite, struct{}{}, nil)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+session.ID+"/sites/5173/views").Code, http.StatusNoContent)
	if (*closed)[0] != any(nodelink.AgentSiteClose{SessionID: session.ID, Port: 5173}) {
		t.Fatalf("the computer closed %+v", (*closed)[0])
	}
}

func TestEveryComputerClosesThePagesOfALostPhone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop, attic)
	closed := make(chan string, 2)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentCloseSite] = func(nodeID string, parameters any) (any, error) {
		if parameters != any(nodelink.AgentSiteClose{DeviceID: phone.DeviceID}) {
			t.Errorf("%s was asked for %+v", nodeID, parameters)
		}
		closed <- nodeID
		return struct{}{}, nil
	}
	b.service.CloseSitesOf(t.Context(), phone.DeviceID)
	if asked := []string{<-closed, <-closed}; !slices.Contains(asked, workshop) || !slices.Contains(asked, attic) {
		t.Fatalf("only %q closed their pages", asked)
	}
}

func TestOnTheSameComputerTheAddressIsItsOwn(t *testing.T) {
	t.Parallel()
	for written, want := range map[string]bool{"http://localhost:5173/cart": true, "http://localhost/": false, "http://localhost.elsewhere.test:80/": false, "file://localhost:1/etc": false} {
		if got := isAt(written, netip.Addr{}); got != want {
			t.Errorf("%s is the own computer: %v", strings.TrimSpace(written), got)
		}
	}
}
