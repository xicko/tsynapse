package folders

import (
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Verdict string

const (
	InSync    Verdict = "in_sync"
	Ahead     Verdict = "ahead"
	Behind    Verdict = "behind"
	Working   Verdict = "working"
	Stuck     Verdict = "stuck"
	Unwatched Verdict = "unwatched"
	Apart     Verdict = "apart"
	Alone     Verdict = "alone"
	Paused    Verdict = "paused"
	Untold    Verdict = "untold"
)

type holder struct {
	nodeID   string
	engineID string
	told     *nodelink.FolderState
}

func (h holder) peer(other holder) nodelink.FolderPeerState {
	if h.told != nil {
		for _, peer := range h.told.Peers {
			if peer.EngineID == other.engineID {
				return peer
			}
		}
	}
	return nodelink.FolderPeerState{}
}

func (h holder) isLinkedTo(other holder) bool {
	return h.peer(other).IsLinked || other.peer(h).IsLinked
}

func (h holder) hasSeenAll(others []holder) bool {
	return !slices.ContainsFunc(others, func(other holder) bool {
		return h.isLinkedTo(other) && other.told != nil && h.peer(other).Seen < other.told.Sequence
	})
}

func (h holder) isDone(others []holder) bool {
	return h.told != nil && h.told.Phase == nodelink.FolderRests && h.told.Missing == 0 && h.told.Failed == 0 && !h.told.IsUnwatched && h.hasSeenAll(others)
}

func judge(folderID string, holders []holder) []FolderState {
	states := make([]FolderState, 0, len(holders))
	for _, own := range holders {
		together, apart := reachedFrom(own, holders)
		state := FolderState{FolderID: folderID, NodeID: own.nodeID, State: verdictOn(own, together, apart)}
		switch state.State {
		case InSync:
			state.Others = nodeIDsOf(together)
		case Behind:
			state.Files, state.Bytes = own.told.Missing, own.told.Bytes
		case Stuck:
			state.Files, state.Leftovers, state.Unread = own.told.Failed, own.told.Leftovers, own.told.Unread
		case Apart:
			state.Others = nodeIDsOf(apart)
			state.Reason, state.Since = whyApart(own, apart)
		case Ahead, Working, Unwatched, Alone, Paused, Untold:
		}
		states = append(states, state)
	}
	return states
}

func verdictOn(own holder, together, apart []holder) Verdict {
	isUntold := func(other holder) bool { return other.told == nil }
	group := append([]holder{own}, together...)
	isUnfinished := func(other holder) bool { return !other.isDone(group) }
	switch {
	case isUntold(own):
		return Untold
	case own.told.Phase == nodelink.FolderPaused:
		return Paused
	case own.told.Phase == nodelink.FolderFails:
		return Stuck
	case len(apart) > 0:
		return Apart
	case len(together) == 0:
		return Alone
	case own.told.Phase == nodelink.FolderRests && own.told.Failed > 0:
		return Stuck
	case own.told.Missing > 0:
		return Behind
	case own.told.IsUnwatched:
		return Unwatched
	case !own.isDone(group):
		return Working
	case slices.ContainsFunc(together, isUntold):
		return Untold
	case slices.ContainsFunc(together, isUnfinished):
		return Ahead
	default:
		return InSync
	}
}

func reachedFrom(own holder, holders []holder) (together, apart []holder) {
	reached := []holder{own}
	left := slices.DeleteFunc(slices.Clone(holders), func(other holder) bool { return other.nodeID == own.nodeID })
	for next := 0; next < len(reached); next++ {
		var still []holder
		for _, other := range left {
			if reached[next].isLinkedTo(other) {
				reached = append(reached, other)
			} else {
				still = append(still, other)
			}
		}
		left = still
	}
	return reached[1:], left
}

func whyApart(own holder, apart []holder) (reason string, since *time.Time) {
	var weak nodelink.FolderObstacle
	for _, other := range apart {
		for _, seen := range []nodelink.FolderPeerState{own.peer(other), other.peer(own)} {
			if seen.LastSeen != nil && (since == nil || seen.LastSeen.After(*since)) {
				since = seen.LastSeen
			}
			switch {
			case reason != "" || seen.Obstacle == "":
			case seen.Obstacle == nodelink.FolderPeerNoAddress:
				weak = seen.Obstacle
			default:
				reason = string(seen.Obstacle)
			}
		}
	}
	if reason == "" {
		reason = string(weak)
	}
	return reason, since
}

func nodeIDsOf(holders []holder) []string {
	nodeIDs := make([]string, 0, len(holders))
	for _, one := range holders {
		nodeIDs = append(nodeIDs, one.nodeID)
	}
	return nodeIDs
}
