package devices

import (
	"context"
	"sync"
)

type visit struct {
	end context.CancelFunc
}

type doors struct {
	changing sync.Mutex
	mutex    sync.Mutex
	closed   map[string]struct{}
	inside   map[string]map[*visit]struct{}
}

func newDoors() *doors {
	return &doors{closed: map[string]struct{}{}, inside: map[string]map[*visit]struct{}{}}
}

func (d *doors) enter(ctx context.Context, deviceID string) (visiting context.Context, leave func(), isOpen bool) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if _, isClosed := d.closed[deviceID]; isClosed {
		return ctx, func() {}, false
	}
	visiting, end := context.WithCancel(ctx)
	one := &visit{end: end}
	if d.inside[deviceID] == nil {
		d.inside[deviceID] = map[*visit]struct{}{}
	}
	d.inside[deviceID][one] = struct{}{}
	return visiting, func() { d.leave(deviceID, one) }, true
}

func (d *doors) leave(deviceID string, one *visit) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	one.end()
	delete(d.inside[deviceID], one)
	if len(d.inside[deviceID]) == 0 {
		delete(d.inside, deviceID)
	}
}

func (d *doors) close(deviceID string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.closed[deviceID] = struct{}{}
	for one := range d.inside[deviceID] {
		one.end()
	}
}

func (d *doors) open(deviceID string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	delete(d.closed, deviceID)
}

func (d *doors) isClosed(deviceID string) bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	_, isClosed := d.closed[deviceID]
	return isClosed
}
