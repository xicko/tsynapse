package files

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/gathering"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	pushCategory  = "files"
	namedInPush   = 3
	mostItems     = 500
	settleFiles   = 5 * time.Second
	missingAfter  = 10 * time.Minute
	tellTimeout   = 10 * time.Second
	fileKeyPrefix = "files:"
)

func fileItem(id uuid.UUID) string { return "file:" + id.String() }

func groupItem(id uuid.UUID) string { return "group:" + id.String() }

var filesPace = gathering.Pace{Longest: time.Minute, Keep: 10 * time.Minute}

type arrivedFiles struct {
	sender  string
	files   int64
	entries int
	names   []string
	items   []string
	groups  map[uuid.UUID]int64
	only    arrivedEntry
}

type arrivedEntry struct {
	name     string
	item     string
	files    int64
	expected int64
	data     map[string]string
}

func (s *Service) tellAbout(ctx context.Context, sender identity.Caller, file store.File) {
	name := core.CallerName(ctx, s.dependencies.Devices, sender)
	s.arrived.Add(file.DeviceID, func(tally *arrivedFiles) time.Duration {
		tally.sender = name
		tally.add(arrivedEntry{name: file.Name, item: fileItem(file.ID), files: 1, data: map[string]string{"fileId": file.ID.String()}})
		return tally.pause()
	})
}

func (s *Service) tellIfComplete(ctx context.Context, groupID uuid.UUID) {
	complete, err := s.queries.TellCompleteGroup(ctx, groupID)
	if err != nil {
		s.dependencies.Logger.Error("find out whether a group of files is complete", "group", groupID, "error", err)
		return
	}
	s.tellAboutGroups(ctx, complete)
}

func (s *Service) tellSettled(ctx context.Context, now time.Time) error {
	settled, err := s.queries.TellSettledGroups(ctx, now.Add(-missingAfter))
	if err != nil {
		return fmt.Errorf("find groups that miss files: %w", err)
	}
	for _, group := range settled {
		s.dependencies.Events.Publish(events.FileGroupUpdated, events.FileGroupData{GroupID: group.ID.String()})
	}
	s.tellAboutGroups(ctx, settled)
	return nil
}

func (s *Service) tellAboutGroups(ctx context.Context, groups []store.FileGroup) {
	for _, group := range groups {
		sender := s.nameOf(ctx, group.DeviceID)
		s.arrived.Add(group.DeviceID, func(tally *arrivedFiles) time.Duration {
			tally.sender = sender
			tally.addGroup(group)
			return tally.pause()
		})
	}
}

func (a *arrivedFiles) add(entry arrivedEntry) {
	a.entries++
	a.files += entry.files
	if len(a.names) < namedInPush {
		a.names = append(a.names, entry.name)
	}
	if len(a.items) <= mostItems {
		a.items = append(a.items, entry.item)
	}
	if a.entries == 1 {
		a.only = entry
	}
}

func (a *arrivedFiles) addGroup(group store.FileGroup) {
	entry := arrivedEntry{
		name:     group.Name,
		item:     groupItem(group.ID),
		files:    int64(group.ArrivedCount),
		expected: int64(group.ExpectedCount),
		data:     map[string]string{"groupId": group.ID.String()},
	}
	told, isTold := a.groups[group.ID]
	if a.groups == nil {
		a.groups = map[uuid.UUID]int64{}
	}
	a.groups[group.ID] = entry.files
	if !isTold {
		a.add(entry)
		return
	}
	a.files += entry.files - told
	if a.entries == 1 {
		a.only = entry
	}
}

func (a *arrivedFiles) pause() time.Duration {
	if a.entries == 1 {
		return 0
	}
	return settleFiles
}

func (s *Service) sendArrived(deviceID string, tally *arrivedFiles) {
	ctx, cancel := context.WithTimeout(context.Background(), tellTimeout)
	defer cancel()
	message := tally.message()
	message.Key = fileKeyPrefix + deviceID
	message.ExcludeDeviceID = deviceID
	message.OnComputers = true
	if len(tally.items) <= mostItems {
		message.Shows = slices.Clone(tally.items)
	}
	if err := s.dependencies.Push.Send(ctx, message); err != nil {
		s.dependencies.Logger.Error("announce files", "device", deviceID, "files", tally.files, "error", err)
	}
}

func (a *arrivedFiles) message() core.Message {
	if a.entries == 1 {
		return core.Message{
			Title:    a.only.title(a.sender),
			Body:     wording.AsIs(a.only.name),
			Category: pushCategory,
			Data:     a.only.data,
		}
	}
	return core.Message{
		Title:    wording.Say("%d new files from %s", a.files, a.sender),
		Body:     listed(a.names, a.entries),
		Category: pushCategory,
		Quiet:    true,
	}
}

func (e arrivedEntry) title(sender string) wording.Text {
	switch {
	case e.files < e.expected:
		return wording.Say("%d of %d files from %s", e.files, e.expected, sender)
	case e.files == 1:
		return wording.Say("New file from %s", sender)
	default:
		return wording.Say("%d new files from %s", e.files, sender)
	}
}

func listed(names []string, count int) wording.Text {
	named := strings.Join(names, ", ")
	if more := count - len(names); more > 0 {
		return wording.Say("%s and %d more", named, more)
	}
	return wording.AsIs(named)
}
