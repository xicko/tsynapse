package agents

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	watchRetry  = 5 * time.Second
	knownPlaces = 500
)

type liveViews struct {
	mutex   sync.Mutex
	views   map[uuid.UUID]*liveView
	stopped chan struct{}
	once    sync.Once
	group   sync.WaitGroup
}

type liveView struct {
	board  *livetext.Board
	nodeID string
	users  int
	leave  context.CancelFunc
	linked chan struct{}
	told   chan struct{}
	old    chan struct{}

	mutex   sync.Mutex
	last    int64
	places  []place
	waiting map[string]int64
}

type place struct {
	number   int64
	sequence int64
}

func (c *change) keepPlace(number int64, isStored bool) {
	kept := place{number: number}
	if isStored {
		kept.sequence = c.session.LastSequence
	}
	c.places = append(c.places, kept)
}

func newLiveViews() *liveViews {
	return &liveViews{views: map[uuid.UUID]*liveView{}, stopped: make(chan struct{})}
}

func (l *liveViews) stop() {
	l.once.Do(func() {
		l.mutex.Lock()
		defer l.mutex.Unlock()
		close(l.stopped)
		for _, view := range l.views {
			view.leave()
		}
	})
	l.group.Wait()
}

func (s *Service) join(session store.AgentSession) (view *liveView, leave func(), isOpen bool) {
	s.live.mutex.Lock()
	defer s.live.mutex.Unlock()
	select {
	case <-s.live.stopped:
		return nil, nil, false
	default:
	}
	view = s.live.views[session.ID]
	if view == nil {
		ctx, cancel := context.WithCancel(context.Background())
		view = &liveView{
			board:   livetext.NewBoard(),
			nodeID:  session.NodeID,
			leave:   cancel,
			linked:  make(chan struct{}, 1),
			told:    make(chan struct{}),
			old:     make(chan struct{}),
			waiting: map[string]int64{},
		}
		s.live.views[session.ID] = view
		s.live.group.Go(func() { s.watch(ctx, session.ID, view) })
	}
	view.users++
	return view, sync.OnceFunc(func() { s.live.quit(session.ID, view) }), true
}

func (l *liveViews) quit(sessionID uuid.UUID, view *liveView) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	view.users--
	if view.users == 0 {
		view.leave()
		delete(l.views, sessionID)
	}
}

func (l *liveViews) wake(nodeID string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for _, view := range l.views {
		if view.nodeID != nodeID {
			continue
		}
		poke.Send(view.linked)
	}
}

func (l *liveViews) stored(session store.AgentSession, places []place) {
	l.mutex.Lock()
	view := l.views[session.ID]
	l.mutex.Unlock()
	if view != nil {
		view.stored(places, isActive(session.State))
	}
}

func (s *Service) watch(ctx context.Context, sessionID uuid.UUID, view *liveView) {
	for ctx.Err() == nil {
		err := s.relay(ctx, sessionID, view)
		if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
			close(view.old)
			return
		}
		retry := time.NewTimer(watchRetry)
		select {
		case <-ctx.Done():
		case <-view.linked:
		case <-retry.C:
		}
		retry.Stop()
	}
}

func (s *Service) relay(ctx context.Context, sessionID uuid.UUID, view *liveView) error {
	stream, err := s.nodes.Open(ctx, view.nodeID, nodelink.MethodAgentWatch, nodelink.AgentWatch{SessionID: sessionID.String()})
	if err != nil {
		return err
	}
	defer stream.Close()
	for {
		var frame livetext.Frame
		if err := stream.Receive(ctx, &frame); err != nil {
			return err
		}
		view.show(frame)
	}
}

func (v *liveView) show(frame livetext.Frame) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	switch frame.Type {
	case livetext.Snapshot:
		v.replace(frame)
		select {
		case <-v.told:
		default:
			close(v.told)
		}
	case livetext.Open:
		v.board.Open(frame)
	case livetext.Text:
		v.board.Merge([]livetext.Block{{ID: frame.ID, At: frame.At, Text: frame.Text}})
	case livetext.Done:
		v.settle(frame.ID, frame.Sequence)
	}
}

func (v *liveView) replace(frame livetext.Frame) {
	ended := map[string]int64{}
	for _, ending := range frame.Ended {
		ended[ending.ID] = ending.Sequence
	}
	for _, id := range v.board.OpenBlocks() {
		isStillOpen := slices.ContainsFunc(frame.Blocks, func(block livetext.Block) bool { return block.ID == id })
		if !isStillOpen {
			v.settle(id, ended[id])
		}
	}
	v.board.Merge(frame.Blocks)
}

func (v *liveView) settle(id string, number int64) {
	if number > v.last && slices.Contains(v.board.OpenBlocks(), id) {
		v.waiting[id] = number
		return
	}
	delete(v.waiting, id)
	at := slices.IndexFunc(v.places, func(known place) bool { return known.number == number })
	if at < 0 {
		v.board.End(id, 0)
		return
	}
	v.board.End(id, v.places[at].sequence)
}

func (v *liveView) stored(places []place, goesOn bool) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	for _, known := range places {
		v.places = append(v.places, known)
		v.last = max(v.last, known.number)
	}
	v.places = slices.Clone(v.places[max(0, len(v.places)-knownPlaces):])
	for id, number := range v.waiting {
		if number <= v.last {
			v.settle(id, number)
		}
	}
	if !goesOn {
		clear(v.waiting)
		v.board.Clear()
	}
}
