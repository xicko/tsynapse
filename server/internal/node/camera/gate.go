package camera

import (
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	windowTime  = 600 * time.Millisecond
	leastWindow = 48 << 10
	mostWindow  = 1536 << 10
	headLength  = 8
	earliness   = 5
)

type gate struct {
	quality   nodelink.CameraQuality
	underway  int
	last      int
	next      time.Time
	isShut    bool
	isWorking bool
}

func (g *gate) window() int {
	return min(max(int(int64(g.quality.BytesPerSecond)*int64(windowTime)/int64(time.Second)), leastWindow), mostWindow)
}

func (g *gate) mostBytes() int {
	return min(g.quality.BytesPerSecond/g.quality.FramesPerSecond, nodelink.CameraPictureLimit)
}

func (g *gate) admits(now time.Time) (isWanted, isSkipped bool) {
	pace := time.Second / time.Duration(g.quality.FramesPerSecond)
	if g.isWorking || now.Before(g.next.Add(-pace/earliness)) {
		return false, false
	}
	if g.underway > 0 && g.underway+g.last > g.window() {
		isSkipped = !g.isShut
		g.isShut = true
		return false, isSkipped
	}
	g.next = g.next.Add(pace)
	if g.next.Before(now) {
		g.next = now.Add(pace)
	}
	g.isShut, g.isWorking = false, true
	return true, false
}

func (g *gate) sends(length int) {
	g.last = length + headLength
	g.underway += g.last
}

func (g *gate) release(count int) {
	g.underway = max(g.underway-max(count, 0), 0)
}
