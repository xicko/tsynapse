//go:build darwin || linux

package agent

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheOwnerSeesWhatAnAgentRuns(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	sessionID := b.start(b.request("claude", folder, "serve My shop"))
	b.waitForText(sessionID, "serves My shop")
	other := b.start(b.request("claude", folder, "say nothing"))
	b.waitForText(other, "nothing")

	sites := func(sessionID string) []nodelink.AgentSite {
		var found nodelink.AgentSites
		if err := b.call(nodelink.MethodAgentSites, nodelink.AgentSitesAsk{SessionID: sessionID, DeviceID: "nPHONE"}, &found); err != nil {
			t.Fatal(err)
		}
		return found.Sites
	}
	found := sites(sessionID)
	if len(found) != 1 || found[0].Title != "My shop" || found[0].Port == 0 || found[0].IsOpen {
		t.Fatalf("the agent runs %+v", found)
	}
	if others := sites(other); len(others) != 0 {
		t.Fatalf("another agent runs %+v", others)
	}

	open := nodelink.AgentSiteOpen{SessionID: sessionID, Port: found[0].Port, Path: "/cart", DeviceID: "nPHONE"}
	var opened nodelink.AgentSiteOpened
	if err := b.call(nodelink.MethodAgentOpenSite, open, &opened); err != nil {
		t.Fatal(err)
	}
	address, err := url.Parse(opened.Address)
	if err != nil || address.Hostname() != "localhost" || address.Port() != strconv.Itoa(int(found[0].Port)) || address.Path != "/cart" {
		t.Fatalf("it opens at %q", opened.Address)
	}
	foreign := open
	foreign.SessionID = other
	if err := b.call(nodelink.MethodAgentOpenSite, foreign, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Fatalf("a page of another agent opened: %v", err)
	}
	for name, wrong := range map[string]nodelink.AgentSiteOpen{
		"no port": {SessionID: sessionID, DeviceID: "nPHONE"}, "no device": {SessionID: sessionID, Port: 80}, "a path as session": {SessionID: "../a", Port: 80, DeviceID: "nPHONE"},
	} {
		if err := b.call(nodelink.MethodAgentOpenSite, wrong, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, strings.TrimSuffix(opened.Address, "/cart"), http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	if response, err := http.DefaultClient.Do(request); err != nil || response.Body.Close() != nil {
		t.Fatal(err)
	}
}
