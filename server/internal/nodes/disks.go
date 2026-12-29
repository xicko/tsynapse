package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	diskKind = "computer-disk"

	mostDisks         = 8
	longestRole       = 32
	currentDisksFor   = 3 * time.Hour
	remembersDisksFor = 3 * 24 * time.Hour
)

var (
	stopsThere  = wording.Say("When nothing is left, agents, downloads and updates stop there.")
	stopsLinux  = wording.Say("It holds the disk file of Linux. When it is full, every program in Linux stops, although Linux itself still shows free space.")
	roomInLinux = wording.Say("Deleting files in Linux frees no space until its disk file is made smaller.")
)

var driveName = regexp.MustCompile(`^([A-Z]:)?$`)

type keptDisk struct {
	nodelink.Disk

	OfHub bool `json:"ofHub,omitempty"`
}

func keptDisks(row store.Node) ([]keptDisk, error) {
	var disks []keptDisk
	if err := json.Unmarshal(row.Disks, &disks); err != nil {
		return nil, fmt.Errorf("read how much room a computer has: %w", err)
	}
	return disks, nil
}

func disksOf(row store.Node) ([]NodeDisk, error) {
	kept, err := keptDisks(row)
	if err != nil {
		return nil, err
	}
	var disks []NodeDisk
	for _, disk := range kept {
		disks = append(disks, NodeDisk{
			Name: disk.Name, HoldsLinux: disk.Role == nodelink.DiskHost,
			FreeBytes: disk.FreeBytes, TotalBytes: disk.TotalBytes, FullInSeconds: disk.FullInSeconds, HasGrown: disk.HasGrown,
		})
	}
	return disks, nil
}

func (s *session) disks(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var report nodelink.Disks
	if len(body) > helloLimit || json.Unmarshal(body, &report) != nil || !areDisks(report.Disks) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the disk space is not valid")
	}
	if link := s.link.Load(); link == nil || !s.service.registry.Holds(link) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the disk space needs a hello before it")
	}
	kept := make([]keptDisk, 0, len(report.Disks))
	for _, disk := range report.Disks {
		kept = append(kept, keptDisk{Disk: disk, OfHub: s.onHub && disk.Role != nodelink.DiskHost})
	}
	content, err := json.Marshal(kept)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	now := s.service.dependencies.Now()
	if err := s.service.queries.StoreDisks(ctx, store.StoreDisksParams{ID: s.caller.DeviceID, Disks: content, DisksAt: now}); err != nil {
		return nil, fmt.Errorf("store how much room a computer has: %w", err)
	}
	if err := s.service.keepRoom(ctx, s.caller.DeviceID, report.Disks, now); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}

func areDisks(disks []nodelink.Disk) bool {
	var names []string
	for _, disk := range disks {
		isValid := driveName.MatchString(disk.Name) && len(disk.Role) <= longestRole &&
			disk.TotalBytes > 0 && disk.FreeBytes >= 0 && disk.FreeBytes <= disk.TotalBytes &&
			disk.FullInSeconds >= 0 && disk.FullInSeconds <= int64(remembersDisksFor/time.Second)
		if !isValid || slices.Contains(names, disk.Name) {
			return false
		}
		names = append(names, disk.Name)
	}
	return len(disks) <= mostDisks
}

func (s *Service) lookAtDisks(ctx context.Context) ([]core.Finding, error) {
	computers, err := s.computers(ctx)
	if err != nil {
		return nil, err
	}
	now := s.dependencies.Now()
	var findings []core.Finding
	for _, one := range computers {
		if one.DisksAt == nil {
			continue
		}
		disks, err := keptDisks(one.Node)
		if err != nil {
			return nil, err
		}
		age := now.Sub(*one.DisksAt)
		for _, disk := range disks {
			finding := core.Finding{Subject: one.ID + disk.Name, DeviceID: one.ID}
			switch {
			case disk.OfHub:
			case one.isLinked && age < currentDisksFor:
				findings = append(findings, aboutDisk(finding, one.name, disk.Disk))
			case !one.isLinked && age < remembersDisksFor:
				finding.Keeps = diskspace.AlmostOut
				findings = append(findings, finding)
			}
		}
	}
	return findings, nil
}

func aboutDisk(finding core.Finding, computer string, disk nodelink.Disk) core.Finding {
	outlook := diskspace.Outlook{
		Space:  diskspace.Space{Free: disk.FreeBytes, Total: disk.TotalBytes},
		FullIn: time.Duration(disk.FullInSeconds) * time.Second,
	}
	free, place, drive := diskspace.InGigabytes(outlook.Free), wording.AsIs(computer), wording.Say("The disk of %s", computer)
	if disk.Name != "" {
		place = wording.Say("%s of %s", disk.Name, computer)
		drive = place
	}
	finding.Level, finding.Keeps = outlook.Levels()
	finding.Title = wording.Say("Only %s free on %s", free, place)
	finding.Detail = wording.Say("The disk has %s.", diskspace.InGigabytes(outlook.Total))
	finding.Action = wording.Say("Empty the bin there, and delete what you do not need any more.")
	finding.Over = wording.Say("%s has space again, %s are free.", place, free)
	if outlook.FillsUp() {
		finding.Title = wording.Say("%s fills up %s", drive, outlook.Soon())
		finding.Detail = outlook.Pace()
		finding.Action = wording.Say("Check what grows, such as a log or the cache of builds.")
		finding.Over = wording.Say("%s no longer fills up, %s are free.", drive, free)
	}
	if disk.HasGrown {
		finding.Action = wording.Say("Open its page to see which folder grew.")
	}
	if disk.Role == nodelink.DiskHost {
		finding.Detail = sentences(finding.Detail, stopsLinux)
		finding.Action = sentences(finding.Action, roomInLinux)
	} else {
		finding.Detail = sentences(finding.Detail, stopsThere)
	}
	return finding
}

func sentences(texts ...wording.Text) wording.Text {
	return wording.Join(texts, " ")
}
