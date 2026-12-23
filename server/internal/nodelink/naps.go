package nodelink

import "time"

const shortestNap = 10 * time.Second

type Naps struct {
	clock func() time.Time
	last  time.Time
}

func WatchNaps(clock func() time.Time) *Naps {
	naps := &Naps{clock: clock}
	naps.last = naps.now()
	return naps
}

func (n *Naps) now() time.Time {
	return n.clock().Round(0)
}

func (n *Naps) After(expected time.Duration) time.Duration {
	now := n.now()
	nap := now.Sub(n.last) - expected
	n.last = now
	if nap < shortestNap {
		return 0
	}
	return nap
}
