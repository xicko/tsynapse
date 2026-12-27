package folders

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var lastReached = time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)

func holds(name string, sequence int64, peers ...nodelink.FolderPeerState) holder {
	return holder{nodeID: name, engineID: name, told: &nodelink.FolderState{Phase: nodelink.FolderRests, Sequence: sequence, Peers: peers}}
}

func reaches(name string, seen int64) nodelink.FolderPeerState {
	return nodelink.FolderPeerState{EngineID: name, IsLinked: true, Seen: seen, LastSeen: &lastReached}
}

func misses(name string, seen int64, obstacle nodelink.FolderObstacle, lastSeen *time.Time) nodelink.FolderPeerState {
	return nodelink.FolderPeerState{EngineID: name, Seen: seen, Obstacle: obstacle, LastSeen: lastSeen}
}

func (h holder) with(change func(told *nodelink.FolderState)) holder {
	change(h.told)
	return h
}

func written(state FolderState) string {
	text := fmt.Sprintf("%s %s", state.NodeID, state.State)
	if len(state.Others) > 0 {
		text += fmt.Sprintf(" %v", state.Others)
	}
	if state.Files+state.Bytes > 0 {
		text += fmt.Sprintf(" %d/%d", state.Files, state.Bytes)
	}
	if state.Leftovers > 0 {
		text += fmt.Sprintf(" with %d left over", state.Leftovers)
	}
	if state.Unread > 0 {
		text += fmt.Sprintf(" with %d unread", state.Unread)
	}
	if state.Reason != "" {
		text += " " + state.Reason
	}
	if state.Since != nil {
		text += " " + state.Since.Format(time.TimeOnly)
	}
	return text
}

func TestInSyncNeedsAProofFromEverySide(t *testing.T) {
	t.Parallel()
	older := holder{nodeID: "b", engineID: "b"}
	silent, refused, none := nodelink.FolderPeerSilent, nodelink.FolderPeerRefuses, nodelink.FolderPeerNoAddress
	for name, test := range map[string]struct {
		holders []holder
		want    []string
	}{
		"both have seen the whole list of the other": {
			[]holder{holds("a", 3, reaches("b", 3)), holds("b", 3, reaches("a", 3))},
			[]string{"a in_sync [b]", "b in_sync [a]"},
		},
		"just connected, and nobody knows the files of the other": {
			[]holder{holds("a", 1, reaches("b", 0)), holds("b", 1, reaches("a", 0))},
			[]string{"a working", "b working"},
		},
		"one has a new file that the other has not heard of": {
			[]holder{holds("a", 5, reaches("b", 3)), holds("b", 3, reaches("a", 3))},
			[]string{"a ahead", "b working"},
		},
		"a firewall on both, and never a word": {
			[]holder{holds("a", 1, misses("b", 0, silent, nil)), holds("b", 1, misses("a", 0, none, nil))},
			[]string{"a apart [b] silent", "b apart [a] silent"},
		},
		"cut off later, and both say that nothing is missing": {
			[]holder{holds("a", 5, misses("b", 3, refused, &lastReached)), holds("b", 3, misses("a", 3, none, &lastReached))},
			[]string{"a apart [b] refused 09:00:00", "b apart [a] refused 09:00:00"},
		},
		"files are still missing on one": {
			[]holder{holds("a", 9, reaches("b", 2)), holds("b", 2, reaches("a", 9)).with(func(told *nodelink.FolderState) {
				told.Phase, told.Missing, told.Bytes = nodelink.FolderWorks, 7, 4096
			})},
			[]string{"a ahead", "b behind 7/4096"},
		},
		"some files cannot be written": {
			[]holder{holds("a", 9, reaches("b", 2)), holds("b", 2, reaches("a", 9)).with(func(told *nodelink.FolderState) { told.Missing, told.Failed, told.Leftovers = 2, 2, 1 })},
			[]string{"a ahead", "b stuck 2/0 with 1 left over"},
		},
		"some files cannot be read": {
			[]holder{holds("a", 9, reaches("b", 9)), holds("b", 9, reaches("a", 9)).with(func(told *nodelink.FolderState) { told.Failed, told.Unread = 3, 2 })},
			[]string{"a ahead", "b stuck 3/0 with 2 unread"},
		},
		"the folder is stopped or paused on one": {
			[]holder{
				holds("a", 3, reaches("b", 3), reaches("c", 3)),
				holds("b", 3, reaches("a", 3)).with(func(told *nodelink.FolderState) { told.Phase = nodelink.FolderFails }),
				holds("c", 3, reaches("a", 3)).with(func(told *nodelink.FolderState) { told.Phase = nodelink.FolderPaused }),
			},
			[]string{"a ahead", "b stuck", "c paused"},
		},
		"changes are not noticed on one": {
			[]holder{holds("a", 3, reaches("b", 3)), holds("b", 3, reaches("a", 3)).with(func(told *nodelink.FolderState) { told.IsUnwatched = true })},
			[]string{"a ahead", "b unwatched"},
		},
		"an older computer does not tell, so nobody is sure": {
			[]holder{holds("a", 3, reaches("b", 3)), older},
			[]string{"a untold", "b untold"},
		},
		"no other computer is on": {
			[]holder{holds("a", 3, misses("b", 3, silent, &lastReached))},
			[]string{"a alone"},
		},
		"two reach each other only through a third": {
			[]holder{
				holds("a", 4, reaches("b", 4), misses("c", 1, silent, nil)),
				holds("b", 4, reaches("a", 4), reaches("c", 4)),
				holds("c", 4, reaches("b", 4), misses("a", 1, silent, nil)),
			},
			[]string{"a in_sync [b c]", "b in_sync [a c]", "c in_sync [b a]"},
		},
		"two are in sync, and nobody reaches the third": {
			[]holder{
				holds("a", 4, reaches("b", 4), misses("c", 0, silent, &lastReached)),
				holds("b", 4, reaches("a", 4), misses("c", 0, silent, nil)),
				holds("c", 1, misses("a", 0, none, nil), misses("b", 0, none, nil)),
			},
			[]string{"a apart [c] silent 09:00:00", "b apart [c] silent", "c apart [a b] silent 09:00:00"},
		},
		"empty folders": {
			[]holder{holds("a", 0, reaches("b", 0)), holds("b", 0, reaches("a", 0))},
			[]string{"a in_sync [b]", "b in_sync [a]"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, state := range judge("folder", test.holders) {
				got = append(got, written(state))
			}
			if !slices.Equal(got, test.want) {
				t.Fatalf("judged %q\n   want %q", got, test.want)
			}
		})
	}
}

func TestNoSingleDoubtLeavesTwoComputersInSync(t *testing.T) {
	t.Parallel()
	sound := func() []holder {
		return []holder{holds("a", 3, reaches("b", 3)), holds("b", 3, reaches("a", 3))}
	}
	doubts := map[string]func(told *nodelink.FolderState){
		"it works":            func(told *nodelink.FolderState) { told.Phase = nodelink.FolderWorks },
		"it is paused":        func(told *nodelink.FolderState) { told.Phase = nodelink.FolderPaused },
		"it is stopped":       func(told *nodelink.FolderState) { told.Phase = nodelink.FolderFails },
		"an unknown phase":    func(told *nodelink.FolderState) { told.Phase = "dreams" },
		"a file is missing":   func(told *nodelink.FolderState) { told.Missing = 1 },
		"a file was refused":  func(told *nodelink.FolderState) { told.Failed = 1 },
		"nobody watches it":   func(told *nodelink.FolderState) { told.IsUnwatched = true },
		"it has seen less":    func(told *nodelink.FolderState) { told.Peers[0].Seen = 2 },
		"it has a new file":   func(told *nodelink.FolderState) { told.Sequence = 4 },
		"it knows no peer":    func(told *nodelink.FolderState) { told.Peers = nil },
		"it says nothing yet": func(told *nodelink.FolderState) { *told = nodelink.FolderState{} },
	}
	if states := judge("folder", sound()); states[0].State != InSync || states[1].State != InSync {
		t.Fatalf("two sound computers are %+v", states)
	}
	for name, doubt := range doubts {
		for index := range sound() {
			holders := sound()
			doubt(holders[index].told)
			for _, state := range judge("folder", holders) {
				if state.State == InSync {
					t.Errorf("%s on %s, and %s is said to be in sync", name, holders[index].nodeID, state.NodeID)
				}
			}
		}
	}
	for index := range sound() {
		holders := sound()
		holders[index].told = nil
		if states := judge("folder", holders); states[0].State == InSync || states[1].State == InSync {
			t.Errorf("%s says nothing, and the folder is said to be in sync", holders[index].nodeID)
		}
	}
	if !reflect.DeepEqual(judge("folder", nil), []FolderState{}) {
		t.Error("a folder on no computer has a state")
	}
}
