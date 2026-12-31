//go:build unix

package explorer

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestFilesTravelToAnotherComputer(t *testing.T) {
	t.Parallel()
	for name, isNear := range map[string]bool{"straight": true, "through the hub": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newPair(t)
			p.isNear.Store(isNear)
			p.from.works()
			p.from.write("Photos/a.txt", "Photos/deep/b.txt", "Photos/empty/", "c.txt")
			large := p.fill("Photos/large.bin", 2*nodelink.LargestExplorerPiece+7)
			p.fill("Photos/nothing", 0)
			old := time.Date(2020, 5, 17, 8, 30, 0, 0, time.UTC)
			for _, one := range []string{"Photos/a.txt", "Photos/deep"} {
				if err := os.Chtimes(filepath.Join(p.from.home, one), old, old); err != nil {
					t.Fatal(err)
				}
			}
			p.into.write("Backup/")
			told := p.from.ended(p.sends(jobCopy, "Photos", "c.txt").ID)
			p.from.wantDone("the copy", told, 5)
			if told.ToDeviceID != cellar || told.CanUndo || *told.Bytes != told.DoneBytes {
				t.Errorf("the job is %+v", told)
			}
			p.into.wantTree("the copy", "Backup", "Photos/", "Photos/a.txt", "Photos/deep/", "Photos/deep/b.txt", "Photos/empty/", "Photos/large.bin", "Photos/nothing", "c.txt")
			p.into.wantContent("the copy", map[string]string{"Backup/Photos/a.txt": "Photos/a.txt", "Backup/Photos/large.bin": string(large), "Backup/Photos/nothing": ""})
			for _, one := range []string{"Photos/a.txt", "Photos/deep"} {
				if details, err := os.Stat(filepath.Join(p.into.home, "Backup", one)); err != nil || !details.ModTime().Equal(old) {
					t.Errorf("%s is of %v, %v", one, details, err)
				}
			}
			if hasStraight, hasPieces := p.straight.Load() > 0, p.pieces.Load() > 0; hasStraight != isNear || hasPieces == isNear {
				t.Errorf("%d requests went straight, %d pieces through the hub", p.straight.Load(), p.pieces.Load())
			}
			p.wantNoGuest(name)
		})
	}
}

func TestFilesOfAnArchiveTravelToAnotherComputer(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.from.works()
	p.from.zipped("Trip.zip", inZip{name: "deep/a.txt", content: "a"}, inZip{name: "../out.txt", content: "evil"}, inZip{name: "b.txt", content: "b"}, inZip{name: "c.txt", content: "c"})
	p.from.gzipped("old.tar.gz", "x/1.txt", "x/2.txt")
	p.into.write("Backup/")
	p.from.wantDone("the copy", p.from.ended(p.sends(jobCopy, "Trip.zip/deep", "Trip.zip/b.txt", "old.tar.gz/x").ID), 4)
	p.into.wantTree("the copy", "Backup", "b.txt", "deep/", "deep/a.txt", "x/", "x/1.txt", "x/2.txt")
	p.into.wantContent("the copy", map[string]string{"Backup/deep/a.txt": "a", "Backup/x/2.txt": "content of x/2.txt"})
}

func TestASmallFileIsOneQuestion(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.from.works()
	p.from.write("Photos/a.txt", "Photos/b.txt", "c.txt")
	p.into.write("Backup/")
	p.from.wantDone("the copy", p.from.ended(p.sends(jobCopy, "Photos", "c.txt").ID), 3)
	p.wantNoGuest("the copy")
	wanted := "look, look Photos, make Photos, look Photos, put Photos/a.txt, put Photos/b.txt, dress Photos, look c.txt, put c.txt, leave"
	inOtherOrder := strings.Replace(wanted, "put Photos/a.txt, put Photos/b.txt", "put Photos/b.txt, put Photos/a.txt", 1)
	if told := p.visited(); told != wanted && told != inOtherOrder {
		t.Errorf("asked %s\nwanted %s", told, wanted)
	}
	p.into.wantTree("the copy", "Backup", "Photos/", "Photos/a.txt", "Photos/b.txt", "c.txt")
}

func TestNamesThatDifferOnlyInCaseAreAskedInANewFolder(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.from.works()
	p.from.write("Photos/A.txt", "Photos/a.txt")
	if len(p.from.left("Photos")) == 1 {
		t.Skip("this disk makes no difference between A.txt and a.txt")
	}
	p.into.write("Backup/")
	p.from.wantDone("the copy", p.from.ended(p.sends(jobCopy, "Photos").ID), 2)
	told := p.visited()
	if !strings.Contains(told, "look Photos/a.txt, put Photos/a.txt") && !strings.Contains(told, "look Photos/A.txt, put Photos/A.txt") {
		t.Errorf("the second name was not asked for: %s", told)
	}
}

func TestWhatLostItsAnswerArrivesOnce(t *testing.T) {
	t.Parallel()
	for way, isNear := range map[string]bool{"through the hub": false, "straight": true} {
		for name, size := range map[string]int{"in one question": 100, "in pieces": nodelink.LargestExplorerPiece + 7} {
			for _, kind := range []string{jobCopy, jobMove} {
				t.Run(kind+" "+name+" "+way, func(t *testing.T) {
					t.Parallel()
					p := newPair(t)
					p.isNear.Store(isNear)
					p.from.works()
					p.from.write("Photos/")
					sent, replacing := p.fill("Photos/a.bin", size), p.fill("b.bin", size)
					p.into.write("Backup/b.bin")
					var mutex sync.Mutex
					lost := map[string]bool{}
					p.loses = func(visit nodelink.ExplorerVisit) bool {
						mutex.Lock()
						defer mutex.Unlock()
						asked := visit.Do + " " + visit.Name
						if visit.Name == "" || visit.Do == nodelink.VisitLook || lost[asked] {
							return false
						}
						lost[asked] = true
						return true
					}
					made := p.sends(kind, "Photos", "b.bin")
					p.from.asks(made.ID)
					p.from.reply(made.ID, thereReplace, false)
					p.from.wantDone("the job", p.from.ended(made.ID), 2)
					if len(lost) < 3 || isNear != (p.straight.Load() > 0) {
						t.Errorf("lost the answers of %v, %d of them asked straight", lost, p.straight.Load())
					}
					p.into.wantTree("the target", "Backup", "Photos/", "Photos/a.bin", "b.bin")
					p.into.wantContent("the target", map[string]string{"Backup/Photos/a.bin": string(sent), "Backup/b.bin": string(replacing)})
					if left := p.from.left(""); kind == jobMove && len(left) > 0 {
						t.Errorf("%v is on both computers", left)
					}
				})
			}
		}
	}
}

func TestANameThatSomebodyTookMeanwhileIsNotOurs(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.from.works()
	p.from.write("a.txt")
	p.into.write("Backup/")
	var hasLost atomic.Bool
	p.refuses = func(visit nodelink.ExplorerVisit) error {
		if visit.Name == "a.txt" && visit.Do != nodelink.VisitLook && hasLost.CompareAndSwap(false, true) {
			p.into.write("Backup/a.txt")
			return errSilentThere
		}
		return nil
	}
	told := p.from.ended(p.sends(jobMove, "a.txt").ID)
	if told.State != jobFailed || told.ProblemCount != 1 || told.Problems[0].Code != nodelink.CodeExplorerExists {
		t.Errorf("the job is %+v", told)
	}
	p.from.wantContent("the source", map[string]string{"a.txt": "a.txt"})
	p.into.wantTree("the target", "Backup", "a.txt")
	p.into.wantContent("the target", map[string]string{"Backup/a.txt": "Backup/a.txt"})
}

func TestAJobWaitsOneDayForAnotherComputer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		known, err := openJobs(b.state, b.executor.logger)
		if err != nil {
			t.Fatal(err)
		}
		known.pauses = usualPauses
		at := &worker{ctx: t.Context(), jobs: known, job: &job{record: record{ID: "job"}}}
		there := elsewhere{ctx: t.Context(), worker: at, way: &way{hub: func() node.Caller { return nil }}, base: "/home", seen: &lastSeen{fresh: map[string]map[string]bool{}}}
		began := time.Now()
		for range 3 {
			if err := there.Remove(at.partName(), false); !errors.Is(err, errSilentThere) {
				t.Errorf("a computer that is away answers %v", err)
			}
		}
		if took := time.Since(began); took < usualPauses.computer || took > usualPauses.computer+2*usualPauses.longest {
			t.Errorf("the job waited %v, want %v", took, usualPauses.computer)
		}
	})
}

func TestATakenNameOnAnotherComputerIsAsked(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.from.works()
	p.from.write("a.txt", "b.txt", "Photos/c.txt")
	p.into.write("Backup/a.txt", "Backup/b.txt", "Backup/Photos/c.txt", "Backup/Photos/other.txt")
	made := p.sends(jobCopy, "a.txt", "b.txt", "Photos")
	question := p.from.asks(made.ID)
	if question.Name != "a.txt" || question.There.Kind != kindFile || *question.There.SizeBytes != int64(len("Backup/a.txt")) {
		t.Errorf("the question is %+v", question)
	}
	p.from.reply(made.ID, thereBoth, false)
	until.True(t, "the next question", func() bool {
		now := p.from.jobNow(made.ID)
		return now.Question != nil && now.Question.Name == "b.txt"
	})
	p.from.reply(made.ID, thereReplace, true)
	p.from.wantDone("the copy", p.from.ended(made.ID), 3)
	p.into.wantContent("the copy", map[string]string{
		"Backup/a.txt": "Backup/a.txt", "Backup/a (2).txt": "a.txt", "Backup/b.txt": "b.txt", "Backup/Photos/c.txt": "Photos/c.txt", "Backup/Photos/other.txt": "Backup/Photos/other.txt",
	})
}

func TestACopyWaitsForAnotherComputerThatIsAway(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.from.works()
	content := p.fill("large.bin", 3*nodelink.LargestExplorerPiece)
	p.into.write("Backup/")
	var left atomic.Bool
	p.refuses = func(visit nodelink.ExplorerVisit) error {
		if visit.Do == nodelink.VisitPut && visit.Offset > 0 && left.CompareAndSwap(false, true) {
			p.isAway.Store(true)
			return nodelink.ErrDisconnected
		}
		return nil
	}
	made := p.sends(jobCopy, "large.bin")
	until.True(t, "the job to wait", func() bool { return p.from.jobNow(made.ID).IsAway })
	until.True(t, "a job that waits long to let this computer sleep", func() bool { return !p.from.executor.jobs.isBusy() })
	p.into.reopen()
	p.isAway.Store(false)
	told := p.from.ended(made.ID)
	p.from.wantDone("the copy", told, 1)
	if told.IsAway || told.DoneBytes != int64(len(content)) {
		t.Errorf("the job is %+v", told)
	}
	p.into.wantContent("the copy", map[string]string{"Backup/large.bin": string(content)})
	p.into.wantTree("the copy", "Backup", "large.bin")
}

func TestACopyToAComputerThatStayedAwayIsTriedAgain(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.from.pauses = pauses{first: time.Millisecond, longest: time.Millisecond, server: time.Hour, computer: 20 * time.Millisecond}
	p.from.works()
	p.from.write("a.txt", "b.txt")
	p.into.write("Backup/")
	p.refuses = func(visit nodelink.ExplorerVisit) error {
		if visit.Do == nodelink.VisitPut && len(p.into.left("Backup")) == 1 {
			p.isAway.Store(true)
			return errSilentThere
		}
		return nil
	}
	told := p.from.ended(p.sends(jobCopy, "a.txt", "b.txt").ID)
	if told.State != jobFailed || !told.CanRetry || told.IsAway || told.Problems[0].Code != nodelink.CodeExplorerUnreachable {
		t.Fatalf("the job is %+v", told)
	}
	p.refuses = func(nodelink.ExplorerVisit) error { return nil }
	p.isAway.Store(false)
	p.from.triesAgain(told.ID)
	p.from.wantDone("the second try", p.from.ended(told.ID), 2)
	p.into.wantTree("the second try", "Backup", "a.txt", "b.txt")
	p.wantNoGuest("the second try")
}

func TestACopyToAnotherComputerGoesOnAfterARestart(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	end := p.from.works()
	content := p.fill("b.bin", 2*nodelink.LargestExplorerPiece)
	p.from.write("a.txt", "c.txt")
	p.into.write("Backup/")
	reached := make(chan struct{})
	var isStuck atomic.Bool
	isStuck.Store(true)
	p.refuses = func(visit nodelink.ExplorerVisit) error {
		if visit.Do == nodelink.VisitPut && visit.Offset > 0 && isStuck.Load() {
			select {
			case reached <- struct{}{}:
			default:
			}
			return errSilentThere
		}
		return nil
	}
	made := p.sends(jobCopy, "a.txt", "b.bin", "c.txt")
	until.Received(t, reached)
	end()
	p.into.wantTree("after a tidy end", "Backup", "a.txt")
	p.into.write("Backup/" + partStart + made.ID + partEnd)
	p.into.reopen()
	isStuck.Store(false)
	p.from.works()
	p.from.wantDone("the copy", p.from.ended(made.ID), 3)
	p.into.wantTree("the copy", "Backup", "a.txt", "b.bin", "c.txt")
	p.into.wantContent("the copy", map[string]string{"Backup/b.bin": string(content)})
	p.wantNoGuest("the copy")
}

func TestAStoppedCopyLeavesNoHalfFileOnAnotherComputer(t *testing.T) {
	t.Parallel()
	for name, isGone := range map[string]bool{"that answers": false, "that is away": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newPair(t)
			p.from.works()
			p.fill("b.bin", 2*nodelink.LargestExplorerPiece)
			p.into.write("Backup/")
			reached := make(chan struct{}, 8)
			p.refuses = func(visit nodelink.ExplorerVisit) error {
				if visit.Do == nodelink.VisitPut && visit.Offset > 0 {
					p.isAway.Store(isGone)
					reached <- struct{}{}
					return errSilentThere
				}
				return nil
			}
			made := p.sends(jobCopy, "b.bin")
			until.Received(t, reached)
			if _, err := ask[struct{}](p.from, nodelink.MethodExplorerStop, nodelink.ExplorerJobID{ID: made.ID}); err != nil {
				t.Fatal(err)
			}
			if isGone {
				until.True(t, "the job to end", func() bool { return !p.from.executor.jobs.isBusy() })
				for _, one := range p.into.executor.guests.list() {
					one.UsedAt = one.UsedAt.Add(-halvesLast)
				}
				p.into.executor.tidyGuests(t.Context())
			} else {
				p.wantNoGuest("the stop")
			}
			p.into.wantTree("the stop", "Backup")
			if state := p.from.ended(made.ID).State; state != jobStopped {
				t.Errorf("the job is %s", state)
			}
		})
	}
}

func TestFilesTravelToAnOlderComputer(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{jobCopy, jobMove} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			p := newPair(t)
			p.isOlder.Store(true)
			p.from.works()
			p.from.write("Photos/a.txt", "Photos/deep/b.txt", "c.txt")
			large := p.fill("Photos/large.bin", nodelink.LargestExplorerPiece+7)
			p.fill("Photos/nothing", 0)
			p.into.write("Backup/")
			p.from.wantDone(kind, p.from.ended(p.sends(kind, "Photos", "c.txt").ID), 5)
			p.into.wantTree(kind, "Backup", "Photos/", "Photos/a.txt", "Photos/deep/", "Photos/deep/b.txt", "Photos/large.bin", "Photos/nothing", "c.txt")
			p.into.wantContent(kind, map[string]string{"Backup/Photos/a.txt": "Photos/a.txt", "Backup/Photos/large.bin": string(large), "Backup/Photos/nothing": ""})
			p.wantNoGuest(kind)
		})
	}
}

func TestAMoveToAnotherComputerTakesOnlyWhatArrived(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.isNear.Store(true)
	p.from.works()
	p.from.write("Photos/a.txt", "Photos/deep/b.txt", "Photos/.config/tsynapse/", "Photos/Code/node.env", "Photos/Code/c.txt")
	p.from.link("a.txt", "Photos/link")
	p.into.write("Backup/")
	told := p.from.ended(p.sends(jobMove, "Photos").ID)
	if told.State != jobDone || told.DoneFiles != 2 || told.ProblemCount != 2 {
		t.Errorf("the job is %+v", told)
	}
	p.from.wantTree("the source", "Photos", "Code/", "Code/c.txt", "Code/node.env", "link")
	p.into.wantTree("the target", "Backup", "Photos/", "Photos/.config/", "Photos/.config/tsynapse/", "Photos/a.txt", "Photos/deep/", "Photos/deep/b.txt")
}

func TestAGuestStaysInItsFolder(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.into.write("Backup/deep/", "secret.txt", "Backup/Code/hub.env", ".config/tsynapse/key")
	p.into.link("..", "Backup/out")
	admit := func(to nodelink.ExplorerSpot) (nodelink.ExplorerGuest, error) {
		return ask[nodelink.ExplorerGuest](p.into, nodelink.MethodExplorerAdmit, nodelink.ExplorerAdmit{SenderID: attic, Key: to.PlaceID + to.Path, To: to})
	}
	known, err := admit(home("Backup"))
	if err != nil {
		t.Fatal(err)
	}
	visit := func(senderID string, asked nodelink.ExplorerVisit) error {
		asked.Guest, asked.SenderID = known.ID, senderID
		_, err := ask[nodelink.ExplorerSeen](p.into, nodelink.MethodExplorerVisit, asked)
		return err
	}
	if err := visit(attic, nodelink.ExplorerVisit{Do: nodelink.VisitMake, Folder: "deep", Name: "new"}); err != nil {
		t.Errorf("a folder inside is refused: %v", err)
	}
	for what, asked := range map[string]nodelink.ExplorerVisit{
		"above":                {Do: nodelink.VisitLook, Folder: "..", Name: "secret.txt"},
		"a name that leads up": {Do: nodelink.VisitLook, Name: "../secret.txt"},
		"a link that leads up": {Do: nodelink.VisitLook, Folder: "out", Name: "secret.txt"},
		"a closed folder":      {Do: nodelink.VisitMake, Folder: "Code", Name: "new"},
		"a name of ours":       {Do: nodelink.VisitMake, Name: "node.env"},
		"an unknown wish":      {Do: "list"},
		"a piece from nowhere": {Do: nodelink.VisitPut, Offset: 5, IsEnd: true},
	} {
		if err := visit(attic, asked); err == nil {
			t.Errorf("%s is allowed", what)
		}
	}
	p.into.wantRefused("another computer", visit("n9", nodelink.ExplorerVisit{Do: nodelink.VisitLook}), nodelink.CodeExplorerGone)
	for path, code := range map[string]nodelink.Code{".config/tsynapse": nodelink.CodeExplorerDenied, "Backup/Code": nodelink.CodeExplorerDenied, "gone": nodelink.CodeExplorerMissing, "secret.txt": nodelink.CodeExplorerUnsupported} {
		_, err := admit(home(path))
		p.into.wantRefused(path, err, code)
	}
	_, err = admit(*to("server:a", ""))
	p.into.wantRefused("a server", err, nodelink.CodeExplorerUnsupported)
	p.into.wantTree("the folder", "Backup", "deep/", "deep/new/", "Code/", "Code/hub.env", "out")
	p.into.executor.sendGuestsAway()
	p.into.wantRefused("after it was turned off", visit(attic, nodelink.ExplorerVisit{Do: nodelink.VisitLook}), nodelink.CodeExplorerGone)
}

func TestANewerVisitTakesOverFromAStuckOne(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.into.write("Stuck/")
	known, err := ask[nodelink.ExplorerGuest](p.into, nodelink.MethodExplorerAdmit, nodelink.ExplorerAdmit{SenderID: attic, Key: "key", To: home("Stuck")})
	if err != nil {
		t.Fatal(err)
	}
	visit := func(asked nodelink.ExplorerVisit, content delivered) error {
		asked.Guest, asked.SenderID = known.ID, attic
		_, err := p.into.executor.visit(t.Context(), asked, content)
		return err
	}
	stuck, ended := make(chan struct{}), make(chan error, 1)
	go func() {
		ended <- visit(nodelink.ExplorerVisit{Number: 7, Do: nodelink.VisitPut, Name: "a.txt", Length: 5, IsEnd: true}, func(ctx context.Context) (io.ReadCloser, error) {
			close(stuck)
			<-ctx.Done()
			return nil, ctx.Err()
		})
	}()
	until.Received(t, stuck)
	if err := visit(nodelink.ExplorerVisit{Number: 8, Do: nodelink.VisitPut, Name: "a.txt", IsEnd: true}, nil); err != nil {
		t.Errorf("the newer visit: %v", err)
	}
	if err := <-ended; err == nil {
		t.Error("the stuck visit went well")
	}
	p.into.wantRefused("a visit that comes late", visit(nodelink.ExplorerVisit{Number: 7, Do: nodelink.VisitPut, Name: "late.txt", IsEnd: true}, nil), nodelink.CodeExplorerStale)
	if err := visit(nodelink.ExplorerVisit{Number: 1, Do: nodelink.VisitLook}, nil); err != nil {
		t.Errorf("the first look after a restart: %v", err)
	}
	if err := visit(nodelink.ExplorerVisit{Number: 2, Do: nodelink.VisitMake, Name: "new"}, nil); err != nil {
		t.Errorf("the work after a restart: %v", err)
	}
	p.into.wantTree("the folder", "Stuck", "a.txt", "new/")
}

func TestTheDoorTakesOnlyWhoWasIntroduced(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.into.write("Backup/")
	known, err := ask[nodelink.ExplorerGuest](p.into, nodelink.MethodExplorerAdmit, nodelink.ExplorerAdmit{SenderID: attic, Key: "key", To: home("Backup")})
	if err != nil {
		t.Fatal(err)
	}
	p.isNear.Store(true)
	told, err := p.answer(t.Context(), nodelink.ExplorerMeet{Guest: known.ID})
	if err != nil {
		t.Fatal(err)
	}
	met, _ := told.(nodelink.ExplorerMet)
	send, err := p.reach(met.ComputerURL, cellar)
	if err != nil {
		t.Fatal(err)
	}
	look := nodelink.ExplorerVisit{Do: nodelink.VisitLook}
	if seen, err := (&near{send: send, key: met.SenderKey, proof: met.ReceiverKey}).ask(t.Context(), look, nil); err != nil || seen.Mode == 0 {
		t.Errorf("the door answers %+v, %v", seen, err)
	}
	for what, one := range map[string]near{"another key": {key: "guessed", proof: met.ReceiverKey}, "another computer": {key: met.SenderKey, proof: "guessed"}} {
		one.send = send
		if _, err := one.ask(t.Context(), look, nil); !errors.Is(err, errSilentThere) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

func TestAnotherComputerThatIsFullEndsTheJob(t *testing.T) {
	t.Parallel()
	p := newPair(t)
	p.from.works()
	p.from.write("a.txt", "b.txt")
	p.into.write("Backup/")
	p.refuses = func(visit nodelink.ExplorerVisit) error {
		if visit.Do == nodelink.VisitPut {
			return errFullAcross
		}
		return nil
	}
	told := p.from.ended(p.sends(jobCopy, "a.txt", "b.txt").ID)
	reasons := []string{}
	for _, problem := range told.Problems {
		reasons = append(reasons, problem.Reason)
	}
	if told.State != jobFailed || !slices.Equal(reasons, []string{errFullAcross.Message}) {
		t.Errorf("the job is %+v", told)
	}
	p.into.wantTree("the copy", "Backup")
}
