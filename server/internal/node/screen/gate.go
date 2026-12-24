package screen

const (
	windowMilliseconds = 600
	leastWindow        = 48 << 10
	mostWindow         = 1536 << 10
	freshFraction      = 4
)

type gate struct {
	window    int
	underway  int
	isClosed  bool
	isAwaited bool
}

func windowFor(bitRate int) int {
	return min(max(bitRate/8*windowMilliseconds/1000, leastWindow), mostWindow)
}

func (g *gate) admits(offered packet) bool {
	fits := g.hasRoom() || g.underway+len(offered.data) <= g.window
	switch offered.kind {
	case sessionPacket, configPacket:
	case keyPacket:
		if !fits {
			g.shut()
			return false
		}
		g.isClosed, g.isAwaited = false, false
	case deltaPacket:
		if !fits {
			g.shut()
		}
		if g.isClosed {
			return false
		}
	}
	g.underway += len(offered.data)
	return true
}

func (g *gate) release(count int) {
	g.underway = max(g.underway-max(count, 0), 0)
}

func (g *gate) shut() {
	g.isClosed, g.isAwaited = true, false
}

func (g *gate) hasRoom() bool {
	return g.underway <= g.window/freshFraction
}

func (g *gate) asksForFresh() bool {
	if !g.isClosed || g.isAwaited || !g.hasRoom() {
		return false
	}
	g.isAwaited = true
	return true
}
