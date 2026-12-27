package folders

import (
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const atticEngine = "CCCCCCC-CCCCCCC-CCCCCCC-CCCCCCC-CCCCCCC-CCCCCCC-CCCCCCC-CCCCCCC"

func TestComputersThatDoNotReachEachOtherForADayAreToldOnce(t *testing.T) {
	b := newBench(t)
	start := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	now := start
	b.service.dependencies.Now = func() time.Time { return now }
	folder := b.create(map[string]any{"name": "Secret plans", "computers": on(tower, laptop, attic)})
	engines := map[string]string{tower: towerEngine, laptop: laptopEngine, attic: atticEngine}
	for nodeID, engineID := range engines {
		b.tells(nodeID, engineID, 22000, "")
	}
	asked := 0
	links := map[string]string{tower: laptop, laptop: tower}
	lastSeen := start.Add(-10 * time.Hour)
	b.fixture.Nodes.Handlers[nodelink.MethodFoldersState] = func(nodeID string, _ any) (any, error) {
		b.mutex.Lock()
		defer b.mutex.Unlock()
		asked++
		state := nodelink.FolderState{ID: folder.ID, Phase: nodelink.FolderRests}
		for _, wanted := range b.wanted(nodeID) {
			state.Joining = wanted.Joining
		}
		for other, engineID := range engines {
			if other != nodeID {
				state.Peers = append(state.Peers, nodelink.FolderPeerState{EngineID: engineID, IsLinked: links[nodeID] == other, LastSeen: &lastSeen, Obstacle: nodelink.FolderPeerSilent})
			}
		}
		return nodelink.FolderStates{Folders: []nodelink.FolderState{state}}, nil
	}
	look := func() map[string]core.Finding {
		t.Helper()
		findings, err := b.service.Checks()[0].Look(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		found := map[string]core.Finding{}
		for _, finding := range findings {
			found[finding.DeviceID] = finding
		}
		return found
	}
	want := func(why string, level, keeps int32) core.Finding {
		t.Helper()
		found := look()
		if found[attic].Level != level || found[attic].Keeps != keeps {
			t.Fatalf("%s after %s: %+v, want level %d and keeps %d", why, now.Sub(start), found[attic], level, keeps)
		}
		for _, nodeID := range []string{tower, laptop} {
			if found[nodeID].Level != 0 {
				t.Fatalf("%s: %+v is told, too", why, found[nodeID])
			}
		}
		return found[attic]
	}

	want("cut off for some hours", 0, 1)
	now = start.Add(10 * time.Minute)
	want("nobody is asked again so soon", 0, 1)
	if asked != 3 {
		t.Fatalf("the computers were asked %d times", asked)
	}
	now = start.Add(14 * time.Hour)
	told := want("a day", 1, 1)
	if !strings.HasPrefix(told.Title.String(), strings.ToLower(attic)+" is not in sync with "+strings.ToLower(tower)) || strings.Contains(told.Title.String()+told.Detail.String()+told.Action.String()+told.Over.String(), "Secret") {
		t.Fatalf("the owner reads %+v", told)
	}
	now = now.Add(lookSeldom)
	b.link(tower, laptop)
	want("off for a while", 0, 1)

	now = now.Add(lookSeldom)
	b.link(tower, laptop, attic)
	want("just on again after days", 0, 1)
	now = now.Add(apartWhileOn)
	want("still apart an hour later", 1, 1)
	now = now.Add(lookSeldom)
	links[attic] = tower
	want("reached", 0, 0)
	now = now.Add(lookSeldom)
	b.service.dependencies.Now = func() time.Time { return start }
	want("a clock that went back", 0, 0)
}
