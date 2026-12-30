//go:build unix

package explorer

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) works() (end func()) {
	b.Helper()
	opened, err := openJobs(b.state, slog.New(slog.DiscardHandler))
	if err != nil {
		b.Fatal(err)
	}
	opened.pauses = cmp.Or(b.pauses, pauses{first: 2 * time.Millisecond, longest: 20 * time.Millisecond, server: 200 * time.Millisecond, computer: time.Hour})
	opened.piece = cmp.Or(b.piece, usualPiece)
	b.executor.jobs = opened
	ctx, cancel := context.WithCancel(b.Context())
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		b.executor.Watch(ctx)
	}()
	stop := func() {
		cancel()
		<-ended
	}
	b.Cleanup(stop)
	return stop
}

func (b *bench) start(kind string, paths ...string) nodelink.ExplorerJob {
	b.Helper()
	asked := nodelink.ExplorerNewJob{Key: fmt.Sprint(kind, paths), Kind: kind}
	for _, path := range paths {
		asked.Items = append(asked.Items, home(path))
	}
	told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked)
	if err != nil {
		b.Fatal(err)
	}
	return told
}

func (b *bench) jobNow(id string) nodelink.ExplorerJob {
	b.Helper()
	told, err := ask[nodelink.ExplorerJobs](b, nodelink.MethodExplorerJobs, struct{}{})
	index := slices.IndexFunc(told.Items, func(one nodelink.ExplorerJob) bool { return one.ID == id })
	if err != nil || index < 0 {
		b.Fatalf("the job is not known: %+v, %v", told, err)
	}
	return told.Items[index]
}

func (b *bench) ended(id string) nodelink.ExplorerJob {
	b.Helper()
	var last nodelink.ExplorerJob
	until.True(b.T, "the job to end", func() bool {
		last = b.jobNow(id)
		return last.EndedAt != nil
	})
	return last
}

func (b *bench) left(path string) []string {
	b.Helper()
	entries, err := os.ReadDir(filepath.Join(b.home, path))
	if err != nil {
		b.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestDeletingNeverFollowsALink(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("precious/keep.txt", "old/a.txt", "old/deep/b.txt", "old/empty/")
	b.link("../precious", "old/to precious")
	b.link(".", "old/circle")
	b.link("precious/keep.txt", "short")
	told := b.ended(b.start(jobDelete, "old", "short", "old/deep", "old").ID)
	if told.State != jobDone || told.ItemCount != 2 || told.DoneFiles != 5 || *told.Files != 5 || told.DoneBytes != 23 || told.ProblemCount != 0 || !slices.Equal(told.Names, []string{"old", "short"}) {
		t.Errorf("the job is %+v", told)
	}
	if left := b.left(""); !slices.Equal(left, []string{"precious"}) || b.content("precious/keep.txt") != "precious/keep.txt" {
		t.Errorf("%q is left", left)
	}
}

func TestDeletingLeavesWhatIsClosed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write(".config/tsynapse/node.env", ".config/other/a", "hubs/one/hub.env", "hubs/one/backups/b", "hubs/two/c", "keys/.tsynapse-release/k")
	told := b.ended(b.start(jobDelete, ".config", "hubs", "keys", ".config/tsynapse", "nothing").ID)
	want := map[string]nodelink.Code{".config/tsynapse": nodelink.CodeExplorerDenied, "hubs/one": nodelink.CodeExplorerDenied, "keys/.tsynapse-release": nodelink.CodeExplorerDenied, "nothing": nodelink.CodeExplorerMissing}
	if told.State != jobDone || told.DoneFiles != 2 || told.ProblemCount != len(want) {
		t.Errorf("the job is %+v", told)
	}
	for _, problem := range told.Problems {
		if want[problem.Path] != problem.Code || problem.Reason == "" {
			t.Errorf("a problem is %+v", problem)
		}
	}
	if len(b.left(".config/tsynapse"))+len(b.left("hubs/one"))+len(b.left("keys/.tsynapse-release")) != 4 || len(b.left(".config")) != 1 || len(b.left("hubs")) != 1 {
		t.Error("something closed is gone, or something else stayed")
	}
}

func TestTheHomeFolderIsNeverDeleted(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("a.txt")
	asked := nodelink.ExplorerNewJob{Key: "above", Kind: jobDelete, Items: []nodelink.ExplorerSpot{{PlaceID: kindSystem, Path: filepath.Dir(b.home)[1:]}}}
	told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked)
	if err != nil {
		t.Fatal(err)
	}
	if told = b.ended(told.ID); told.State != jobFailed || told.Problems[0].Code != nodelink.CodeExplorerDenied || b.content("a.txt") != "a.txt" {
		t.Errorf("the job is %+v", told)
	}
	_, err = ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, nodelink.ExplorerNewJob{Key: "root", Kind: jobDelete, Items: []nodelink.ExplorerSpot{home("")}})
	b.wantRefused("the place itself", err, nodelink.CodeExplorerBadName)
}

func TestAWholeFolderIsOnlyDeletedAsItWasSeen(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("many/1.txt", "many/2.txt", "many/3.txt", "many/.hidden", "many/a.jpg")
	seen, err := b.list(nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{Path: "many"}, Search: "txt", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	all := func(key string, except ...string) (nodelink.ExplorerJob, error) {
		return ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, nodelink.ExplorerNewJob{
			Key: key, Kind: jobDelete, AllIn: &nodelink.ExplorerWholeFolder{ExplorerSpot: home("many"), Search: "txt", Except: except, Mark: seen.Mark},
		})
	}
	_, err = all("a name that is not there", "2.txt", "unknown.txt")
	b.wantRefused("a name that is not there", err, nodelink.CodeExplorerStale)
	_, err = all("one that is not shown", "a.jpg")
	b.wantRefused("one that is not shown", err, nodelink.CodeExplorerStale)
	b.write("many/4.txt")
	_, err = all("something new", "2.txt")
	b.wantRefused("something new", err, nodelink.CodeExplorerStale)
	if err := os.Remove(filepath.Join(b.home, "many", "4.txt")); err != nil {
		t.Fatal(err)
	}
	told, err := all("as it was", "2.txt")
	if err != nil || told.ItemCount != 2 {
		t.Fatalf("the job is %+v, %v", told, err)
	}
	b.ended(told.ID)
	if left := b.left("many"); !slices.Equal(left, []string{".hidden", "2.txt", "a.jpg"}) {
		t.Errorf("%q is left", left)
	}
	if again, err := all("as it was", "2.txt"); err != nil || again.ID != told.ID {
		t.Errorf("the same request again gives %+v, %v", again, err)
	}
}

func TestAJobGoesOnAfterARestart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("first/a.txt", "second/b.txt")
	b.works()()
	waiting := b.start(jobDelete, "first", "second")
	if err := os.RemoveAll(filepath.Join(b.home, "first")); err != nil {
		t.Fatal(err)
	}
	b.executor.jobs.next(t.Context()).leave()
	if b.executor.Busy() == "" || len(b.executor.Work(node.Asker{})) != 1 {
		t.Error("the computer may rest while a job is not done")
	}
	end := b.works()
	told := b.ended(waiting.ID)
	if told.State != jobDone || told.ProblemCount != 0 || told.DoneFiles != 1 || len(b.left("")) != 0 {
		t.Errorf("the job is %+v, and %q is left", told, b.left(""))
	}
	end()
	b.works()
	if known := b.ended(waiting.ID); known.State != jobDone || b.executor.Busy() != "" {
		t.Errorf("after another restart it is %+v", known)
	}
}

func TestAStoppedJobStaysStopped(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("a.txt", "b.txt")
	b.works()()
	first, second := b.start(jobDelete, "a.txt"), b.start(jobDelete, "b.txt")
	if _, err := ask[struct{}](b, nodelink.MethodExplorerStop, nodelink.ExplorerJobID{ID: first.ID}); err != nil {
		t.Fatal(err)
	}
	b.executor.TurnOff()
	b.works()
	if one, other := b.ended(first.ID), b.ended(second.ID); one.State != jobStopped || other.State != jobStopped || len(b.left("")) != 2 {
		t.Errorf("the jobs are %+v and %+v", one, other)
	}
	_, err := ask[struct{}](b, nodelink.MethodExplorerStop, nodelink.ExplorerJobID{ID: "unknown"})
	b.wantRefused("an unknown job", err, nodelink.CodeExplorerMissing)
	_, err = ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, nodelink.ExplorerNewJob{Key: "k", Kind: "burn", Items: []nodelink.ExplorerSpot{home("a.txt")}})
	b.wantRefused("an unknown kind", err, nodelink.CodeExplorerUnsupported)
}

func TestMeasuringCountsAndChangesNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("one/12345", "one/two/1234567", ".config/tsynapse/node.env")
	b.link("/", "one/root")
	told := b.ended(b.start(jobMeasure, "one", ".config").ID)
	if told.State != jobDone || *told.Files != 3 || *told.Bytes != 24 || told.ProblemCount != 1 {
		t.Errorf("the job is %+v", told)
	}
}

func TestAFolderThatBecomesALinkMeanwhileIsNotEntered(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("precious/keep.txt", "old/deep/a.txt")
	seen, err := os.Lstat(filepath.Join(b.home, "old", "deep"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(b.home, "old", "deep"), filepath.Join(b.home, "aside")); err != nil {
		t.Fatal(err)
	}
	b.write("old/precious/keep.txt")
	b.link("precious", "old/deep")
	var nobody worker
	folder, err := nobody.openDisk(filepath.Join(b.home, "old"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = folder.Close() }()
	entered, err := nobody.enter(stop{folder: folder, name: "deep", real: filepath.Join(b.home, "old", "deep")}, seen)
	if entered != nil {
		t.Error("the link was entered")
	}
	if !errors.Is(err, errMoved) {
		t.Errorf("the failure is %v", err)
	}
}

type listener chan string

func (l listener) Call(_ context.Context, method string, parameters, _ any) error {
	content, err := json.Marshal(parameters)
	l <- method + " " + string(content)
	return err
}

func TestTheHubHearsWhichJobChangedAndNoName(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("secret.txt")
	b.works()
	heard := make(listener, 8)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _ = b.executor.Run(ctx, heard) }()
	told := b.start(jobDelete, "secret.txt")
	if got, want := until.Received(t, heard), fmt.Sprintf(`explorer.jobChanged {"id":%q}`, told.ID); got != want {
		t.Errorf("the hub hears %s, want %s", got, want)
	}
}
