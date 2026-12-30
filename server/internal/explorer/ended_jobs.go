package explorer

import (
	"context"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	endedJobKey   = "explorer-job:"
	endedUseful   = 24 * time.Hour
	mostNames     = 3
	longestReason = 300
	longestFolder = 200
)

type endings struct{ whole, partly, none wording.Text }

func endingsOf(kind string) (endings, bool) {
	switch kind {
	case "copy":
		return endings{wording.Say("Copied"), wording.Say("Not everything was copied"), wording.Say("Nothing was copied")}, true
	case "move":
		return endings{wording.Say("Moved"), wording.Say("Not everything was moved"), wording.Say("Nothing was moved")}, true
	case "trash":
		return endings{wording.Say("Moved to the trash"), wording.Say("Not everything is in the trash"), wording.Say("Nothing was deleted")}, true
	case "delete":
		return endings{wording.Say("Deleted"), wording.Say("Not everything was deleted"), wording.Say("Nothing was deleted")}, true
	case "zip":
		return endings{wording.Say("The zip is ready"), wording.Say("Not everything is in the zip"), wording.Say("Could not make the zip")}, true
	case "unzip":
		return endings{wording.Say("Unpacked"), wording.Say("Not everything was unpacked"), wording.Say("Could not unpack it")}, true
	case nodelink.ExplorerUndo:
		return endings{wording.Say("Undone"), wording.Say("Not everything was undone"), wording.Say("Could not undo it")}, true
	default:
		return endings{}, false
	}
}

func isMessage(ended nodelink.ExplorerJobEnded) bool {
	if _, isKnown := endingsOf(ended.Kind); !isKnown || len(ended.Names) == 0 || len(ended.Names) > mostNames || ended.EndedAt.IsZero() {
		return false
	}
	for _, name := range ended.Names {
		if !nodelink.IsExplorerName(name) {
			return false
		}
	}
	if at := ended.At; at != nil && (at.PlaceID == "" || !nodelink.IsExplorerPath(at.Path)) {
		return false
	}
	return ended.Problem == nil || nodelink.IsExplorerPath(ended.Problem.Path) && ended.Problem.Reason != "" && utf8.RuneCountInString(ended.Problem.Reason) <= longestReason
}

func (s *Service) tellEnded(ctx context.Context, deviceID, jobID string, ended nodelink.ExplorerJobEnded) error {
	expires := ended.EndedAt.Add(endedUseful)
	if !s.dependencies.Now().Before(expires) {
		return nil
	}
	said, _ := endingsOf(ended.Kind)
	title := said.whole
	switch {
	case ended.DoneFiles == 0 && ended.HasFailed:
		title = said.none
	case ended.HasFailed || ended.ProblemCount > 0:
		title = said.partly
	}
	return s.dependencies.Push.Send(ctx, core.Message{
		Title:      title,
		Body:       about(ended, core.NameOf(ctx, s.dependencies.Devices, deviceID)),
		Category:   core.CategoryFiles,
		Key:        endedJobKey + deviceID + ":" + jobID,
		Data:       pageOf(deviceID, ended.At),
		OnlyPushed: true,
		HappenedAt: ended.EndedAt,
		ExpiresAt:  expires,
	})
}

func pageOf(deviceID string, at *nodelink.ExplorerSpot) map[string]string {
	if at == nil {
		return nil
	}
	written := func(inside string) string {
		place := "on=" + url.QueryEscape(deviceID) + "&place=" + url.QueryEscape(at.PlaceID)
		if inside == "" {
			return place
		}
		return place + "&path=" + url.QueryEscape(inside)
	}
	folder := written(at.Path)
	if len(folder) > longestFolder {
		folder = written("")
	}
	return map[string]string{"folder": folder}
}

func about(ended nodelink.ExplorerJobEnded, computer string) wording.Text {
	where := wording.AsIs(computer)
	names := wording.AsIs(strings.Join(ended.Names, ", "))
	if more := ended.ItemCount - len(ended.Names); more > 0 {
		names = wording.Say("%s and %d more", names, more)
	}
	whole := wording.Join([]wording.Text{names, where}, " · ")
	problem := ended.Problem
	if problem == nil {
		return whole
	}
	reason := wording.Known(problem.Reason)
	if problem.Path != "" {
		name := path.Base(problem.Path)
		reason = wording.Join([]wording.Text{wording.AsIs(name), reason}, ": ")
		if ended.ItemCount == 1 && ended.Names[0] == name {
			whole = where
		}
	}
	reason = reason.Changed(func(_ wording.Language, text string) string { return text + "." })
	return wording.Join([]wording.Text{whole, reason}, "\n")
}
