package nodelink

import (
	"context"
	"io"
	"time"
)

const (
	methodTest   = "link.test"
	testInterval = 20 * time.Second
	testTimeout  = 10 * time.Second
)

type listener struct {
	source io.Reader
	peer   *Peer
}

func (l listener) Read(buffer []byte) (int, error) {
	count, err := l.source.Read(buffer)
	if count > 0 {
		l.peer.hear()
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

func (p *Peer) hear() {
	p.lastHeard.Store(int64(time.Since(p.created)))
	p.heard.Store(true)
}

func (p *Peer) heardWithin(limit time.Duration) bool {
	return time.Since(p.created)-time.Duration(p.lastHeard.Load()) <= limit
}

func (p *Peer) keepAlive(ctx context.Context, stop context.CancelFunc) {
	ticker := time.NewTicker(testInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !p.heard.Swap(false) && !p.test(ctx) {
				stop()
				return
			}
		}
	}
}

func (p *Peer) test(ctx context.Context) bool {
	question, err := p.Open(ctx, methodTest, struct{}{})
	if err != nil {
		return false
	}
	defer question.Close()
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	_ = question.Result(ctx, nil)
	return p.heard.Swap(false)
}
