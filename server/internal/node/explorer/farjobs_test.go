//go:build unix

package explorer

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func everyServer() map[string]func(b *bench, folder string) nodelink.ExplorerServer {
	all := map[string]func(b *bench, folder string) nodelink.ExplorerServer{
		"sftp": func(b *bench, folder string) nodelink.ExplorerServer {
			return b.attic(serverstest.ServeSFTP(b.T, folder))
		},
	}
	maps.Copy(all, otherServers)
	return all
}

func (b *bench) work(asked nodelink.ExplorerNewJob) nodelink.ExplorerJob {
	b.Helper()
	told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked)
	if err != nil {
		b.Fatal(err)
	}
	return b.ended(told.ID)
}

func far(placeID string, paths ...string) []nodelink.ExplorerSpot {
	spots := make([]nodelink.ExplorerSpot, len(paths))
	for index, path := range paths {
		spots[index] = nodelink.ExplorerSpot{PlaceID: placeID, Path: path}
	}
	return spots
}

func TestFilesOfAServerAreMeasuredAndDeleted(t *testing.T) {
	t.Parallel()
	for name, serve := range everyServer() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("far/old/a b.txt", "far/old/deep/50% #.txt", "far/old/empty/", "far/mixed/x.txt", "far/mixed/own/node.env", "far/mixed/own/key", "far/keep.txt")
			place := b.keep(serve(b, filepath.Join(b.home, "far"))).ID
			b.works()
			told := b.work(nodelink.ExplorerNewJob{Key: "measure", Kind: jobMeasure, Items: far(place, "old", "keep.txt")})
			if told.State != jobDone || told.DoneFiles != 3 || told.DoneBytes != int64(len("far/old/a b.txt"+"far/old/deep/50% #.txt"+"far/keep.txt")) {
				t.Errorf("the measured files are %+v", told)
			}
			told = b.work(nodelink.ExplorerNewJob{Key: "delete", Kind: jobDelete, Items: far(place, "old", "missing", "mixed")})
			if told.State != jobDone || told.DoneFiles != 3 || told.CanUndo || told.ProblemCount != 2 {
				t.Errorf("the deleted files are %+v", told)
			}
			codes := []nodelink.Code{}
			for _, problem := range told.Problems {
				codes = append(codes, problem.Code)
			}
			if !slices.Equal(codes, []nodelink.Code{nodelink.CodeExplorerMissing, nodelink.CodeExplorerDenied}) {
				t.Errorf("the problems are %+v", told.Problems)
			}
			if left := b.left("far"); !slices.Equal(left, []string{"keep.txt", "mixed"}) {
				t.Errorf("there is still %q", left)
			}
			if left := b.left("far/mixed/own"); !slices.Equal(left, []string{"key", "node.env"}) || len(b.left("far/mixed")) != 1 {
				t.Errorf("the closed folder has %q", left)
			}
			for kind, code := range map[string]nodelink.Code{jobTrash: nodelink.CodeExplorerUnsupported, jobCopy: nodelink.CodeExplorerUnsupported} {
				asked := nodelink.ExplorerNewJob{Key: kind, Kind: kind, Items: far(place, "keep.txt")}
				if kind == jobCopy {
					asked.To = &nodelink.ExplorerSpot{PlaceID: "home"}
				}
				_, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked)
				b.wantRefused(kind, err, code)
			}
			shown, err := b.listAt(place, "")
			if err != nil {
				t.Fatal(err)
			}
			told = b.work(nodelink.ExplorerNewJob{Key: "all", Kind: jobDelete, AllIn: &nodelink.ExplorerWholeFolder{ExplorerSpot: nodelink.ExplorerSpot{PlaceID: place}, Hidden: true, Mark: shown.Mark, Except: []string{"mixed"}}})
			if left := b.left("far"); told.State != jobDone || !slices.Equal(left, []string{"mixed"}) {
				t.Errorf("after all but one is %q, %+v", left, told)
			}
		})
	}
}

func TestDeletingOnAServerFollowsNoLink(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/precious/keep.txt", "far/old/a.txt")
	b.link("../precious", "far/old/link")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far")))).ID
	b.works()
	told := b.work(nodelink.ExplorerNewJob{Key: "delete", Kind: jobDelete, Items: far(place, "old")})
	if left := b.left("far"); told.State != jobDone || !slices.Equal(left, []string{"precious"}) || len(b.left("far/precious")) != 1 {
		t.Errorf("there is %q after %+v", left, told)
	}
}

func TestDeletingOnThisComputerAsAServerKeepsTheFolderOfTsynapse(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write(".config/other.txt", ".config/tsynapse/a.txt")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, "/"))).ID
	own := b.executor.computer.own
	b.executor.computer.kept = []string{own}
	inside, err := filepath.Rel("/", filepath.Dir(own))
	if err != nil {
		t.Fatal(err)
	}
	b.works()
	told := b.work(nodelink.ExplorerNewJob{Key: "delete", Kind: jobDelete, Items: far(place, inside)})
	if told.State != jobFailed || told.DoneFiles != 0 || told.Problems[0].Code != nodelink.CodeExplorerDenied || b.content(".config/other.txt") == "" {
		t.Errorf("the job is %+v", told)
	}
}

type shaky struct {
	servers.Session

	isLost *atomic.Bool
}

func (s shaky) Remove(path string, isFolder bool) error {
	err := s.Session.Remove(path, isFolder)
	if s.isLost.CompareAndSwap(false, true) {
		return errors.Join(servers.ErrUnreachable, s.Close())
	}
	return err
}

func TestAnAnswerThatIsLostStopsNoDeleting(t *testing.T) {
	t.Parallel()
	for name, comesBack := range map[string]bool{"comes back": true, "stays away": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("far/old/a.txt", "far/old/b.txt", "far/old/c.txt")
			place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far")))).ID
			var isLost atomic.Bool
			b.executor.book.pool = servers.NewPool(func(ctx context.Context, server servers.Server) (servers.Session, error) {
				if isLost.Load() && !comesBack {
					return nil, servers.ErrUnreachable
				}
				session, err := servers.Connect(ctx, server)
				return shaky{Session: session, isLost: &isLost}, err
			})
			b.works()
			told := b.work(nodelink.ExplorerNewJob{Key: "delete", Kind: jobDelete, Items: far(place, "old")})
			if comesBack && (told.State != jobDone || told.DoneFiles != 3 || told.ProblemCount != 0 || len(b.left("far")) != 0) {
				t.Errorf("the job is %+v", told)
			}
			if !comesBack && (told.State != jobFailed || told.ProblemCount != 1 || told.Problems[0].Code != nodelink.CodeExplorerUnreachable || len(b.left("far/old")) != 2) {
				t.Errorf("the job is %+v", told)
			}
		})
	}
}
