package terminals

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	messageLimit = 1 << 20
	outputSize   = 32 << 10
	largestSide  = 1000

	statusReplaced websocket.StatusCode = 4001
	statusGone     websocket.StatusCode = 4004
)

type limits struct {
	grace   time.Duration
	ping    time.Duration
	silence time.Duration
}

var defaultLimits = limits{grace: 5 * time.Minute, ping: 30 * time.Second, silence: 2 * time.Minute}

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

type viewer struct {
	session    *session
	connection *websocket.Conn
	limits     limits
	news       chan struct{}
	room       chan struct{}
	dismissal  chan goodbye
	progress   atomic.Uint64
	left       bool
	concluded  bool
	confirmed  bool
}

func newViewer(session *session, connection *websocket.Conn, limits limits) *viewer {
	return &viewer{
		session:    session,
		connection: connection,
		limits:     limits,
		news:       make(chan struct{}, 1),
		room:       make(chan struct{}, 1),
		dismissal:  make(chan goodbye, 1),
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
		size, valid := parseSize(message)
		if !valid {
			_ = v.connection.Close(websocket.StatusPolicyViolation, "a text frame must be a size from 1x1 to 1000x1000")
			return
		}
		v.session.resize(v, size)
	}
}

func (v *viewer) write(ctx context.Context) {
	var tests sync.WaitGroup
	defer tests.Wait()
	ctx, leave := context.WithCancel(ctx)
	defer leave()
	ticker := time.NewTicker(v.limits.ping)
	defer ticker.Stop()
	buffer := make([]byte, outputSize)
	for {
		count, ended := v.session.next(v, buffer)
		if count > 0 {
			if v.send(ctx, websocket.MessageBinary, buffer[:count]) != nil {
				return
			}
			v.session.delivered(v, count)
			continue
		}
		if ended != nil {
			v.conclude(ctx, *ended)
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

func (v *viewer) conclude(ctx context.Context, ended ending) {
	last, kind, farewell := []byte(nil), websocket.MessageBinary, goodbye{status: statusGone, reason: "the terminal was lost"}
	if !ended.lost {
		notice, err := json.Marshal(exitNotice{ExitCode: ended.exitCode})
		if err != nil {
			return
		}
		last, kind, farewell = notice, websocket.MessageText, goodbye{status: websocket.StatusNormalClosure}
	}
	if v.send(ctx, kind, last) != nil {
		return
	}
	v.concluded = true
	if v.ping(ctx) != nil {
		return
	}
	v.confirmed = true
	_ = v.connection.Close(farewell.status, farewell.reason)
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

func parseSize(message []byte) (windowSize, bool) {
	var size windowSize
	if err := json.Unmarshal(message, &size); err != nil {
		return windowSize{}, false
	}
	return size, size.Columns >= 1 && size.Columns <= largestSide && size.Rows >= 1 && size.Rows <= largestSide
}
