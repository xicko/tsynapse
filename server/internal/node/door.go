package node

import (
	"context"
	"sync"
)

type door struct {
	mutex  sync.Mutex
	inside int
	closed bool
}

type visit struct {
	door *door
	once sync.Once
}

type visitKey struct{}

func (d *door) enter() (*visit, bool) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.closed {
		return nil, false
	}
	d.inside++
	return &visit{door: d}, true
}

func (d *door) shut(holds func() string) (obstacle string, isNew bool) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if obstacle = d.obstacle(holds); obstacle != "" {
		return obstacle, false
	}
	isNew = !d.closed
	d.closed = true
	return "", isNew
}

func (d *door) couldShut(holds func() string) (obstacle string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return d.obstacle(holds)
}

func (d *door) obstacle(holds func() string) string {
	if reason := holds(); reason != "" {
		return reason
	}
	if d.inside > 0 {
		return "the hub uses this computer"
	}
	return ""
}

func (d *door) open() {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.closed = false
}

func (v *visit) leave() {
	v.once.Do(func() {
		v.door.mutex.Lock()
		defer v.door.mutex.Unlock()
		v.door.inside--
	})
}

func (v *visit) within(ctx context.Context) context.Context {
	return context.WithValue(ctx, visitKey{}, v)
}

func LetRest(ctx context.Context) {
	if visiting, isVisit := ctx.Value(visitKey{}).(*visit); isVisit {
		visiting.leave()
	}
}
