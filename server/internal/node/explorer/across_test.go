//go:build unix

package explorer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func to(placeID, path string) *nodelink.ExplorerSpot {
	return &nodelink.ExplorerSpot{PlaceID: placeID, Path: path}
}

func (b *bench) brings(kind string, target *nodelink.ExplorerSpot, whenThere string, items ...nodelink.ExplorerSpot) nodelink.ExplorerJob {
	b.Helper()
	return b.work(nodelink.ExplorerNewJob{Key: fmt.Sprint(kind, *target, whenThere, items), Kind: kind, To: target, WhenThere: whenThere, Items: items})
}

func (b *bench) wantDone(what string, told nodelink.ExplorerJob, files int64) {
	b.Helper()
	if told.State != jobDone || told.DoneFiles != files || told.ProblemCount != 0 {
		b.Errorf("%s: the job is %+v", what, told)
	}
}

func (b *bench) wantContent(what string, wanted map[string]string) {
	b.Helper()
	for path, content := range wanted {
		if now := b.content(path); now != content {
			b.Errorf("%s: %s holds %q, want %q", what, path, now, content)
		}
	}
}

func (b *bench) wantTree(what, folder string, wanted ...string) {
	b.Helper()
	found := []string{}
	if err := fs.WalkDir(os.DirFS(filepath.Join(b.home, folder)), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}
		if entry.IsDir() {
			path += "/"
		}
		found = append(found, path)
		return nil
	}); err != nil {
		b.Fatal(err)
	}
	slices.Sort(found)
	slices.Sort(wanted)
	if !slices.Equal(found, wanted) {
		b.Errorf("%s: %s has %q, want %q", what, folder, found, wanted)
	}
}

func TestFilesTravelToAServerAndBack(t *testing.T) {
	t.Parallel()
	for name, serve := range everyServer() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("mine/50%#.txt", "mine/deep/b.txt", "mine/empty/", "far/", "back/", "moved/")
			long := strings.Repeat("0123456789abcdef", 1<<16)
			if err := os.WriteFile(filepath.Join(b.home, "mine/deep/long"), []byte(long), 0o600); err != nil {
				t.Fatal(err)
			}
			place := b.keep(serve(b, filepath.Join(b.home, "far"))).ID
			b.works()
			whole := []string{"50%#.txt", "deep/", "deep/b.txt", "deep/long", "empty/"}
			contents := func(folder string) map[string]string {
				return map[string]string{folder + "/50%#.txt": "mine/50%#.txt", folder + "/deep/b.txt": "mine/deep/b.txt", folder + "/deep/long": long}
			}

			told := b.brings(jobCopy, to(place, ""), thereAsk, home("mine"))
			b.wantDone("to the server", told, 3)
			if told.CanUndo || told.DoneBytes != *told.Bytes {
				t.Errorf("the job is %+v", told)
			}
			b.wantTree("to the server", "far/mine", whole...)
			b.wantContent("to the server", contents("far/mine"))

			told = b.brings(jobCopy, to("home", "back"), thereAsk, far(place, "mine")...)
			b.wantDone("from the server", told, 3)
			b.wantTree("from the server", "back/mine", whole...)
			b.wantContent("from the server", contents("back/mine"))
			if !told.CanUndo {
				t.Errorf("nothing here can be undone: %+v", told)
			}

			b.write("back/mine/50%#.txt")
			told = b.brings(jobCopy, to(place, "mine"), thereReplace, home("back/mine/50%#.txt"))
			b.wantDone("replaced", told, 1)
			b.wantTree("replaced", "far/mine", whole...)
			b.wantContent("replaced", map[string]string{"far/mine/50%#.txt": "back/mine/50%#.txt"})

			b.wantDone("moved there", b.brings(jobMove, to("home", "moved"), thereAsk, far(place, "mine")...), 3)
			b.wantTree("moved there", "moved/mine", whole...)
			b.wantTree("moved there", "far")
			b.wantDone("moved back", b.brings(jobMove, to(place, ""), thereAsk, home("moved/mine")), 3)
			b.wantTree("moved back", "far/mine", whole...)
			b.wantTree("moved back", "moved")
		})
	}
}

func TestFilesTravelBetweenTwoServersAndWithinOne(t *testing.T) {
	t.Parallel()
	for name, serve := range everyServer() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("far/one/a.txt", "far/one/deep/b.txt", "far/other/", "attic/one/a.txt")
			place := b.keep(serve(b, filepath.Join(b.home, "far"))).ID
			attic := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "attic")))).ID
			b.works()
			b.wantDone("both kept", b.brings(jobCopy, to(attic, ""), thereBoth, far(place, "one")...), 2)
			b.wantTree("both kept", "attic", "one/", "one/a.txt", "one (2)/", "one (2)/a.txt", "one (2)/deep/", "one (2)/deep/b.txt")
			b.wantDone("joined", b.brings(jobMove, to(place, "one"), thereReplace, far(attic, "one/a.txt")...), 1)
			b.wantContent("joined", map[string]string{"far/one/a.txt": "attic/one/a.txt"})
			b.wantDone("within one", b.brings(jobMove, to(place, "other"), thereAsk, far(place, "one")...), 2)
			b.wantTree("within one", "far", "other/", "other/one/", "other/one/a.txt", "other/one/deep/", "other/one/deep/b.txt")
			b.wantDone("beside itself", b.brings(jobCopy, to(place, "other/one"), thereAsk, far(place, "other/one/a.txt")...), 1)
			b.wantTree("beside itself", "far/other/one", "a (2).txt", "a.txt", "deep/", "deep/b.txt")
		})
	}
}

func TestAReplacedFileOnAServerTakesNoOtherAway(t *testing.T) {
	t.Parallel()
	for name, serve := range everyServer() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("far/a.txt", "far/a.txt.old", "far/new/a.txt", "far/new/a.txt.old")
			place := b.keep(serve(b, filepath.Join(b.home, "far"))).ID
			b.works()
			b.wantDone("a move", b.brings(jobMove, to(place, ""), thereReplace, far(place, "new/a.txt")...), 1)
			b.wantTree("a move", "far", "a.txt", "a.txt.old", "new/", "new/a.txt.old")
			b.wantContent("a move", map[string]string{"far/a.txt": "far/new/a.txt", "far/a.txt.old": "far/a.txt.old", "far/new/a.txt.old": "far/new/a.txt.old"})
		})
	}
}

func TestWhatCannotTravelStaysAndIsNamed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("one/a.txt", "one/.config/tsynapse/key", "one/.config/tsynapse/node.env", "far/")
	b.link("a.txt", "one/link")
	b.executor.computer.kept = []string{filepath.Join(b.home, "one", ".config", "tsynapse")}
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far")))).ID
	b.works()
	told := b.brings(jobMove, to(place, ""), thereAsk, home("one"))
	codes := map[string]nodelink.Code{}
	for _, problem := range told.Problems {
		codes[problem.Path] = problem.Code
	}
	if told.DoneFiles != 1 || told.ProblemCount != 2 || codes["one/link"] != nodelink.CodeExplorerUnsupported || codes["one/.config/tsynapse"] != nodelink.CodeExplorerDenied {
		t.Errorf("the job is %+v", told)
	}
	b.wantTree("the server", "far", "one/", "one/.config/", "one/a.txt")
	b.wantTree("this computer", "one", ".config/", ".config/tsynapse/", ".config/tsynapse/key", ".config/tsynapse/node.env", "link")
}

func TestAServerThatIsThisComputerLosesNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("one/a.txt", "one/deep/b.txt")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, b.home))).ID
	b.works()
	before := b.tree()
	for what, told := range map[string]nodelink.ExplorerJob{
		"into itself from here":  b.brings(jobMove, to(place, "one/deep"), thereAsk, home("one")),
		"into itself from there": b.brings(jobMove, to("home", "one/deep"), thereAsk, far(place, "one")...),
		"into itself over there": b.brings(jobCopy, to(place, "one/deep"), thereAsk, far(place, "one")...),
		"onto itself from here":  b.brings(jobMove, to(place, "one"), thereReplace, home("one/a.txt")),
		"onto itself from there": b.brings(jobMove, to("home", ""), thereReplace, far(place, "one")...),
	} {
		if told.DoneFiles != 0 && !strings.HasPrefix(what, "onto") {
			t.Errorf("%s: the job is %+v", what, told)
		}
	}
	if after := b.tree(); after != before {
		t.Errorf("there is %q, want %q", after, before)
	}
	b.wantContent("both", map[string]string{"one/a.txt": "one/a.txt", "one/deep/b.txt": "one/deep/b.txt"})
}

type cutting struct {
	servers.Session

	write   func(session servers.Session, full string, one servers.Upload) error
	replace func(session servers.Session, from, to, aside string) error
}

func (c cutting) Write(full string, one servers.Upload) error {
	if c.write == nil {
		return c.Session.Write(full, one)
	}
	return c.write(c.Session, full, one)
}

func (c cutting) Replace(from, to, aside string) error {
	if c.replace == nil {
		return c.Session.Replace(from, to, aside)
	}
	return c.replace(c.Session, from, to, aside)
}

func (b *bench) cuts(isAway *atomic.Bool, how cutting) {
	b.executor.book.pool = servers.NewPool(func(ctx context.Context, server servers.Server) (servers.Session, error) {
		if isAway.Load() {
			return nil, servers.ErrUnreachable
		}
		session, err := servers.Connect(ctx, server)
		how.Session = session
		return how, err
	})
}

func halfOf(session servers.Session, full string, one servers.Upload) error {
	one.Content = io.LimitReader(one.Content, one.Size/2)
	return errors.Join(session.Write(full, one), session.Close(), servers.ErrUnreachable)
}

func TestAConnectionThatEndsInAFileCostsNothing(t *testing.T) {
	t.Parallel()
	for name, comesBack := range map[string]bool{"comes back": true, "stays away": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("one/a.txt", "one/b.txt", "far/")
			place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far")))).ID
			var isAway, isCut atomic.Bool
			b.cuts(&isAway, cutting{write: func(session servers.Session, full string, one servers.Upload) error {
				if isCut.CompareAndSwap(false, true) {
					isAway.Store(!comesBack)
					return halfOf(session, full, one)
				}
				return session.Write(full, one)
			}})
			b.works()
			told := b.brings(jobMove, to(place, ""), thereAsk, home("one"))
			if comesBack {
				b.wantDone("after the cut", told, 2)
				b.wantTree("after the cut", "far/one", "a.txt", "b.txt")
				b.wantContent("after the cut", map[string]string{"far/one/a.txt": "one/a.txt", "far/one/b.txt": "one/b.txt"})
				if told.DoneBytes != *told.Bytes {
					t.Errorf("the half file was counted: %+v", told)
				}
				return
			}
			if told.State != jobFailed || told.DoneFiles != 0 || told.Problems[0].Code != nodelink.CodeExplorerUnreachable {
				t.Errorf("the job is %+v", told)
			}
			b.wantTree("without the server", "one", "a.txt", "b.txt")
		})
	}
}

func TestAnOldFileComesBackWhenReplacingItIsCut(t *testing.T) {
	t.Parallel()
	for name, steps := range map[string]int{"after the first step": 1, "after the second step": 2} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("a.txt", "far/a.txt")
			place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far")))).ID
			var isAway, isCut atomic.Bool
			b.cuts(&isAway, cutting{replace: func(session servers.Session, from, to, aside string) error {
				if !isCut.CompareAndSwap(false, true) {
					return session.Replace(from, to, aside)
				}
				err := session.Rename(to, aside)
				if steps > 1 {
					err = errors.Join(err, session.Rename(from, to))
				}
				return errors.Join(err, session.Close(), servers.ErrUnreachable)
			}})
			b.works()
			b.wantDone("replaced", b.brings(jobCopy, to(place, ""), thereReplace, home("a.txt")), 1)
			b.wantTree("replaced", "far", "a.txt")
			b.wantContent("replaced", map[string]string{"far/a.txt": "a.txt"})
		})
	}
}

func TestAnOldFileComesBackAfterARestart(t *testing.T) {
	t.Parallel()
	for name, wanted := range map[string]string{"with the new file": "a.txt", "without it": "far/a.txt"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("a.txt", "far/a.txt")
			place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far")))).ID
			b.works()()
			told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, nodelink.ExplorerNewJob{Key: name, Kind: jobCopy, To: to(place, ""), WhenThere: thereReplace, Items: []nodelink.ExplorerSpot{home("a.txt")}})
			if err != nil {
				t.Fatal(err)
			}
			first := b.executor.jobs.next(t.Context())
			first.begin(b.executor.computer, b.executor.book, newShownArchives())
			into, err := first.openTarget()
			if err != nil {
				t.Fatal(err)
			}
			if err := first.announceReplaced(into, "a.txt"); err != nil {
				t.Fatal(err)
			}
			first.leave()
			b.rename("far/a.txt", "far/"+partStart+told.ID+asideEnd)
			if wanted != "a.txt" {
				b.rename("a.txt", "another.txt")
			}
			b.works()
			b.ended(told.ID)
			b.wantTree(name, "far", "a.txt")
			b.wantContent(name, map[string]string{"far/a.txt": wanted})
		})
	}
}

func TestACopyToAServerThatStopsLeavesNoHalfFile(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"stop", "restart"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("one/a.txt", "one/b.txt", "far/")
			place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far")))).ID
			var isAway, isStuck atomic.Bool
			isInside := make(chan struct{})
			b.cuts(&isAway, cutting{write: func(session servers.Session, full string, one servers.Upload) error {
				if !strings.HasSuffix(full, partEnd) || !isStuck.CompareAndSwap(false, true) {
					return session.Write(full, one)
				}
				content := one.Content
				one.Content = io.MultiReader(io.LimitReader(content, 3), readerFunc(func(into []byte) (int, error) {
					select {
					case <-isInside:
					default:
						close(isInside)
					}
					<-time.After(10 * time.Millisecond)
					if _, err := content.Read(into[:0]); err != nil {
						return 0, err
					}
					return 0, nil
				}))
				return session.Write(full, one)
			}})
			end := b.works()
			asked := nodelink.ExplorerNewJob{Key: how, Kind: jobCopy, To: to(place, ""), WhenThere: thereAsk, Items: []nodelink.ExplorerSpot{home("one")}}
			told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked)
			if err != nil {
				t.Fatal(err)
			}
			<-isInside
			until.True(t, "the half file to be there", func() bool { return strings.Contains(b.tree(), partEnd) })
			if how == "restart" {
				end()
				b.works()
				b.wantDone("after the restart", b.ended(told.ID), 2)
				b.wantTree("after the restart", "far/one", "a.txt", "b.txt")
				return
			}
			if _, err := ask[struct{}](b, nodelink.MethodExplorerStop, nodelink.ExplorerJobID{ID: told.ID}); err != nil {
				t.Fatal(err)
			}
			until.True(t, "no half file to be left", func() bool { return !strings.Contains(b.tree(), partEnd) })
			if told = b.ended(told.ID); told.State != jobStopped || told.DoneFiles != 0 {
				t.Errorf("the job is %+v", told)
			}
		})
	}
}

type readerFunc func(into []byte) (int, error)

func (f readerFunc) Read(into []byte) (int, error) { return f(into) }
