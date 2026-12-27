package livetext

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/poke"
)

type Reader struct {
	board *Board
	pace  time.Duration
	news  chan struct{}
	due   time.Time

	greeted bool
	seen    int64
	sent    map[string]int64
}

func (b *Board) Read(pace time.Duration) *Reader {
	reader := &Reader{board: b, pace: pace, news: make(chan struct{}, 1), sent: map[string]int64{}}
	b.mutex.Lock()
	defer b.mutex.Unlock()
	reader.seen = b.version
	b.readers[reader] = struct{}{}
	reader.tell()
	return reader
}

func (r *Reader) Close() {
	r.board.mutex.Lock()
	defer r.board.mutex.Unlock()
	delete(r.board.readers, r)
	r.board.prune()
}

func (r *Reader) tell() {
	poke.Send(r.news)
}

func (r *Reader) News() <-chan struct{} {
	return r.news
}

func (r *Reader) Take(ctx context.Context) ([]Frame, error) {
	if wait := clock.AwakeUntil(r.due); wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	r.due = time.Now().Add(r.pace)
	r.board.mutex.Lock()
	defer r.board.mutex.Unlock()
	defer r.board.prune()
	r.seen = r.board.version
	if !r.greeted || r.isLost() {
		r.greeted = true
		return []Frame{r.snapshot()}, nil
	}
	return r.changes(), nil
}

func (r *Reader) isLost() bool {
	for id, end := range r.sent {
		known := r.board.find(id)
		if known == nil || end < known.at || end > known.end() {
			return true
		}
	}
	return false
}

func (r *Reader) snapshot() Frame {
	clear(r.sent)
	frame := Frame{Type: Snapshot, Ended: append([]Ending(nil), r.board.ended...)}
	for _, known := range r.board.blocks {
		if known.isOpen() {
			frame.Blocks = append(frame.Blocks, known.shown())
			r.sent[known.id] = known.end()
		}
	}
	return frame
}

func (r *Reader) changes() []Frame {
	var frames []Frame
	for _, known := range r.board.blocks {
		end, isKnown := r.sent[known.id]
		if !isKnown && known.isOpen() {
			frames = append(frames, known.shown().opening())
			r.sent[known.id] = known.end()
			continue
		}
		if !isKnown {
			continue
		}
		if end < known.end() {
			frames = append(frames, Frame{Type: Text, ID: known.id, At: end, Text: string(known.text[end-known.at:])})
			r.sent[known.id] = known.end()
		}
		if !known.isOpen() {
			frames = append(frames, Frame{Type: Done, ID: known.id, Sequence: known.sequence})
			delete(r.sent, known.id)
		}
	}
	return frames
}
