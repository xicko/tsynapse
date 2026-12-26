package push

import (
	"sync"
	"time"
)

type target struct {
	provider string
	deviceID string
}

func phone(deviceID string) target {
	return target{provider: providerFCM, deviceID: deviceID}
}

type lane struct {
	line
	alarm chan struct{}
}

type lanes struct {
	mutex sync.Mutex
	group sync.WaitGroup
	open  map[target]*lane
	serve func(key target, alarm <-chan struct{})
}

func newLanes(serve func(key target, alarm <-chan struct{})) *lanes {
	return &lanes{open: map[target]*lane{}, serve: serve}
}

func (l *lanes) add(key target, added message) (pushedOut, replaced []message, accepted bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	waiting, running := l.open[key]
	if !running {
		waiting = &lane{alarm: make(chan struct{}, 1)}
		l.open[key] = waiting
	}
	replaced = waiting.with(added.Key)
	pushedOut, accepted = waiting.add(added)
	if !added.GivesWay {
		signal(waiting.alarm)
	}
	if !running {
		l.group.Go(func() { l.serve(key, waiting.alarm) })
	}
	return pushedOut, replaced, accepted
}

func (l *lanes) next(key target, now time.Time) (next message, expired []message, found bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	waiting := l.open[key]
	select {
	case <-waiting.alarm:
	default:
	}
	next, expired, found = waiting.take(now)
	if !found {
		delete(l.open, key)
	}
	return next, expired, found
}

func (l *lanes) putBack(key target, tried message, behind bool) (isNewest bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.open[key].putBack(tried, behind)
}

func (l *lanes) wait() {
	l.group.Wait()
}

func signal(waiting chan<- struct{}) {
	select {
	case waiting <- struct{}{}:
	default:
	}
}
