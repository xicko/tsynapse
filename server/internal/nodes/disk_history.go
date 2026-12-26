package nodes

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const (
	keepsRoomFor = 7 * 24 * time.Hour
	roomHoldsFor = 70 * time.Minute
)

type DiskHistory struct {
	From  time.Time      `json:"from"`
	Until time.Time      `json:"until"`
	Disks []DiskOverTime `json:"disks" nullable:"false" doc:"Empty when the computer said nothing in this time"`
}

type DiskOverTime struct {
	Name  string     `json:"name,omitempty" doc:"Of the drive, such as C:. Missing for the disk that holds the home folder"`
	Items []DiskRoom `json:"items" nullable:"false" doc:"The oldest first. A computer says it again after an hour at the latest, so a longer way between two items is a time when it was off or not connected"`
}

type DiskRoom struct {
	At        time.Time `json:"at"`
	FreeBytes int64     `json:"freeBytes"`
}

type diskHistoryInput struct {
	NodeID string `path:"nodeId" maxLength:"200"`
	core.LookbackInput
}

func (s *Service) keepRoom(ctx context.Context, nodeID string, disks []nodelink.Disk, now time.Time) error {
	if err := s.queries.ForgetOldDiskRooms(ctx, now.Add(-keepsRoomFor)); err != nil {
		return fmt.Errorf("forget how much room there was long ago: %w", err)
	}
	for _, disk := range disks {
		room := store.KeepDiskRoomParams{NodeID: nodeID, Name: disk.Name, Minute: now.Truncate(time.Minute), FreeBytes: disk.FreeBytes}
		if err := s.queries.KeepDiskRoom(ctx, room); err != nil {
			return fmt.Errorf("keep how much room a computer has: %w", err)
		}
	}
	return nil
}

func (s *Service) diskHistory(ctx context.Context, input *diskHistoryInput) (*core.Output[DiskHistory], error) {
	if err := s.dependencies.RequireOwner(ctx, input.NodeID, "only its owner can see how the disks of this computer filled"); err != nil {
		return nil, err
	}
	from, until := input.Until(s.dependencies.Now())
	rows, err := s.queries.ListDiskRooms(ctx, store.ListDiskRoomsParams{NodeID: input.NodeID, After: from.Add(-roomHoldsFor), Until: until})
	if err != nil {
		return nil, fmt.Errorf("list how much room a computer had: %w", err)
	}
	shown := span{from: from, until: until, step: input.StepLength()}
	history := DiskHistory{From: from, Until: until, Disks: []DiskOverTime{}}
	isLinked := slices.Contains(s.registry.NodeIDs(), input.NodeID)
	for len(rows) > 0 {
		name := rows[0].Name
		end := slices.IndexFunc(rows, func(row store.ListDiskRoomsRow) bool { return row.Name != name })
		if end < 0 {
			end = len(rows)
		}
		if items := shown.rooms(rows[:end], isLinked); len(items) > 0 {
			history.Disks = append(history.Disks, DiskOverTime{Name: name, Items: items})
		}
		rows = rows[end:]
	}
	return &core.Output[DiskHistory]{Body: history}, nil
}

type span struct {
	from, until time.Time
	step        time.Duration
}

func (s span) rooms(rows []store.ListDiskRoomsRow, isLinked bool) []DiskRoom {
	last := rows[len(rows)-1]
	if isLinked && s.until.Sub(last.Minute) <= roomHoldsFor {
		last.Minute = s.until
		rows = append(slices.Clip(rows), last)
	}
	items := []DiskRoom{}
	latest := time.Duration(-1)
	for index, row := range rows {
		at := row.Minute
		if at.Before(s.from) {
			if index+1 == len(rows) || rows[index+1].Minute.Before(s.from) || rows[index+1].Minute.Sub(at) > roomHoldsFor {
				continue
			}
			at = s.from
		}
		step := at.Sub(s.from) / s.step
		if step == latest {
			items = items[:len(items)-1]
		}
		items = append(items, DiskRoom{At: at.UTC(), FreeBytes: row.FreeBytes})
		latest = step
	}
	return items
}
