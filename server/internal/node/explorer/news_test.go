//go:build unix

package explorer

import (
	"context"
	"errors"
	"log/slog"
	"reflect"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type listeningHub struct {
	answer error
	heard  chan nodelink.ExplorerJobChanged
}

func (h listeningHub) Call(ctx context.Context, _ string, parameters, _ any) error {
	changed, _ := parameters.(nodelink.ExplorerJobChanged)
	if changed.Ended == nil {
		return h.answer
	}
	select {
	case h.heard <- changed:
	case <-ctx.Done():
	}
	return h.answer
}

func (b *bench) tells(answer error) (heard chan nodelink.ExplorerJobChanged, end func()) {
	hub := listeningHub{answer: answer, heard: make(chan nodelink.ExplorerJobChanged)}
	ctx, cancel := context.WithCancel(b.Context())
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		_ = b.executor.jobs.tell(ctx, hub)
	}()
	end = func() {
		cancel()
		<-ended
	}
	b.Cleanup(end)
	return hub.heard, end
}

func (b *bench) isUntold(id string) bool {
	b.executor.jobs.mutex.Lock()
	defer b.executor.jobs.mutex.Unlock()
	return b.executor.jobs.all[id].Untold != nil
}

func TestTheEndOfALongJobReachesTheHubAlsoAfterARestart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("from/one", "to/")
	end := b.works()
	b.executor.jobs.long = 0
	done := b.ended(b.begins(jobCopy, to("home", "to"), home("from/one")))
	failed := b.ended(b.begins(jobDelete, nil, home("from/none")))
	heard, silent := b.tells(errors.New("the link is broken"))
	until.Received(t, heard)
	silent()
	if !b.isUntold(done.ID) || !b.isUntold(failed.ID) {
		t.Fatal("news that the hub did not take are forgotten")
	}
	end()
	b.works()
	heard, _ = b.tells(nil)
	told := map[string]nodelink.ExplorerJobEnded{}
	for range 2 {
		news := until.Received(t, heard)
		told[news.ID] = *news.Ended
	}
	want := map[string]nodelink.ExplorerJobEnded{
		done.ID:   {Kind: jobCopy, Names: []string{"one"}, ItemCount: 1, DoneFiles: 1, At: to("home", "to"), EndedAt: *done.EndedAt},
		failed.ID: {Kind: jobDelete, HasFailed: true, Names: []string{"none"}, ItemCount: 1, ProblemCount: 1, Problem: &failed.Problems[0], At: to("home", "from"), EndedAt: *failed.EndedAt},
	}
	if !reflect.DeepEqual(told, want) {
		t.Errorf("the hub heard %+v, want %+v", told, want)
	}
	until.True(t, "the news to be told once", func() bool { return !b.isUntold(done.ID) && !b.isUntold(failed.ID) })
	if kept, err := openJobs(b.state, slog.New(slog.DiscardHandler)); err != nil || kept.all[done.ID].Untold != nil {
		t.Errorf("after a restart it would be told again, %v", err)
	}
}

func TestOnlyALongJobThatNobodyStoppedIsNews(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	begin := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for name, test := range map[string]struct {
		kind, state string
		took        time.Duration
		isNews      bool
	}{
		"done":    {jobCopy, jobDone, longWork, true},
		"failed":  {jobMove, jobFailed, longWork, true},
		"short":   {jobCopy, jobFailed, longWork - time.Second, false},
		"stopped": {jobCopy, jobStopped, time.Hour, false},
		"counted": {jobMeasure, jobDone, time.Hour, false},
	} {
		end := begin.Add(test.took)
		one := &job{record: record{Kind: test.kind, State: test.state, StartedAt: begin, EndedAt: &end}}
		if got := b.executor.jobs.newsOf(one) != nil; got != test.isNews {
			t.Errorf("%s: news = %v", name, got)
		}
	}
}

func TestTheNewsOfACopyToAnotherComputerLeadToItsBeginning(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	one := &job{record: record{Kind: jobCopy, To: to(computerPrefix+"laptop", "there"), Host: &nodelink.ExplorerHost{}}, items: []chosen{{ExplorerSpot: home("from/one")}}}
	if got := b.executor.jobs.folderOf(one); !reflect.DeepEqual(got, to("home", "from")) {
		t.Errorf("the news lead to %+v", got)
	}
}
