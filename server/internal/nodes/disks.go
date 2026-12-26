package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const diskKind = "computer-disk"

type disks struct {
	mutex sync.Mutex
	known map[string]diskspace.Space
}

func newDisks() *disks {
	return &disks{known: map[string]diskspace.Space{}}
}

func (d *disks) note(nodeID string, space diskspace.Space) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.known[nodeID] = space
}

func (d *disks) forget(nodeID string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	delete(d.known, nodeID)
}

func (d *disks) of(nodeID string) (diskspace.Space, bool) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	space, isKnown := d.known[nodeID]
	return space, isKnown
}

func (s *session) disk(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var disk nodelink.Disk
	if json.Unmarshal(body, &disk) != nil || disk.TotalBytes <= 0 || disk.FreeBytes < 0 || disk.FreeBytes > disk.TotalBytes {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the room on the disk is not valid")
	}
	if link := s.link.Load(); link == nil || !s.service.registry.Holds(link) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the room on the disk needs a hello before it")
	}
	if !s.onHub {
		s.service.disks.note(s.caller.DeviceID, diskspace.Space{Free: disk.FreeBytes, Total: disk.TotalBytes})
	}
	return struct{}{}, nil
}

func (s *Service) lookAtDisks(ctx context.Context) ([]core.Finding, error) {
	computers, err := s.computers(ctx)
	if err != nil {
		return nil, err
	}
	var findings []core.Finding
	for _, one := range computers {
		space, isKnown := s.disks.of(one.id)
		switch {
		case one.isLinked && isKnown:
			findings = append(findings, aboutDisk(one, space))
		case one.isOnline && !one.isLinked:
			findings = append(findings, core.Finding{DeviceID: one.id, Keeps: diskspace.AlmostOut})
		}
	}
	return findings, nil
}

func aboutDisk(one computer, space diskspace.Space) core.Finding {
	level, keeps := space.Levels()
	return core.Finding{
		DeviceID: one.id,
		Level:    level,
		Keeps:    keeps,
		Title:    fmt.Sprintf("Only %s free on %s", diskspace.InGigabytes(space.Free), one.name),
		Detail:   fmt.Sprintf("Its disk has %s. When nothing is left, agents, downloads and updates stop there.", diskspace.InGigabytes(space.Total)),
		Action:   "Empty the bin there, and delete what you do not need any more.",
		Over:     fmt.Sprintf("%s has room again, %s are free.", one.name, diskspace.InGigabytes(space.Free)),
	}
}
