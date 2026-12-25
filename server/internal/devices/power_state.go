package devices

import (
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	powerPatience = time.Minute
	powerTail     = 10 * time.Minute
	powerShown    = 15 * time.Minute
	surelyGone    = 2
	restartLimit  = 10 * time.Minute
)

type powerState string

const (
	powerLeaving powerState = "leaving"
	powerGone    powerState = "gone"
	powerStayed  powerState = "stayed"
	powerFailed  powerState = "failed"
)

type powerChange struct {
	request     nodelink.PowerChange
	startedAt   time.Time
	leftAt      time.Time
	state       powerState
	reason      string
	blocked     bool
	unlinked    int
	wentOffline bool
	hasStayed   bool
}

type powerChanges struct {
	mutex    sync.Mutex
	byDevice map[string]*powerChange
	offers   map[string]nodelink.PowerOffer
}

func (p *powerChanges) begin(deviceID string, request nodelink.PowerChange, now time.Time) (undo func(), repeated bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	previous := p.byDevice[deviceID]
	if previous != nil && previous.request == request && (previous.state == powerLeaving || previous.state == powerGone) {
		return nil, true
	}
	if p.byDevice == nil {
		p.byDevice = map[string]*powerChange{}
	}
	started := &powerChange{request: request, startedAt: now, state: powerLeaving}
	p.byDevice[deviceID] = started
	return func() {
		p.mutex.Lock()
		defer p.mutex.Unlock()
		started.state = powerFailed
		switch {
		case p.byDevice[deviceID] != started:
		case previous == nil:
			delete(p.byDevice, deviceID)
		default:
			p.byDevice[deviceID] = previous
		}
	}, false
}

func (p *powerChanges) of(deviceID string) *powerChange {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	found := p.byDevice[deviceID]
	if found == nil {
		return nil
	}
	return new(*found)
}

func (p *powerChanges) isGone(deviceID string) bool {
	found := p.of(deviceID)
	return found != nil && found.state == powerGone
}

func (p *powerChanges) isLeaving(deviceID string) bool {
	found := p.of(deviceID)
	return found != nil && (found.state == powerLeaving || found.state == powerGone)
}

func (p *powerChanges) isOpen() bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	for _, change := range p.byDevice {
		if !change.wentOffline || change.isRestart() {
			return true
		}
	}
	return false
}

func (p *powerChanges) fail(deviceID string, failed nodelink.PowerFailed) bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	change := p.byDevice[deviceID]
	if change == nil || change.request.Action != failed.Action || change.state == powerGone {
		return false
	}
	change.state, change.reason, change.blocked = powerFailed, failed.Reason, failed.Blocked
	return true
}

func (p *powerChanges) forget(deviceID string) bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	_, known := p.byDevice[deviceID]
	delete(p.byDevice, deviceID)
	return known
}

func (p *powerChanges) sees(deviceID string, online bool) (isBack bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	change := p.byDevice[deviceID]
	if change == nil || change.state != powerGone {
		return false
	}
	if online && change.wentOffline {
		delete(p.byDevice, deviceID)
		return true
	}
	change.wentOffline = !online
	return false
}

func (p *powerChanges) advance(now time.Time, isLinked func(deviceID string) bool) (changed []string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	for deviceID, change := range p.byDevice {
		before := change.state
		if change.advance(now, isLinked(deviceID)) {
			delete(p.byDevice, deviceID)
			changed = append(changed, deviceID)
			continue
		}
		if change.state != before {
			changed = append(changed, deviceID)
		}
	}
	return changed
}

func (c *powerChange) advance(now time.Time, linked bool) (isOver bool) {
	c.unlinked++
	if linked {
		c.unlinked = 0
	}
	age := now.Sub(c.startedAt)
	switch c.state {
	case powerLeaving, powerStayed:
		switch {
		case c.leftAt.IsZero() && c.unlinked >= surelyGone:
			c.state, c.leftAt = powerGone, now
		case c.state == powerLeaving && age >= powerPatience:
			c.state, c.hasStayed = powerStayed, true
		case age < 0 || age >= powerShown:
			return true
		}
	case powerGone:
		switch {
		case now.Sub(c.leftAt) < powerTail:
			return false
		case c.isRestart():
			return true
		case c.wentOffline:
			return false
		}
		c.state, c.hasStayed = powerStayed, true
	case powerFailed:
		return age < 0 || age >= powerShown
	}
	return false
}

func (p *powerChanges) latest(deviceID string) *powerChange {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.byDevice[deviceID]
}

func (p *powerChanges) excuses(change *powerChange, now time.Time) bool {
	if change == nil {
		return false
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if change.hasStayed || change.state != powerLeaving && change.state != powerGone {
		return false
	}
	return !change.isRestart() || now.Sub(change.startedAt) < restartLimit
}

func (c *powerChange) isRestart() bool {
	return c != nil && c.request.Action == nodelink.PowerRestart
}

func (p *powerChanges) setOffer(nodeID string, offer nodelink.PowerOffer) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.offers == nil {
		p.offers = map[string]nodelink.PowerOffer{}
	}
	p.offers[nodeID] = offer
}

func (p *powerChanges) forgetOffer(nodeID string) bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	_, known := p.offers[nodeID]
	delete(p.offers, nodeID)
	return known
}

func (p *powerChanges) offerOf(nodeID string) (nodelink.PowerOffer, bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	offer, known := p.offers[nodeID]
	return offer, known
}
