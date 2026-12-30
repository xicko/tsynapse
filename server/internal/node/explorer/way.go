package explorer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/straight"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	straightPatience = 5 * time.Second
	hubPatience      = 20 * time.Second
	soonestStraight  = 30 * time.Second
	latestStraight   = 10 * time.Minute
	longestSeen      = 64 << 10
)

type post func(ctx context.Context, call node.Call) (*http.Response, error)

type way struct {
	hub   func() node.Caller
	toHub post
	reach func(address, deviceID string) (post, error)
	host  nodelink.ExplorerHost

	number   int64
	near     *near
	triedAt  time.Time
	tryAfter time.Duration
}

type near struct {
	send  post
	key   string
	proof string
}

func (e *Executor) wayTo(host nodelink.ExplorerHost) *way {
	return &way{hub: e.hubNow, toHub: e.sender.post, reach: e.reach, host: host}
}

func (e *Executor) hubNow() node.Caller {
	if linked := e.hub.Load(); linked != nil {
		return *linked
	}
	return nil
}

func (e *Executor) reachComputer(address, deviceID string) (post, error) {
	settings := e.settings
	settings.HubURL, settings.HubDevice, settings.StateDir = address, deviceID, ""
	requests, err := node.NewHubRequests(settings)
	if err != nil {
		return nil, err
	}
	return requests.Do, nil
}

func isAway(err error) bool {
	var said *nodelink.Error
	if err == nil {
		return false
	}
	if !errors.As(err, &said) {
		return true
	}
	return said.Code == nodelink.CodeExplorerUnreachable || said.Code == nodelink.CodeUnavailable || said.Code == nodelink.CodeForbidden
}

func (w *way) ask(ctx context.Context, visit nodelink.ExplorerVisit, content []byte) (seen nodelink.ExplorerSeen, hasTried bool, err error) {
	visit.Guest, visit.Length = w.host.Guest.ID, int64(len(content))
	if w.near == nil && clock.AwakeSince(w.triedAt) >= w.tryAfter {
		w.meet(ctx)
	}
	for ; w.near != nil; hasTried = true {
		seen, err = w.near.ask(ctx, w.numbered(visit), content)
		if !isAway(err) || ctx.Err() != nil {
			return seen, hasTried, err
		}
		w.near, w.triedAt = nil, time.Now()
		if !hasTried {
			w.meet(ctx)
		}
	}
	seen, err = w.throughHub(ctx, w.numbered(visit), content)
	return seen, hasTried, err
}

func (w *way) numbered(visit nodelink.ExplorerVisit) nodelink.ExplorerVisit {
	w.number++
	visit.Number = w.number
	return visit
}

func (w *way) meet(ctx context.Context) {
	w.triedAt = time.Now()
	w.tryAfter = min(max(soonestStraight, 2*w.tryAfter), latestStraight)
	hub := w.hub()
	if hub == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, straightPatience)
	defer cancel()
	var met nodelink.ExplorerMet
	if hub.Call(ctx, nodelink.MethodExplorerMeet, nodelink.ExplorerMeet{DeviceID: w.host.DeviceID, Guest: w.host.Guest.ID}, &met) != nil {
		return
	}
	send, err := w.reach(met.ComputerURL, w.host.DeviceID)
	if err != nil {
		return
	}
	found := &near{send: send, key: met.SenderKey, proof: met.ReceiverKey}
	if _, err := found.ask(ctx, nodelink.ExplorerVisit{Do: nodelink.VisitLook}, nil); !isAway(err) {
		w.near, w.tryAfter = found, 0
	}
}

func (n *near) ask(ctx context.Context, visit nodelink.ExplorerVisit, content []byte) (nodelink.ExplorerSeen, error) {
	var seen nodelink.ExplorerSeen
	line, err := json.Marshal(visit)
	if err != nil {
		return seen, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	silent := time.AfterFunc(silence, cancel)
	defer silent.Stop()
	line = append(line, '\n')
	answer, err := n.send(ctx, node.Call{
		Method: http.MethodPost,
		Path:   "/explorer/visits",
		Header: http.Header{"Content-Type": {visitType}, "Authorization": {"Bearer " + n.key}},
		Body:   noisy{from: io.MultiReader(bytes.NewReader(line), bytes.NewReader(content)), heard: func() { silent.Reset(silence) }},
		Length: int64(len(line) + len(content)),
	})
	if err != nil {
		return seen, err
	}
	defer func() { _ = answer.Body.Close() }()
	if answer.Header.Get(straight.Proof) != n.proof {
		return seen, errSilentThere
	}
	told, err := io.ReadAll(io.LimitReader(answer.Body, longestSeen))
	if err != nil {
		return seen, err
	}
	switch answer.StatusCode {
	case http.StatusOK:
		return seen, json.Unmarshal(told, &seen)
	case refusedStatus:
		var refused nodelink.Error
		if err := json.Unmarshal(told, &refused); err != nil {
			return seen, err
		}
		return seen, &refused
	default:
		return seen, errSilentThere
	}
}

type noisy struct {
	from  io.Reader
	heard func()
}

func (n noisy) Read(into []byte) (int, error) {
	n.heard()
	return n.from.Read(into)
}

func (w *way) throughHub(ctx context.Context, visit nodelink.ExplorerVisit, content []byte) (seen nodelink.ExplorerSeen, err error) {
	hub := w.hub()
	if hub == nil {
		return seen, errSilentThere
	}
	patience := hubPatience
	if len(content) > 0 {
		patience = piecePatience
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	var sending sync.WaitGroup
	if len(content) > 0 {
		var given nodelink.ExplorerTicket
		if err := hub.Call(ctx, nodelink.MethodExplorerRelay, nodelink.ExplorerRelay{DeviceID: w.host.DeviceID, Length: int64(len(content))}, &given); err != nil {
			return seen, err
		}
		visit.Ticket = given.Ticket
		sending.Go(func() {
			answer, err := w.toHub(ctx, node.Call{
				Method: http.MethodPost, Path: ticketsPath + given.Ticket, Header: http.Header{"Content-Type": {contentOfAFile}},
				Body: bytes.NewReader(content), Length: int64(len(content)),
			})
			if err == nil {
				_ = answer.Body.Close()
			}
		})
	}
	err = hub.Call(ctx, nodelink.MethodExplorerThere, nodelink.ExplorerThere{DeviceID: w.host.DeviceID, Visit: visit}, &seen)
	cancel()
	sending.Wait()
	return seen, err
}
