package livetexttest

import (
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/livetext"
)

type Screen struct {
	mutex  sync.Mutex
	open   []livetext.Block
	ended  map[string]livetext.Block
	places map[string]int64
	frames []livetext.Frame
	times  []time.Time
	fault  error
}

func NewScreen() *Screen {
	return &Screen{ended: map[string]livetext.Block{}, places: map[string]int64{}}
}

func (s *Screen) Show(frames ...livetext.Frame) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for _, frame := range frames {
		s.frames = append(s.frames, frame)
		s.times = append(s.times, time.Now())
		if err := s.show(frame); err != nil && s.fault == nil {
			s.fault = err
		}
	}
}

func (s *Screen) show(frame livetext.Frame) error {
	at := slices.IndexFunc(s.open, func(known livetext.Block) bool { return known.ID == frame.ID })
	switch {
	case frame.Type == livetext.Heartbeat:
	case frame.Type == livetext.Snapshot:
		s.open = slices.Clone(frame.Blocks)
		for _, ending := range frame.Ended {
			s.places[ending.ID] = ending.Sequence
		}
	case frame.Type == livetext.Open && at < 0:
		s.open = append(s.open, livetext.Block{ID: frame.ID, Kind: frame.Kind, Tool: frame.Tool, At: frame.At, Text: frame.Text})
	case frame.Type == livetext.Text && at >= 0:
		known := &s.open[at]
		if end := known.At + int64(len(known.Text)); end != frame.At {
			return fmt.Errorf("the text of %s goes on at %d, want %d", frame.ID, frame.At, end)
		}
		known.Text += frame.Text
	case frame.Type == livetext.Done && at >= 0:
		s.places[frame.ID] = frame.Sequence
		s.ended[frame.ID] = s.open[at]
		s.open = slices.Delete(s.open, at, at+1)
	default:
		return fmt.Errorf("the frame %s of %q does not fit", frame.Type, frame.ID)
	}
	return nil
}

func (s *Screen) Fault() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.fault
}

func (s *Screen) Open() []livetext.Block {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return slices.Clone(s.open)
}

func (s *Screen) Text(kind string) string {
	for _, block := range s.Open() {
		if block.Kind == kind {
			return block.Text
		}
	}
	return ""
}

func (s *Screen) Ended(kind string) (blocks []livetext.Block, places []int64) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for id, block := range s.ended {
		if block.Kind == kind {
			blocks = append(blocks, block)
			places = append(places, s.places[id])
		}
	}
	return blocks, places
}

func (s *Screen) Place(id string) (sequence int64, isOver bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	sequence, isOver = s.places[id]
	return sequence, isOver
}

func (s *Screen) Frames() ([]livetext.Frame, []time.Time) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return slices.Clone(s.frames), slices.Clone(s.times)
}
