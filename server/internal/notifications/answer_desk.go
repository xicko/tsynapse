package notifications

import (
	"crypto/sha256"
	"errors"
	"sync"
	"time"
)

const (
	outcomeDone        = "done"
	outcomeGone        = "gone"
	outcomeUnreachable = "unreachable"
	outcomeUnknown     = "unknown"

	mostWaitingAnswers  = 20
	rememberOutcomesFor = 24 * time.Hour
)

var (
	errDeskFull     = errors.New("too many answers wait for this device")
	errOtherAnswer  = errors.New("the key belongs to another answer")
	errNoSuchAnswer = errors.New("nobody waits for this answer")
)

type heldAnswer struct {
	deviceID       string
	notificationID string
	content        WaitingAnswer
	mark           [sha256.Size]byte
	isTaken        bool
	outcome        string
	settledAt      time.Time
	taken          chan struct{}
	settled        chan struct{}
}

type takenAnswer struct {
	notificationID string
	content        WaitingAnswer
}

type answerDesk struct {
	mutex sync.Mutex
	held  map[string]*heldAnswer
	order []string
}

func newAnswerDesk() *answerDesk {
	return &answerDesk{held: map[string]*heldAnswer{}}
}

func (d *answerDesk) find(notificationID string, content WaitingAnswer, now time.Time) (*heldAnswer, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.forget(now)
	known := d.held[content.ID]
	if known != nil && (known.notificationID != notificationID || known.mark != content.mark()) {
		return nil, errOtherAnswer
	}
	return known, nil
}

func (d *answerDesk) put(deviceID, notificationID string, content WaitingAnswer, now time.Time) (*heldAnswer, bool, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.forget(now)
	if known := d.held[content.ID]; known != nil {
		if known.deviceID != deviceID || known.notificationID != notificationID || known.mark != content.mark() {
			return nil, false, errOtherAnswer
		}
		return known, false, nil
	}
	waiting := 0
	for _, one := range d.held {
		if one.deviceID == deviceID && one.outcome == "" {
			waiting++
		}
	}
	if waiting >= mostWaitingAnswers {
		return nil, false, errDeskFull
	}
	made := &heldAnswer{
		deviceID:       deviceID,
		notificationID: notificationID,
		content:        content,
		mark:           content.mark(),
		taken:          make(chan struct{}),
		settled:        make(chan struct{}),
	}
	d.held[content.ID] = made
	d.order = append(d.order, content.ID)
	return made, true, nil
}

func (d *answerDesk) take(deviceID string) []takenAnswer {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	var taken []takenAnswer
	for _, id := range d.order {
		one := d.held[id]
		if one.deviceID != deviceID || one.isTaken || one.outcome != "" {
			continue
		}
		taken = append(taken, takenAnswer{notificationID: one.notificationID, content: one.content})
		one.content = WaitingAnswer{}
		one.isTaken = true
		close(one.taken)
	}
	return taken
}

func (d *answerDesk) settle(deviceID, id, outcome string, now time.Time) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	one := d.held[id]
	if one == nil || one.deviceID != deviceID || !one.isTaken {
		return errNoSuchAnswer
	}
	switch one.outcome {
	case "":
		one.end(outcome, now)
	case outcomeUnknown:
		one.outcome = outcome
	}
	return nil
}

func (d *answerDesk) giveUp(one *heldAnswer, now time.Time) (outcome string, isTaken bool) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if one.outcome == "" && !one.isTaken {
		one.end(outcomeUnreachable, now)
	}
	return one.outcome, one.isTaken
}

func (d *answerDesk) stopWaiting(one *heldAnswer, now time.Time) string {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if one.outcome == "" {
		one.end(outcomeUnknown, now)
	}
	return one.outcome
}

func (d *answerDesk) endAll(now time.Time) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	for _, one := range d.held {
		switch {
		case one.outcome != "":
		case one.isTaken:
			one.end(outcomeUnknown, now)
		default:
			one.end(outcomeUnreachable, now)
		}
	}
}

func (d *answerDesk) forget(now time.Time) {
	kept := d.order[:0]
	for _, id := range d.order {
		if one := d.held[id]; one.outcome != "" && now.Sub(one.settledAt) > rememberOutcomesFor {
			delete(d.held, id)
			continue
		}
		kept = append(kept, id)
	}
	d.order = kept
}

func (a WaitingAnswer) mark() [sha256.Size]byte {
	return sha256.Sum256([]byte(a.Button + "\n" + a.Text))
}

func (a *heldAnswer) end(outcome string, now time.Time) {
	a.content = WaitingAnswer{}
	a.outcome = outcome
	a.settledAt = now
	close(a.settled)
}
