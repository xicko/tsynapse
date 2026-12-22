package push

import "sync"

type target struct {
	provider string
	deviceID string
}

type lanes struct {
	mutex   sync.Mutex
	group   sync.WaitGroup
	size    int
	waiting map[target][]func()
}

func newLanes(size int) *lanes {
	return &lanes{size: size, waiting: map[target][]func(){}}
}

func (l *lanes) add(key target, work func()) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	queued, running := l.waiting[key]
	if len(queued) >= l.size {
		return false
	}
	l.waiting[key] = append(queued, work)
	if !running {
		l.group.Go(func() { l.run(key) })
	}
	return true
}

func (l *lanes) run(key target) {
	for work := l.next(key); work != nil; work = l.next(key) {
		work()
	}
}

func (l *lanes) next(key target) func() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	queued := l.waiting[key]
	if len(queued) == 0 {
		delete(l.waiting, key)
		return nil
	}
	l.waiting[key] = queued[1:]
	return queued[0]
}

func (l *lanes) wait() {
	l.group.Wait()
}
