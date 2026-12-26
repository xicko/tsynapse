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
)

const (
	diskKind = "computer-disk"

	mostDisks         = 8
	longestRole       = 32
	currentDisksFor   = 3 * time.Hour
	remembersDisksFor = 3 * 24 * time.Hour

	stopsThere = "When nothing is left, agents, downloads and updates stop there."
	stopsLinux = "This drive of Windows holds the disk file of Linux. When it is full, every program in Linux stops, although Linux itself still shows room."
)

var driveName = regexp.MustCompile(`^([A-Z]:)?$`)

func (s *session) disks(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var report nodelink.Disks
	if len(body) > helloLimit || json.Unmarshal(body, &report) != nil || !areDisks(report.Disks) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the room on the disks is not valid")
	}
	if link := s.link.Load(); link == nil || !s.service.registry.Holds(link) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the room on the disks needs a hello before it")
	}
	useful := slices.DeleteFunc(slices.Clone(report.Disks), func(disk nodelink.Disk) bool {
		return s.onHub && disk.Role != nodelink.DiskHost
	})
	content, err := json.Marshal(useful)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	if err := s.service.queries.StoreDisks(ctx, store.StoreDisksParams{ID: s.caller.DeviceID, Disks: content, DisksAt: s.service.dependencies.Now()}); err != nil {
		return nil, fmt.Errorf("store how much room a computer has: %w", err)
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
		var disks []nodelink.Disk
		if err := json.Unmarshal(one.Disks, &disks); err != nil {
			return nil, fmt.Errorf("read how much room a computer has: %w", err)
		}
		age := now.Sub(*one.DisksAt)
		for _, disk := range disks {
			finding := core.Finding{Subject: one.ID + disk.Name, DeviceID: one.ID}
			switch {
			case one.isLinked && age < currentDisksFor:
				findings = append(findings, aboutDisk(finding, one.name, disk))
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
	free, place, drive := diskspace.InGigabytes(outlook.Free), computer, "The disk of "+computer
	if disk.Name != "" {
		place = disk.Name + " of " + computer
		drive = place
	}
	finding.Level, finding.Keeps = outlook.Levels()
	finding.Title = fmt.Sprintf("Only %s free on %s", free, place)
	finding.Detail = fmt.Sprintf("The disk has %s.", diskspace.InGigabytes(outlook.Total))
	finding.Action = "Empty the bin there, and delete what you do not need any more."
	finding.Over = fmt.Sprintf("%s has room again, %s are free.", place, free)
	if outlook.FillsUp() {
		finding.Title = fmt.Sprintf("%s will be full %s", drive, outlook.Soon())
		finding.Detail = outlook.Pace()
		finding.Action = "Look there for what grows, such as the cache of builds or a log."
		finding.Over = fmt.Sprintf("%s no longer fills up, %s are free.", drive, free)
	}
	if disk.Role == nodelink.DiskHost {
		finding.Detail += " " + stopsLinux
		finding.Action += " What is deleted in Linux makes room in Windows only after the disk file was made smaller."
	} else {
		finding.Detail += " " + stopsThere
	}
	return finding
}
