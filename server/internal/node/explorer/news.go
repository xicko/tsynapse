package explorer

import (
	"context"
	"path"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	longWork     = time.Minute
	tellEvery    = time.Second
	tellPatience = 10 * time.Second
)

func (j *jobs) newsOf(one *job) *nodelink.ExplorerJobEnded {
	if one.State == jobStopped || one.Kind == jobMeasure || one.EndedAt.Sub(one.StartedAt) < j.long {
		return nil
	}
	ended := &nodelink.ExplorerJobEnded{
		Kind: one.Kind, HasFailed: one.State == jobFailed, Names: one.Names, ItemCount: one.ItemCount, DoneFiles: one.DoneFiles, ProblemCount: one.ProblemCount, At: j.folderOf(one), EndedAt: *one.EndedAt,
	}
	if one.Undoes != "" {
		ended.Kind = nodelink.ExplorerUndo
	}
	if len(one.Problems) > 0 {
		ended.Problem = &one.Problems[0]
	}
	return ended
}

func (j *jobs) folderOf(one *job) *nodelink.ExplorerSpot {
	switch {
	case one.To != nil && one.Host == nil:
		return one.To
	case len(one.items) > 0:
		first := one.items[0]
		folder := path.Dir(first.Path)
		if folder == "." {
			folder = ""
		}
		return &nodelink.ExplorerSpot{PlaceID: first.PlaceID, Path: folder}
	case j.all[one.Undoes] != nil:
		return j.all[one.Undoes].To
	default:
		return nil
	}
}

func (j *jobs) takeNews() map[string]*nodelink.ExplorerJobEnded {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	taken := map[string]*nodelink.ExplorerJobEnded{}
	for id := range j.changed {
		taken[id] = nil
	}
	for id, one := range j.all {
		if one.Untold != nil {
			taken[id] = one.Untold
		}
	}
	j.changed = map[string]struct{}{}
	return taken
}

func (j *jobs) wasTold(id string, ended *nodelink.ExplorerJobEnded) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	if one := j.all[id]; one != nil && one.Untold == ended {
		one.Untold = nil
		j.save(one)
	}
}

func (j *jobs) tell(ctx context.Context, hub node.Caller) error {
	poke.Send(j.news)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-j.news:
		}
		for id, ended := range j.takeNews() {
			calling, cancel := context.WithTimeout(ctx, tellPatience)
			err := hub.Call(calling, nodelink.MethodExplorerJobChanged, nodelink.ExplorerJobChanged{ExplorerJobID: nodelink.ExplorerJobID{ID: id}, Ended: ended}, nil)
			cancel()
			if err != nil {
				j.logger.Debug("the hub did not hear of a job with files", "reason", err)
			}
			if ended != nil && (err == nil || nodelink.HasCode(err, nodelink.CodeInvalid)) {
				j.wasTold(id, ended)
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(tellEvery):
		}
	}
}
