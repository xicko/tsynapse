//go:build unix

package explorer

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	testPiece = 64 << 10
	longFile  = 2 << 20
)

var forLong = pauses{first: 2 * time.Millisecond, longest: 20 * time.Millisecond, server: time.Hour, computer: time.Hour}

func noise(seed uint64, size int) []byte {
	content := make([]byte, size)
	source := rand.NewChaCha8([32]byte{byte(seed)})
	_, _ = source.Read(content)
	return content
}

func (b *bench) put(path string, content []byte) {
	b.Helper()
	b.write(filepath.Dir(path) + "/")
	if err := os.WriteFile(filepath.Join(b.home, path), content, 0o400); err != nil {
		b.Fatal(err)
	}
}

func (b *bench) wantSame(what, path string, wanted []byte) {
	b.Helper()
	if found := []byte(b.content(path)); !bytes.Equal(found, wanted) {
		b.Errorf("%s: %s has %d bytes that are not those of the source with %d", what, path, len(found), len(wanted))
	}
}

func (b *bench) behindAGate(serve func(b *bench, folder string) nodelink.ExplorerServer) (string, *serverstest.Gate) {
	b.Helper()
	shown := serve(b, filepath.Join(b.home, "far"))
	gate := serverstest.InFrontOf(b.T, *shown.Host, *shown.Port)
	shown.Port = &gate.Port
	return b.keep(shown).ID, gate
}

func (b *bench) begins(kind string, target *nodelink.ExplorerSpot, items ...nodelink.ExplorerSpot) string {
	b.Helper()
	told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, nodelink.ExplorerNewJob{Key: fmt.Sprint(kind, items), Kind: kind, To: target, WhenThere: thereAsk, Items: items})
	if err != nil {
		b.Fatal(err)
	}
	return told.ID
}

func (b *bench) triesAgain(id string) nodelink.ExplorerJob {
	b.Helper()
	told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerRetry, nodelink.ExplorerJobID{ID: id})
	if err != nil {
		b.Fatal(err)
	}
	return told
}

func (b *bench) hasNoHalfFile(what string) {
	b.Helper()
	if tree := b.tree(); strings.Contains(tree, partStart) {
		b.Errorf("%s: a half file is left in %q", what, tree)
	}
}

type brokenWay struct {
	kind  string
	cutAt int64
	most  int64
}

func TestAServerThatComesBackCostsNothing(t *testing.T) {
	t.Parallel()
	for name, about := range map[string]map[string]brokenWay{
		"sftp":   {"to": {jobCopy, longFile * 3 / 4, longFile / 2}, "from": {jobCopy, longFile * 3 / 4, longFile / 2}, "move to": {jobMove, longFile * 3 / 4, longFile * 3 / 2}},
		"webdav": {"to": {jobCopy, longFile * 3 / 4, longFile * 3 / 2}, "from": {jobCopy, longFile * 3 / 4, longFile / 2}},
		"ftp":    {"to": {jobCopy, 200, longFile}, "from": {jobCopy, 200, longFile}},
	} {
		serve, isKnown := everyServer()[name]
		if !isKnown {
			t.Fatalf("there is no server %q", name)
		}
		for direction, one := range about {
			t.Run(name+" "+direction, func(t *testing.T) {
				t.Parallel()
				b := newBench(t)
				b.piece, b.pauses = testPiece, forLong
				content := noise(1, longFile)
				b.write("far/", "mine/")
				from, into := "mine/long", "far/long"
				if direction == "from" {
					from, into = into, from
				}
				b.put(from, content)
				place, gate := b.behindAGate(serve)
				b.works()
				gate.CutAfter(one.cutAt)
				item, target := home("mine/long"), to(place, "")
				if direction == "from" {
					item, target = far(place, "long")[0], to("home", "mine")
				}
				id := b.begins(one.kind, target, item)
				until.True(t, "the job to wait for the server", func() bool { return b.jobNow(id).IsAway && gate.Refused() > 2 })
				if now := b.jobNow(id); now.State != jobRunning || now.ProblemCount != 0 || one.cutAt > longFile/2 && now.DoneBytes < longFile/4 {
					t.Errorf("while it waits the job is %+v", now)
				}
				gate.Open()
				told := b.ended(id)
				b.wantDone("after the cut", told, 1)
				if told.IsAway || told.DoneBytes != longFile {
					t.Errorf("the job is %+v", told)
				}
				b.wantSame("after the cut", into, content)
				b.hasNoHalfFile("after the cut")
				if passed := gate.Passed(); passed > one.most {
					t.Errorf("%d bytes went after the cut, want at most %d", passed, one.most)
				}
				if one.kind == jobMove && len(b.left("mine")) != 0 {
					t.Error("the source of the move is still there")
				}
			})
		}
	}
}

func TestAJobThatFailedGoesOnWhereItWas(t *testing.T) {
	t.Parallel()
	for _, isRestarted := range []bool{false, true} {
		for direction, folder := range map[string]string{"to": "far", "from": "mine"} {
			t.Run(direction+map[bool]string{true: " after a restart"}[isRestarted], func(t *testing.T) {
				t.Parallel()
				b := newBench(t)
				b.piece = testPiece
				content := noise(2, longFile)
				b.write("far/", "mine/", "mine/small.txt")
				from := map[string]string{"to": "mine", "from": "far"}[direction]
				b.write(from + "/box/a.txt")
				b.put(from+"/box/long", content)
				place, gate := b.behindAGate(everyServer()["sftp"])
				end := b.works()
				gate.CutAfter(longFile * 3 / 4)
				item, target := home("mine/box"), to(place, "")
				if direction == "from" {
					item, target = far(place, "box")[0], to("home", "mine")
				}
				told := b.ended(b.begins(jobCopy, target, item))
				if told.State != jobFailed || !told.CanRetry || told.IsAway || told.Problems[0].Code != nodelink.CodeExplorerUnreachable {
					t.Fatalf("without the server the job is %+v", told)
				}
				if isRestarted {
					end()
					b.works()
				}
				gate.Open()
				if again := b.triesAgain(told.ID); again.ID != told.ID || again.EndedAt != nil || again.ProblemCount != 0 {
					t.Errorf("the job that begins again is %+v", again)
				}
				told = b.ended(told.ID)
				b.wantDone("tried again", told, 2)
				if told.CanRetry || told.DoneBytes != *told.Bytes {
					t.Errorf("the job is %+v", told)
				}
				b.wantSame("tried again", folder+"/box/long", content)
				b.hasNoHalfFile("tried again")
				if passed := gate.Passed(); passed > longFile/2 {
					t.Errorf("%d of %d bytes went again", passed, longFile)
				}
			})
		}
	}
}

func TestAServerThatRefusesIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.pauses = forLong
	b.write("one/a.txt", "one/b.txt", "far/")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far")))).ID
	var asked atomic.Int64
	b.executor.book.pool = servers.NewPool(func(context.Context, servers.Server) (servers.Session, error) {
		asked.Add(1)
		return nil, servers.ErrLogin
	})
	b.works()
	told := b.ended(b.begins(jobCopy, to(place, ""), home("one")))
	if told.State != jobFailed || told.Problems[0].Code != nodelink.CodeExplorerLogin || asked.Load() != 1 {
		t.Errorf("the server was asked %d times for %+v", asked.Load(), told)
	}
}

func TestAStopWhileTheServerIsAwayLeavesNothingHere(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.piece, b.pauses = testPiece, forLong
	b.write("mine/", "far/")
	b.put("far/long", noise(3, longFile))
	place, gate := b.behindAGate(everyServer()["sftp"])
	b.works()
	gate.CutAfter(longFile / 2)
	id := b.begins(jobCopy, to("home", "mine"), far(place, "long")...)
	until.True(t, "the job to wait for the server", func() bool { return b.jobNow(id).IsAway })
	if _, err := ask[struct{}](b, nodelink.MethodExplorerStop, nodelink.ExplorerJobID{ID: id}); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the half file to go", func() bool { return len(b.left("mine")) == 0 })
	if told := b.jobNow(id); told.State != jobStopped || told.CanRetry || told.IsAway {
		t.Errorf("the job is %+v", told)
	}
}

func TestAHalfFileIsNeverPutTogetherWrongly(t *testing.T) {
	t.Parallel()
	const at = 16 * testPiece
	for name, change := range map[string]func(part []byte) []byte{
		"it is right":           func(part []byte) []byte { return part },
		"more arrived":          func(part []byte) []byte { return append(part, make([]byte, testPiece)...) },
		"its end is other":      func(part []byte) []byte { part[at-1]++; return part },
		"its start is other":    func(part []byte) []byte { part[1]++; return part },
		"it is shorter":         func(part []byte) []byte { return part[:at/2] },
		"it is gone":            func([]byte) []byte { return nil },
		"it is longer than all": func(part []byte) []byte { return append(part, make([]byte, longFile)...) },
	} {
		for way, direction := range map[string][2]string{"on one disk": {"home", "home"}, "from a server": {"far", "home"}, "to a server": {"home", "far"}} {
			t.Run(name+" "+way, func(t *testing.T) {
				t.Parallel()
				b := newBench(t)
				b.piece = testPiece
				content := noise(4, longFile)
				b.write("one/", "two/")
				b.put("one/long", content)
				place := map[string]string{"home": "home", "far": b.keep(b.attic(serverstest.ServeSFTP(t, b.home))).ID}
				b.works()()
				kind := jobCopy
				if way == "to a server" {
					kind = jobMove
				}
				id := b.begins(kind, to(place[direction[1]], "two"), nodelink.ExplorerSpot{PlaceID: place[direction[0]], Path: "one/long"})
				b.wasHalfWay(content, at, change)
				b.works()
				told := b.ended(id)
				b.wantDone(name, told, 1)
				if told.DoneBytes != longFile {
					t.Errorf("the job counted %d bytes", told.DoneBytes)
				}
				b.wantSame(name, "two/long", content)
				b.hasNoHalfFile(name)
			})
		}
	}
}

func (b *bench) wasHalfWay(content []byte, at int64, change func(part []byte) []byte) {
	b.Helper()
	first := b.executor.jobs.next(b.Context())
	first.begin(b.executor.computer, b.executor.book, b.executor.shown)
	into, err := first.openTarget()
	if err != nil {
		b.Fatal(err)
	}
	source, isThere := first.open(first.items[0], false)
	details, err := source.folder.Lstat(source.name)
	if !isThere || err != nil {
		b.Fatal(isThere, err)
	}
	sum, err := sumFrom(nil)
	if err != nil {
		b.Fatal(err)
	}
	_, _ = sum.Write(content[:at])
	if err := first.announcePart(into.At(first.partName())); err != nil {
		b.Fatal(err)
	}
	first.keepUpTo(load{stop: source, details: details, into: into}, at, sum)
	if part := change(bytes.Clone(content[:at])); part != nil {
		if err := os.WriteFile(filepath.Join(b.home, "two", first.partName()), part, 0o600); err != nil {
			b.Fatal(err)
		}
	}
	first.leave()
}

func TestAHalfFileOfAnotherSourceIsNotUsed(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(b *bench, path string){
		"the source is newer": func(b *bench, path string) {
			later := time.Now().Add(time.Hour)
			if err := os.Chtimes(path, later, later); err != nil {
				b.Fatal(err)
			}
		},
		"the source is gone": func(b *bench, path string) {
			if err := os.Remove(path); err != nil {
				b.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.piece = testPiece
			old, now := noise(5, longFile), noise(6, longFile)
			b.write("two/")
			b.put("one/long", old)
			b.works()()
			id := b.begins(jobCopy, to("home", "two"), home("one/long"))
			b.wasHalfWay(old, 8*testPiece, func(part []byte) []byte { return part })
			path := filepath.Join(b.home, "one/long")
			if err := os.Chmod(path, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, now, 0o600); err != nil {
				t.Fatal(err)
			}
			change(b, path)
			b.works()
			b.ended(id)
			b.hasNoHalfFile(name)
			if name == "the source is newer" {
				b.wantSame(name, "two/long", now)
			} else if left := b.left("two"); len(left) != 0 {
				t.Errorf("there is %q", left)
			}
		})
	}
}

func TestAHalfFileGoesWithItsJob(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.piece = testPiece
	b.write("mine/", "far/")
	b.put("far/long", noise(7, longFile))
	place, gate := b.behindAGate(everyServer()["sftp"])
	end := b.works()
	gate.CutAfter(longFile / 2)
	told := b.ended(b.begins(jobCopy, to("home", "mine"), far(place, "long")...))
	if told.State != jobFailed || len(b.left("mine")) != 1 {
		t.Fatalf("the job is %+v, and there is %q", told, b.left("mine"))
	}
	end()
	b.executor.jobs.mutex.Lock()
	old := told.EndedAt.Add(-2 * keptJobs)
	b.executor.jobs.all[told.ID].EndedAt = &old
	b.executor.jobs.save(b.executor.jobs.all[told.ID])
	b.executor.jobs.mutex.Unlock()
	b.works()
	until.True(t, "the half file to go with its job", func() bool { return len(b.left("mine")) == 0 })
}
