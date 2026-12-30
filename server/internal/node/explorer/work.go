package explorer

import (
	"cmp"
	"context"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) sendAcross(ctx context.Context, asked nodelink.ExplorerSending) (any, error) {
	if asked.Kind != jobCopy && asked.Kind != jobMove || asked.To == nil || asked.Host.DeviceID == "" || !guestID.MatchString(asked.Host.Guest.ID) {
		return nil, errInvalid
	}
	asked.To = &nodelink.ExplorerSpot{PlaceID: computerPrefix + asked.Host.DeviceID, Path: asked.To.Path}
	return e.start(ctx, asked.ExplorerNewJob, &asked.Host)
}

func (e *Executor) start(ctx context.Context, asked nodelink.ExplorerNewJob, host *nodelink.ExplorerHost) (nodelink.ExplorerJob, error) {
	if known, isKnown := e.jobs.known(asked.Key); isKnown && asked.Key != "" {
		return known, nil
	}
	if asked.Key == "" || (len(asked.Items) == 0) == (asked.AllIn == nil) || len(asked.Items) > nodelink.MostExplorerItems {
		return nodelink.ExplorerJob{}, errInvalid
	}
	needsFolder := asked.Kind == jobCopy || asked.Kind == jobMove || asked.Kind == jobZip || asked.Kind == jobUnzip
	if !needsFolder && asked.Kind != jobDelete && asked.Kind != jobMeasure && asked.Kind != jobTrash {
		return nodelink.ExplorerJob{}, errNoSuchWork
	}
	asked.WhenThere = cmp.Or(asked.WhenThere, thereAsk)
	if needsFolder != (asked.To != nil) || !slices.Contains([]string{thereAsk, thereSkip, thereReplace, thereBoth}, asked.WhenThere) {
		return nodelink.ExplorerJob{}, errInvalid
	}
	if err := mayPack(asked); err != nil {
		return nodelink.ExplorerJob{}, err
	}
	asked.Items = withoutInner(asked.Items)
	if err := hasATrash(asked); err != nil {
		return nodelink.ExplorerJob{}, err
	}
	if all := asked.AllIn; all != nil {
		items, err := e.allIn(ctx, *all)
		if err != nil {
			return nodelink.ExplorerJob{}, err
		}
		asked.Items = items
	}
	for _, item := range asked.Items {
		if item.Path == "" || !nodelink.IsExplorerPath(item.Path) {
			return nodelink.ExplorerJob{}, errBadName
		}
	}
	items, err := through(ctx, asked.Items[0], diskPatience, func() ([]chosen, error) { return e.computer.choose(ctx, asked.Items), nil })
	if err != nil {
		return nodelink.ExplorerJob{}, err
	}
	return e.jobs.add(asked, items, host)
}

func mayPack(asked nodelink.ExplorerNewJob) error {
	if asked.Kind != jobZip && asked.Kind != jobUnzip {
		return nil
	}
	if isServer(asked.To.PlaceID) || asked.Kind == jobUnzip && isAnyOnServer(asked) {
		return errNoSuchWork
	}
	if asked.Kind == jobUnzip {
		return nil
	}
	_, err := newName(asked.Name)
	return err
}

func isAnyOnServer(asked nodelink.ExplorerNewJob) bool {
	return asked.AllIn != nil && isServer(asked.AllIn.PlaceID) || slices.ContainsFunc(asked.Items, func(item nodelink.ExplorerSpot) bool { return isServer(item.PlaceID) })
}

func hasATrash(asked nodelink.ExplorerNewJob) error {
	if asked.Kind == jobTrash && isAnyOnServer(asked) {
		return errNoTrash
	}
	return nil
}

func (e *Executor) allIn(ctx context.Context, whole nodelink.ExplorerWholeFolder) ([]nodelink.ExplorerSpot, error) {
	found, err := e.readFolder(ctx, nodelink.ExplorerList{ExplorerSpot: whole.ExplorerSpot, Hidden: whole.Hidden, Search: whole.Search})
	if err != nil {
		return nil, err
	}
	if found.mark != whole.Mark {
		return nil, errStale
	}
	stays := map[string]bool{}
	for _, name := range whole.Except {
		stays[name] = true
	}
	items := make([]nodelink.ExplorerSpot, 0, len(found.entries))
	for _, entry := range found.entries {
		if stays[entry.Name] {
			delete(stays, entry.Name)
			continue
		}
		items = append(items, nodelink.ExplorerSpot{PlaceID: whole.PlaceID, Path: path.Join(whole.Path, entry.Name)})
	}
	if len(stays) > 0 || len(items) == 0 {
		return nil, errStale
	}
	return items, nil
}

func withoutInner(items []nodelink.ExplorerSpot) []nodelink.ExplorerSpot {
	chosen := make(map[nodelink.ExplorerSpot]bool, len(items))
	return slices.DeleteFunc(slices.Clone(items), func(item nodelink.ExplorerSpot) bool {
		if chosen[item] {
			return true
		}
		chosen[item] = true
		return slices.ContainsFunc(items, func(other nodelink.ExplorerSpot) bool {
			return other.PlaceID == item.PlaceID && strings.HasPrefix(item.Path, other.Path+"/")
		})
	})
}

func (e *Executor) work(w *worker) {
	w.begin(e.computer, e.book)
	w.wayTo = e.wayTo
	defer w.sayGoodbye()
	switch {
	case w.job.Undoes != "":
		w.undo()
	case w.job.Kind == jobMeasure:
		w.measure()
	case w.job.Kind == jobCopy, w.job.Kind == jobMove:
		w.carry()
	case w.job.Kind == jobZip:
		w.pack()
	case w.job.Kind == jobUnzip:
		w.unpack()
	case w.job.Kind == jobTrash:
		w.throwAway()
	default:
		w.delete()
	}
	w.finish()
}

func (w *worker) measure() {
	w.change(func(told *job) { told.DoneFiles, told.DoneBytes, told.Problems, told.ProblemCount = 0, 0, nil, 0 })
	w.all(errand{file: func(at stop, details fs.FileInfo) error {
		w.did(at.name, 1, sizeOnDisk(details))
		return nil
	}})
	if w.ctx.Err() == nil {
		w.count(0, 0)
	}
}

func (w *worker) countFirst() {
	var files, bytes int64
	w.isSilent = true
	w.all(errand{file: func(_ stop, details fs.FileInfo) error {
		files++
		bytes += sizeOnDisk(details)
		return nil
	}})
	w.isSilent = false
	if w.ctx.Err() == nil {
		w.count(files, bytes)
	}
}

func (w *worker) delete() {
	w.countFirst()
	w.all(errand{
		staysOnADisk: true,
		file: func(at stop, details fs.FileInfo) error {
			err := at.folder.Remove(at.name, false)
			if err == nil {
				w.did(at.name, 1, sizeOnDisk(details))
			}
			return err
		},
		after: func(folder shelf, name string) error { return folder.Remove(name, true) },
	})
}

func sizeOnDisk(details fs.FileInfo) int64 {
	if !details.Mode().IsRegular() {
		return 0
	}
	return details.Size()
}
