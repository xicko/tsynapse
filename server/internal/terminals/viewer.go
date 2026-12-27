package terminals

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	messageLimit = 1 << 20
	outputSize   = 32 << 10
	largestSide  = 1000

	statusReplaced websocket.StatusCode = 4001
	statusGone     websocket.StatusCode = 4004
)

type limits struct {
	alone   time.Duration
	ended   time.Duration
	sweep   time.Duration
	retry   time.Duration
	catchUp time.Duration
	ping    time.Duration
	silence time.Duration
}

var defaultLimits = limits{
	alone:   nodelink.TerminalLifeAlone,
	ended:   nodelink.TerminalLifeAtAPrompt,
	sweep:   time.Minute,
	retry:   30 * time.Second,
	catchUp: 2 * time.Second,
	ping:    30 * time.Second,
	silence: 2 * time.Minute,
}

type goodbye struct {
	status websocket.StatusCode
	reason string
}

type windowSize struct {
	Columns uint16 `json:"columns"`
	Rows    uint16 `json:"rows"`
}

type exitNotice struct {
	ExitCode int `json:"exitCode"`
}

type replay struct {
	Bytes    int    `json:"bytes"`
	Complete bool   `json:"complete"`
	Modes    string `json:"modes"`
	Skipped  int64  `json:"skipped,omitempty"`
}

type replayNotice struct {
	Replay replay `json:"replay"`
}

type nodeNotice struct {
	Node string `json:"node"`
}

type inputNotice struct {
	Input int `json:"input"`
}

type clientNotice struct {
	windowSize
	Acknowledged *int `json:"acknowledged"`
}

type viewer struct {
	session    *session
	connection *websocket.Conn
	limits     limits
	arrival    arrival
	news       chan struct{}
	room       chan struct{}
	dismissal  chan goodbye
	progress   atomic.Uint64
	allowance  allowance
	promised   int
	isBehind   bool
	knowsAway  bool
	left       bool
	concluded  bool
	confirmed  bool
}

func newViewer(session *session, connection *websocket.Conn, limits limits, arrival arrival) *viewer {
	return &viewer{
		session:    session,
		connection: connection,
		limits:     limits,
		arrival:    arrival,
		news:       make(chan struct{}, 1),
		room:       make(chan struct{}, 1),
		dismissal:  make(chan goodbye, 1),
		allowance:  allowance{window: arrival.window},
	}
}

func (v *viewer) dismiss(status websocket.StatusCode, reason string) {
	select {
	case v.dismissal <- goodbye{status: status, reason: reason}:
	default:
	}
}

func (v *viewer) serve(ctx context.Context) (sawTheEnd bool) {
	ctx, leave := context.WithCancel(ctx)
	defer leave()
	var group sync.WaitGroup
	group.Go(func() {
		defer leave()
		v.read(ctx)
	})
	group.Go(func() {
		defer leave()
		v.write(ctx)
	})
	select {
	case farewell := <-v.dismissal:
		_ = v.connection.Close(farewell.status, farewell.reason)
	case <-ctx.Done():
	}
	leave()
	_ = v.connection.CloseNow()
	group.Wait()
	return v.confirmed || v.concluded && v.left
}

func (v *viewer) read(ctx context.Context) {
	for {
		kind, message, err := v.connection.Read(ctx)
		if err != nil {
			status := websocket.CloseStatus(err)
			v.left = status == websocket.StatusNormalClosure || status == websocket.StatusNoStatusRcvd
			return
		}
		if kind == websocket.MessageBinary {
			v.session.enter(ctx, v, message)
			continue
		}
		if !v.obey(message) {
			_ = v.connection.Close(websocket.StatusPolicyViolation, "a text frame must be a size from 1x1 to 1000x1000 or acknowledge received bytes")
			return
		}
	}
}

func (v *viewer) obey(message []byte) bool {
	var notice clientNotice
	if err := json.Unmarshal(message, &notice); err != nil {
		return false
	}
	if notice.Acknowledged != nil {
		restored := v.allowance.restore(*notice.Acknowledged)
		poke.Send(v.news)
		return restored
	}
	if !notice.valid() {
		return false
	}
	v.session.resize(v, notice.windowSize)
	return true
}

func (v *viewer) write(ctx context.Context) {
	var tests sync.WaitGroup
	defer tests.Wait()
	ctx, leave := context.WithCancel(ctx)
	defer leave()
	ticker := time.NewTicker(v.limits.ping)
	defer ticker.Stop()
	v.waitForTheNode(ctx)
	buffer := make([]byte, outputSize)
	for {
		next := v.session.next(v, buffer[:v.allowance.left(outputSize)])
		if next.notice != nil {
			if v.announce(ctx, next.notice) != nil {
				return
			}
			continue
		}
		if room := v.session.promiseRoom(v); room > 0 && v.announce(ctx, inputNotice{Input: room}) != nil {
			return
		}
		if next.count > 0 {
			v.allowance.spend(next.count)
			if v.send(ctx, websocket.MessageBinary, buffer[:next.count]) != nil {
				return
			}
			v.session.delivered(v, next.count)
			continue
		}
		if next.ended != nil {
			v.conclude(ctx, *next.ended)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-v.news:
		case <-ticker.C:
			if v.send(ctx, websocket.MessageBinary, nil) != nil {
				return
			}
			tests.Go(func() {
				if !v.answers(ctx) {
					leave()
				}
			})
		}
	}
}

func (v *viewer) waitForTheNode(ctx context.Context) {
	enough := time.NewTimer(v.limits.catchUp)
	defer enough.Stop()
	for !v.session.isUpToDate() {
		select {
		case <-v.news:
		case <-enough.C:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (v *viewer) conclude(ctx context.Context, ended ending) {
	farewell := goodbye{status: statusGone, reason: "the terminal was lost"}
	if !ended.lost {
		farewell = goodbye{status: websocket.StatusNormalClosure}
		if v.announce(ctx, exitNotice{ExitCode: ended.exitCode}) != nil {
			return
		}
	} else if v.send(ctx, websocket.MessageBinary, nil) != nil {
		return
	}
	v.concluded = true
	if v.ping(ctx) != nil {
		return
	}
	v.confirmed = true
	_ = v.connection.Close(farewell.status, farewell.reason)
}

func (v *viewer) announce(ctx context.Context, notice any) error {
	message, err := json.Marshal(notice)
	if err != nil {
		return err
	}
	return v.send(ctx, websocket.MessageText, message)
}

func (v *viewer) send(ctx context.Context, kind websocket.MessageType, message []byte) error {
	ctx, cancel := context.WithTimeout(ctx, v.limits.silence)
	defer cancel()
	return v.connection.Write(ctx, kind, message)
}

func (v *viewer) answers(ctx context.Context) bool {
	before := v.progress.Load()
	waiting, cancel := context.WithTimeout(ctx, v.limits.silence)
	defer cancel()
	err := v.connection.Ping(waiting)
	unanswered := err != nil && errors.Is(waiting.Err(), context.DeadlineExceeded)
	return !unanswered || v.progress.Load() != before
}

func (v *viewer) ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, v.limits.silence)
	defer cancel()
	return v.connection.Ping(ctx)
}

func (s windowSize) valid() bool {
	return s.Columns >= 1 && s.Columns <= largestSide && s.Rows >= 1 && s.Rows <= largestSide
}

func standing(isAway bool) string {
	if isAway {
		return "away"
	}
	return "linked"
}
