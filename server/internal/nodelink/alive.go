package nodelink

import (
	"context"
	"io"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	methodTest    = "link.test"
	lookInterval  = 5 * time.Second
	testInterval  = 20 * time.Second
	testTimeout   = 10 * time.Second
	wokenTimeout  = 5 * time.Second
	otherSideEnds = testInterval + lookInterval + testTimeout
)

type listener struct {
	source io.Reader
	peer   *Peer
}

func (l listener) Read(buffer []byte) (int, error) {
	count, err := l.source.Read(buffer)
	if count > 0 {
		l.peer.lastHeard.Store(int64(l.peer.age()))
	}
	return count, err
}

func (p *Peer) listen(ctx context.Context) ([]byte, error) {
	_, message, err := p.connection.Reader(ctx)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(listener{source: message, peer: p})
}

func (p *Peer) age() time.Duration {
	return clock.AwakeSince(p.created)
}

func (p *Peer) heardWithin(limit time.Duration) bool {
	return p.age()-time.Duration(p.lastHeard.Load()) <= limit
}

func (p *Peer) keepAlive(ctx context.Context, stop context.CancelFunc) {
	ticker := time.NewTicker(lookInterval)
	defer ticker.Stop()
	naps := WatchNaps(p.clock)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			nap := naps.After(lookInterval)
			if nap == 0 && p.heardWithin(testInterval) {
				continue
			}
			patience := testTimeout
			if nap > otherSideEnds {
				patience = wokenTimeout
			}
			if !p.test(ctx, patience) {
				stop()
				return
			}
			naps.After(0)
		}
	}
}

func (p *Peer) test(ctx context.Context, patience time.Duration) bool {
	asked := p.age()
	question, err := p.Open(ctx, methodTest, struct{}{})
	if err != nil {
		return false
	}
	defer question.Close()
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	_ = question.Result(ctx, nil)
	return time.Duration(p.lastHeard.Load()) >= asked
}
