//go:build unix

package folders

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) engineSays(says map[string]string) {
	b.Helper()
	raw := map[string]json.RawMessage{}
	for what, text := range says {
		raw[what] = json.RawMessage(text)
	}
	content, err := json.Marshal(raw)
	if err == nil {
		err = os.WriteFile(filepath.Join(b.keeper.base, homeName, saysName), content, 0o600)
	}
	if err != nil {
		b.Fatal(err)
	}
}

func (b *bench) onlyState() nodelink.FolderState {
	b.Helper()
	told, err := b.keeper.states(b.Context())
	if err != nil || len(told.Folders) != 1 {
		b.Fatalf("the states are %+v, %v", told, err)
	}
	return told.Folders[0]
}

func TestTheStateIsWhatTheEngineSaysAndNamesNoFile(t *testing.T) {
	b := newBench(t)
	if told, err := b.keeper.states(t.Context()); err != nil || len(told.Folders) != 0 {
		t.Fatalf("without folders the states are %+v, %v", told, err)
	}
	personal := b.folder("Personal", nodelink.FolderPeer{Name: "attic", EngineID: otherID, Address: "127.0.0.9:22000"})
	b.want(personal)
	b.until("the engine can be asked", func() bool { return b.keeper.shown() != nil })

	b.engineSays(map[string]string{
		"calls":              `{"tcp://127.0.0.9:22000":{"error":"dial tcp 127.0.0.9:22000: i/o timeout"},"tcp://127.0.0.8:1":{"error":"refused"}}`,
		"system/connections": `{"connections":{"` + otherID + `":{"connected":false}}}`,
		"stats/device":       `{"` + otherID + `":{"lastSeen":"1970-01-01T01:00:00+01:00"}}`,
		personal.ID:          `{"state":"idle","sequence":5,"remoteSequence":{}}`,
	})
	want := nodelink.FolderState{ID: personal.ID, Joining: personal.Joining, Phase: nodelink.FolderRests, Sequence: 5, Peers: []nodelink.FolderPeerState{{EngineID: otherID, Obstacle: nodelink.FolderPeerSilent}}}
	if got := b.onlyState(); !reflect.DeepEqual(got, want) {
		t.Fatalf("a computer that was never reached: %+v, want %+v", got, want)
	}

	seen := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	failed := []string{
		`{"path":"project/note.txt","error":"syncing: no space left"}`,
		`{"path":"locked","error":"scan: open /home/me/Personal/locked: permission denied"}`,
		`{"path":"locked.txt","error":"hashing: open /home/me/Personal/locked.txt: permission denied"}`,
	}
	for _, path := range []string{"project", "project/a", "project/a/b", "project-two", "kept/old"} {
		failed = append(failed, fmt.Sprintf(`{"path":%q,"error":"syncing: delete dir: %s (see ignore documentation for (?d) prefix)"}`, path, stillHoldsIgnored))
	}
	b.engineSays(map[string]string{
		"calls":              `{"tcp://127.0.0.9:22000":{"error":null}}`,
		"system/connections": `{"connections":{"` + otherID + `":{"connected":true}}}`,
		"stats/device":       `{"` + otherID + `":{"lastSeen":"2026-12-26T11:00:00+02:00"}}`,
		personal.ID:          `{"state":"syncing","needTotalItems":7,"needBytes":4096,"pullErrors":6,"watchError":"failed to set up inotify handler","sequence":9,"remoteSequence":{"` + otherID + `":4}}`,
		"folder/errors":      "{\"errors\":[" + strings.Join(failed, ",") + "]}",
	})
	want.Phase, want.Missing, want.Bytes, want.Failed, want.Leftovers, want.Unread, want.Sequence, want.IsUnwatched = nodelink.FolderWorks, 7, 4096, 6, 3, 2, 9, true
	want.Peers = []nodelink.FolderPeerState{{EngineID: otherID, IsLinked: true, LastSeen: &seen, Seen: 4}}
	if got := b.onlyState(); !reflect.DeepEqual(got, want) {
		t.Fatalf("a computer that is reached: %+v, want %+v", got, want)
	}

	b.engineSays(map[string]string{personal.ID: `{"state":"error","error":"open /home/me/Personal/secret.txt: no space left"}`})
	if got, _ := json.Marshal(b.onlyState()); string(got) != `{"id":"`+personal.ID+`","joining":"`+personal.Joining+`","phase":"fails","peers":[{"engineId":"`+otherID+`"}]}` {
		t.Fatalf("a folder that Syncthing stopped: %s", got)
	}

	if err := os.RemoveAll(filepath.Join(b.home, "Synced", "Personal")); err != nil {
		t.Fatal(err)
	}
	b.want(personal)
	b.until("the folder rests", func() bool { return b.onlyState().Phase == nodelink.FolderPaused })
	b.want()
	b.until("nothing is left to ask", func() bool { return b.keeper.shown() == nil })
}

func TestWhyAComputerIsNotReached(t *testing.T) {
	t.Parallel()
	for problem, want := range map[string]nodelink.FolderObstacle{
		"read tcp 100.64.0.1:55380->100.64.0.2:22000: i/o timeout":                                                           nodelink.FolderPeerSilent,
		"dial tcp 100.64.0.2:22000: context deadline exceeded":                                                               nodelink.FolderPeerSilent,
		"connectex: A connection attempt failed because the connected party did not properly respond after a period of time": nodelink.FolderPeerSilent,
		"dial tcp 100.64.0.2:22000: connect: connection refused":                                                             nodelink.FolderPeerRefuses,
		"connectex: No connection could be made because the target machine actively refused it.":                             nodelink.FolderPeerRefuses,
		"dial tcp 100.64.0.2:22000: connect: no route to host":                                                               nodelink.FolderPeerNoWay,
		"connectex: A socket operation was attempted to an unreachable network.":                                             nodelink.FolderPeerNoWay,
		"remote error: tls: bad certificate":                                                                                 nodelink.FolderPeerBreaksOff,
	} {
		if got := obstacleIn(problem); got != want {
			t.Errorf("%q is %q, want %q", problem, got, want)
		}
	}
	if got := obstacleTo(device{Addresses: []string{withoutDiscovery}}, nil); got != nodelink.FolderPeerNoAddress {
		t.Errorf("without an address it is %q", got)
	}
	if got := obstacleTo(device{Addresses: []string{"tcp://100.64.0.2:22000"}}, map[string]dial{}); got != "" {
		t.Errorf("before the first call it is %q", got)
	}
}
