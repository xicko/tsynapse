package folders

import (
	"context"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	stateIdle  = "idle"
	stateError = "error"

	stillHoldsIgnored = "directory has been deleted on a remote device but contains ignored files"
)

var whileReading = []string{"scan: ", "hashing: "}

type live struct {
	client  client
	devices []device
	folders []liveFolder
}

type liveFolder struct {
	id       string
	joining  string
	isPaused bool
	peers    []string
}

type links struct {
	Connections map[string]struct {
		Connected bool `json:"connected"`
	} `json:"connections"`
}

type lastLinks map[string]struct {
	LastSeen time.Time `json:"lastSeen"`
}

type folderStatus struct {
	State          string           `json:"state"`
	Error          string           `json:"error"`
	NeedTotalItems int64            `json:"needTotalItems"`
	NeedBytes      int64            `json:"needBytes"`
	PullErrors     int64            `json:"pullErrors"`
	WatchError     string           `json:"watchError"`
	Sequence       int64            `json:"sequence"`
	RemoteSequence map[string]int64 `json:"remoteSequence"`
}

type folderErrors struct {
	Errors []struct {
		Path  string `json:"path"`
		Error string `json:"error"`
	} `json:"errors"`
}

func (k *keeper) show(running live) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.live = &running
}

func (k *keeper) shown() *live {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	return k.live
}

func (k *keeper) states(ctx context.Context) (nodelink.FolderStates, error) {
	told := nodelink.FolderStates{Folders: []nodelink.FolderState{}}
	running := k.shown()
	if running == nil {
		return told, nil
	}
	peers, err := running.peers(ctx)
	if err != nil {
		return told, err
	}
	for _, folder := range running.folders {
		state, err := running.state(ctx, folder, peers)
		if err != nil {
			return told, err
		}
		if state.Phase == nodelink.FolderFails {
			k.lookWhetherGone(folder.id)
		}
		told.Folders = append(told.Folders, state)
	}
	return told, nil
}

func (l *live) peers(ctx context.Context) (map[string]nodelink.FolderPeerState, error) {
	var linked links
	if err := l.client.call(ctx, http.MethodGet, "system/connections", nil, &linked); err != nil {
		return nil, err
	}
	var before lastLinks
	if err := l.client.call(ctx, http.MethodGet, "stats/device", nil, &before); err != nil {
		return nil, err
	}
	now, err := l.client.status(ctx)
	if err != nil {
		return nil, err
	}
	peers := make(map[string]nodelink.FolderPeerState, len(l.devices))
	for _, known := range l.devices {
		peer := nodelink.FolderPeerState{EngineID: known.ID, IsLinked: linked.Connections[known.ID].Connected}
		if at := before[known.ID].LastSeen.UTC(); at.Unix() > 0 {
			peer.LastSeen = &at
		}
		if !peer.IsLinked {
			peer.Obstacle = obstacleTo(known, now.Calls)
		}
		peers[known.ID] = peer
	}
	return peers, nil
}

func (l *live) state(ctx context.Context, folder liveFolder, peers map[string]nodelink.FolderPeerState) (nodelink.FolderState, error) {
	state := nodelink.FolderState{ID: folder.id, Joining: folder.joining, Phase: nodelink.FolderPaused, Peers: []nodelink.FolderPeerState{}}
	var now folderStatus
	if !folder.isPaused {
		if err := l.client.call(ctx, http.MethodGet, "db/status?folder="+url.QueryEscape(folder.id), nil, &now); err != nil {
			return state, err
		}
		state.Phase, state.IsUnwatched = phaseOf(now), now.WatchError != ""
		state.Missing, state.Bytes, state.Sequence = now.NeedTotalItems, now.NeedBytes, now.Sequence
	}
	if now.PullErrors > 0 {
		failed, err := l.failures(ctx, folder.id)
		if err != nil {
			return state, err
		}
		state.Failed, state.Leftovers, state.Unread = failed.all, failed.leftovers, failed.unread
	}
	for _, id := range folder.peers {
		peer := peers[id]
		peer.Seen = now.RemoteSequence[id]
		state.Peers = append(state.Peers, peer)
	}
	return state, nil
}

type failures struct {
	all, leftovers, unread int64
}

func (l *live) failures(ctx context.Context, folderID string) (found failures, err error) {
	var failed folderErrors
	if err := l.client.call(ctx, http.MethodGet, "folder/errors?folder="+url.QueryEscape(folderID), nil, &failed); err != nil {
		return found, err
	}
	isLeft := map[string]bool{}
	for _, one := range failed.Errors {
		began := func(words string) bool { return strings.HasPrefix(one.Error, words) }
		switch {
		case strings.Contains(one.Error, stillHoldsIgnored):
			isLeft[one.Path] = true
		case slices.ContainsFunc(whileReading, began):
			found.unread++
		}
	}
	for path := range isLeft {
		if !isLeft[filepath.Dir(path)] {
			found.leftovers++
		}
	}
	found.all = int64(len(failed.Errors)-len(isLeft)) + found.leftovers
	return found, nil
}

func phaseOf(now folderStatus) nodelink.FolderPhase {
	switch {
	case now.Error != "" || now.State == stateError:
		return nodelink.FolderFails
	case now.State == stateIdle:
		return nodelink.FolderRests
	default:
		return nodelink.FolderWorks
	}
}

func obstacleTo(peer device, calls map[string]dial) nodelink.FolderObstacle {
	if slices.Equal(peer.Addresses, []string{withoutDiscovery}) {
		return nodelink.FolderPeerNoAddress
	}
	for _, address := range peer.Addresses {
		if call, wasCalled := calls[address]; wasCalled && call.Error != nil {
			return obstacleIn(*call.Error)
		}
	}
	return ""
}

func obstacleIn(problem string) nodelink.FolderObstacle {
	says := func(words ...string) bool {
		return slices.ContainsFunc(words, func(word string) bool { return strings.Contains(problem, word) })
	}
	switch {
	case says("timeout", "deadline exceeded", "timed out", "did not properly respond"):
		return nodelink.FolderPeerSilent
	case says("refused"):
		return nodelink.FolderPeerRefuses
	case says("no route", "unreachable", "is down"):
		return nodelink.FolderPeerNoWay
	default:
		return nodelink.FolderPeerBreaksOff
	}
}
