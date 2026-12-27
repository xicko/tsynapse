package news

import (
	"context"
	"sync"

	"github.com/xicko/tsynapse/server/internal/events"
)

type deviceNames struct {
	hub     hub
	mutex   sync.Mutex
	known   map[string]string
	changes int
}

func (d *deviceNames) receive(event events.Type) {
	switch event {
	case events.Ready, events.DeviceUpdated, events.DevicesSynced:
		d.mutex.Lock()
		defer d.mutex.Unlock()
		d.known = nil
		d.changes++
	}
}

func (d *deviceNames) read(ctx context.Context) (map[string]string, error) {
	d.mutex.Lock()
	known, changes := d.known, d.changes
	d.mutex.Unlock()
	if known != nil {
		return known, nil
	}
	listed, err := list[device](d.hub, "/devices", nil)(ctx)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, one := range listed.Items {
		names[one.ID] = one.DisplayName
	}
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.changes == changes {
		d.known = names
	}
	return names, nil
}
