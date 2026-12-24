package screen

import (
	"sync"
	"time"
)

const (
	clipboardPatience = time.Second
	pasteTime         = 1500 * time.Millisecond
)

var emptyClipboard = make([]byte, lengthBytes)

type clipboard struct {
	mutex sync.Mutex
	kept  []byte
	timer *time.Timer
}

func (c *clipboard) paste(shown *run, message []byte, giveBack func()) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.timer != nil {
		c.timer.Stop()
	}
	if c.kept == nil {
		c.kept = shown.askClipboard()
	}
	_ = shown.tell(withoutAnswer(message))
	c.timer = time.AfterFunc(pasteTime, giveBack)
}

func (c *clipboard) forget() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.kept = nil
}

func (c *clipboard) giveBack(shown *run) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.kept == nil {
		return
	}
	c.timer.Stop()
	shown.setClipboard(c.kept)
	c.kept = nil
}

func (r *run) askClipboard() []byte {
	drain(r.clipboards)
	if r.tell(askForClipboard()) != nil {
		return emptyClipboard
	}
	select {
	case content := <-r.clipboards:
		return content
	case <-r.ended:
	case <-time.After(clipboardPatience):
	}
	return emptyClipboard
}

func (r *run) setClipboard(content []byte) {
	drain(r.answers)
	if r.tell(putBack(content)) != nil {
		return
	}
	select {
	case <-r.answers:
	case <-r.ended:
	case <-time.After(clipboardPatience):
	}
}

func drain[T any](channel chan T) {
	select {
	case <-channel:
	default:
	}
}
