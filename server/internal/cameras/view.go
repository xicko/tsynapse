package cameras

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type message struct {
	kind websocket.MessageType
	data []byte
}

type view struct {
	context   context.Context
	viewer    identity.Caller
	shown     CameraView
	stream    *nodelink.Stream
	limits    limits
	announced chan struct{}
	recorded  chan struct{}
	over      chan struct{}

	mutex    sync.Mutex
	ended    nodelink.CameraEnd
	endedBy  identity.Caller
	alone    *time.Timer
	screen   *screen
	underway int
}

func newView(ctx context.Context, viewer identity.Caller, shown CameraView, stream *nodelink.Stream, limits limits) *view {
	opened := &view{
		context: ctx, viewer: viewer, shown: shown, stream: stream, limits: limits,
		announced: make(chan struct{}), recorded: make(chan struct{}), over: make(chan struct{}),
	}
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	opened.alone = time.AfterFunc(limits.unseen, func() { opened.stop(nodelink.CameraLeft) })
	return opened
}

func (v *view) run() nodelink.CameraEnd {
	defer v.stream.Close()
	ctx, cancel := context.WithCancel(v.context)
	defer cancel()
	go func() {
		<-v.over
		cancel()
	}()
	for {
		var output nodelink.CameraOutput
		if err := v.stream.Receive(ctx, &output); err != nil {
			return v.stop(nodelink.CameraOther)
		}
		if output.Ended != "" {
			return v.stop(known(output.Ended))
		}
		if len(output.Picture) > 0 {
			v.show(message{kind: websocket.MessageBinary, data: append(binary.BigEndian.AppendUint64(nil, uint64(max(output.TakenAt, 0))), output.Picture...)})
		}
		if output.Skipped {
			v.show(message{kind: websocket.MessageText, data: []byte(`{"skipped":true}`)})
		}
	}
}

func (v *view) stop(reason nodelink.CameraEnd) nodelink.CameraEnd {
	by := v.viewer
	if reason == nodelink.CameraStopped {
		by = identity.Caller{Login: v.viewer.Login, DeviceID: v.shown.DeviceID}
	}
	return v.stopBy(by, reason)
}

func (v *view) stopBy(caller identity.Caller, reason nodelink.CameraEnd) nodelink.CameraEnd {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if v.ended == "" {
		v.ended, v.endedBy = reason, caller
		v.alone.Stop()
		close(v.over)
	}
	return v.ended
}

func (v *view) whoEnded() context.Context {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	return identity.WithCaller(v.context, v.endedBy)
}

func (v *view) reason() string {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	return string(v.ended)
}

func (v *view) show(shown message) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if shown.kind == websocket.MessageBinary {
		v.underway += len(shown.data)
	}
	if v.screen != nil {
		v.screen.put(shown)
	}
}

func (v *view) attach(arriving *screen) {
	v.mutex.Lock()
	v.alone.Stop()
	if v.screen != nil {
		close(v.screen.replaced)
	}
	v.screen = arriving
	missed := v.underway
	v.underway = 0
	v.mutex.Unlock()
	v.send(nodelink.CameraInput{Acknowledged: missed})
}

func (v *view) detach(leaving *screen, isDone bool) {
	v.mutex.Lock()
	isShown := v.screen == leaving
	if isShown {
		v.screen = nil
		if v.ended == "" {
			v.alone.Reset(v.limits.left)
		}
	}
	v.mutex.Unlock()
	if isShown && isDone {
		v.stop(nodelink.CameraLeft)
	}
}

func (v *view) hear(from *screen, text []byte) bool {
	var notice struct {
		Acknowledged int            `json:"acknowledged"`
		Quality      *CameraQuality `json:"quality"`
	}
	if err := json.Unmarshal(text, &notice); err != nil || notice.Acknowledged < 0 {
		return false
	}
	if notice.Quality != nil && !nodelink.CameraQuality(*notice.Quality).Valid() {
		return false
	}
	v.mutex.Lock()
	isShown, arrived := v.screen == from, min(notice.Acknowledged, v.underway)
	if isShown {
		v.underway -= arrived
	}
	v.mutex.Unlock()
	if isShown {
		v.send(nodelink.CameraInput{Acknowledged: arrived, Quality: (*nodelink.CameraQuality)(notice.Quality)})
	}
	return true
}

func (v *view) send(input nodelink.CameraInput) {
	if input.Acknowledged > 0 || input.Quality != nil {
		_ = v.stream.Send(v.context, input)
	}
}
