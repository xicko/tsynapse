//go:build unix

package explorer

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	mostCuts   = 3
	cutMoments = 6
	shortFile  = 100_000
	fewBytes   = 12_000
)

func TestACutAtAnyMomentIsWaitedFor(t *testing.T) {
	t.Parallel()
	brought, there := noise(20, shortFile), noise(21, shortFile)
	for server, serve := range everyServer() {
		for name, one := range map[string]struct {
			kind, from, to, arrives string
			content                 []byte
		}{
			"copy there":  {jobCopy, "mine/box", "far/other", "far/other/box/long", brought},
			"replace":     {jobCopy, "mine/box", "far", "far/box/long", brought},
			"move here":   {jobMove, "far/box", "mine/other", "mine/other/box/long", there},
			"move there":  {jobMove, "far/box", "far/other", "far/other/box/long", there},
			"unpack here": {jobUnzip, "far/a.zip", "mine", "mine/a/long", there},
			"delete":      {jobDelete, "far/box", "", "", nil},
		} {
			for moment := range cutMoments {
				t.Run(fmt.Sprint(server, " ", name, " ", moment), func(t *testing.T) {
					t.Parallel()
					b := newBench(t)
					b.piece, b.pauses = testPiece/4, forLong
					b.write("far/other/", "mine/other/", "mine/box/deep/b.txt", "far/box/deep/b.txt")
					b.put("mine/box/long", brought)
					b.put("far/box/long", there)
					b.zipped("far/a.zip", inZip{name: "long", content: string(there)})
					place, gate := b.behindAGate(serve)
					b.works()
					spot := func(full string) nodelink.ExplorerSpot {
						if inside, isFar := strings.CutPrefix(full+"/", "far/"); isFar {
							return nodelink.ExplorerSpot{PlaceID: place, Path: strings.TrimSuffix(inside, "/")}
						}
						return home(full)
					}
					most := int64(2 * shortFile)
					if strings.Contains(server, "old") || !strings.Contains(server, "s") || name == "delete" {
						most = fewBytes
					}
					source := rand.New(rand.NewPCG(uint64(moment), uint64(len(server+name))))
					next := func() int64 { return most*int64(moment)/cutMoments + source.Int64N(most/cutMoments) }
					asked := nodelink.ExplorerNewJob{Key: name, Kind: one.kind, WhenThere: thereReplace, Items: []nodelink.ExplorerSpot{spot(one.from)}}
					if one.to != "" {
						target := spot(one.to)
						asked.To = &target
					}
					gate.CutAfter(next())
					started, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked)
					if err != nil {
						t.Fatal(err)
					}
					for cuts := 1; b.waitsOrEnds(started.ID); cuts++ {
						gate.Open()
						if cuts < mostCuts {
							gate.CutAfter(next())
						}
					}
					if told := b.jobNow(started.ID); told.State != jobDone || told.ProblemCount != 0 || told.IsAway {
						t.Errorf("the job is %+v", told)
					}
					if one.arrives != "" {
						b.wantSame(name, one.arrives, one.content)
					}
					if tree := b.tree(); strings.Contains(tree, partStart) || strings.Contains(tree, "(2)") || one.kind != jobCopy && one.kind != jobUnzip && strings.Contains(tree, one.from+"/") {
						t.Errorf("there is %q", tree)
					}
				})
			}
		}
	}
}

func (b *bench) waitsOrEnds(id string) (waits bool) {
	b.Helper()
	until.True(b.T, "the job to wait or to end", func() bool {
		now := b.jobNow(id)
		waits = now.IsAway
		return waits || now.EndedAt != nil
	})
	return waits
}

func TestAnUploadThatIsAlwaysCutEndsAtLast(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		patience time.Duration
		sent     int64
		goesOn   bool
	}{"for a short time": {time.Hour, 5, true}, "for a long time": {0, 5, false}} {
		b := newBench(t)
		b.pauses = pauses{first: time.Nanosecond, longest: time.Nanosecond, server: time.Hour, computer: time.Hour}
		b.write("mine/a.txt", "to/")
		b.works()()
		b.begins(jobCopy, to("home", "to"), home("mine/a.txt"))
		w := b.executor.jobs.next(b.Context())
		var so progress
		for tries := range 2 * mostTries {
			if tries == mostTries {
				w.jobs.pauses.server = test.patience
				so.since = so.since.Add(-time.Minute)
			}
			goesOn := w.sendsAgain(&so, test.sent, servers.ErrUnreachable)
			if tries < mostTries && !goesOn || tries == mostTries && goesOn != test.goesOn {
				t.Errorf("%s: after try %d it goes on: %v", name, tries, goesOn)
			}
			if tries > 0 && goesOn && !w.job.isAway {
				t.Errorf("%s: after try %d nobody hears of it", name, tries)
			}
			if w.isBack(); w.job.isAway {
				t.Errorf("%s: a server that answers is still away", name)
			}
		}
		if w.sendsAgain(&so, 0, servers.ErrLogin) {
			t.Errorf("%s: a wrong password is tried again", name)
		}
		w.leave()
	}
}

type deaf struct {
	servers.Session

	hears string
}

func (d deaf) Look(full string) (fs.FileInfo, error) {
	if path.Base(full) == d.hears {
		return nil, nil
	}
	return nil, servers.ErrUnreachable
}

func TestAFolderIsNotOpenBecauseNobodyAnswers(t *testing.T) {
	t.Parallel()
	far := remote{Session: deaf{}}
	for name, err := range map[string]error{"of ours": far.refuseOwn("/home/ada"), "that is kept": far.refuseKept("/home/ada", []string{"/home/ada/kept"})} {
		if !isCut(err) {
			t.Errorf("a folder %s: %v", name, err)
		}
	}
	far = remote{Session: deaf{hears: settingsOfOurs[0]}}
	if err := far.refuseOwn("/home/ada"); !errors.Is(err, errOwnFolder) {
		t.Errorf("a folder with the settings: %v", err)
	}
}

func TestALostDataConnectionIsWaitedFor(t *testing.T) {
	t.Parallel()
	const dataConnections = 12
	for name, one := range map[string]struct{ from, into string }{"there": {"mine", "far"}, "here": {"far", "mine"}} {
		for kept := range int64(dataConnections) {
			t.Run(fmt.Sprint(name, " ", kept), func(t *testing.T) {
				t.Parallel()
				b := newBench(t)
				b.piece, b.pauses = testPiece, forLong
				b.write("far/", "mine/", one.from+"/box/deep/b.txt")
				content := noise(22, shortFile)
				b.put(one.from+"/box/long", content)
				shown := serverstest.ServeFTP(t, b.home+"/far", kept%2 == 0, false)
				place := b.keep(b.other(servers.FTP, shown.Host, shown.Port, "", shown.Fingerprint)).ID
				b.works()
				item, target := home("mine/box"), to(place, "")
				if one.from == "far" {
					item, target = far(place, "box")[0], to("home", "mine")
				}
				shown.LoseDataAfter(kept)
				b.wantDone(name, b.ended(b.begins(jobMove, target, item)), 2)
				b.wantSame(name, one.into+"/box/long", content)
				if tree := b.tree(); strings.Contains(tree, partStart) || strings.Contains(tree, one.from+"/box") {
					t.Errorf("there is %q", tree)
				}
			})
		}
	}
}
