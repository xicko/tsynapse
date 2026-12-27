package news

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const missingAfter = 10 * time.Minute

type fileGroup struct {
	sender
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	RecipientID string    `json:"recipientId"`
	Count       int       `json:"count"`
	Arrived     int       `json:"arrived"`
	ArrivedAt   time.Time `json:"arrivedAt"`
}

type fileEntry struct {
	File  *file      `json:"file"`
	Group *fileGroup `json:"group"`
}

type arrivedGroup struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Count   int    `json:"count"`
	Arrived int    `json:"arrived"`
}

func (g fileGroup) isSettled(now time.Time) bool {
	return g.Arrived >= g.Count || now.Sub(g.ArrivedAt) >= missingAfter
}

func (g fileGroup) asFile() file {
	told := file{sender: g.sender, ID: g.ID, Name: g.Name, RecipientID: g.RecipientID, count: g.Arrived, groupID: g.ID, title: amountOf(g.Arrived, g.Count)}
	if g.Arrived < g.Count {
		told.ID += " with " + told.title.String()
	}
	return told
}

func amountOf(arrived, count int) wording.Text {
	switch {
	case arrived < count:
		return wording.Say("%d of %d files", arrived, count)
	case arrived == 1:
		return wording.Say("New file")
	default:
		return wording.Say("%d new files", arrived)
	}
}

func fileList(hub hub, query url.Values) func(context.Context) (page[file], error) {
	entries, files := list[fileEntry](hub, "/file-entries", query), list[file](hub, "/files", query)
	return func(ctx context.Context) (page[file], error) {
		listed, err := entries(ctx)
		if errors.Is(err, node.ErrUnknownPath) {
			return files(ctx)
		}
		found := page[file]{NextCursor: listed.NextCursor}
		now := time.Now()
		for _, entry := range listed.Items {
			switch {
			case entry.File != nil:
				found.Items = append(found.Items, *entry.File)
			case entry.Group != nil && entry.Group.isSettled(now):
				found.Items = append(found.Items, entry.Group.asFile())
			}
		}
		return found, err
	}
}

func onceForEachGroup(items []arrival) []arrival {
	told := map[string]bool{}
	var kept []arrival
	for _, item := range items {
		if group := item.Group; group != nil {
			key := item.SenderID + "/" + group.Key
			if group.Arrived < group.Count || told[key] {
				continue
			}
			told[key] = true
			item.Name = group.Name
		}
		kept = append(kept, item)
	}
	return kept
}
