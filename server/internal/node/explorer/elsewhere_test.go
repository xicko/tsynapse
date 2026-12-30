//go:build unix

package explorer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	attic  = "n1"
	cellar = "n2"
)

type atHome struct{}

func (atHome) Resolve(context.Context, string) (identity.Caller, error) {
	return identity.Caller{DeviceID: attic}, nil
}

func (atHome) HasAddress(context.Context, netip.Addr) (bool, error) { return true, nil }

type parcel struct {
	content chan []byte
}

type pair struct {
	*testing.T

	from *bench
	into *bench

	isNear   atomic.Bool
	isAway   atomic.Bool
	pieces   atomic.Int64
	straight atomic.Int64
	refuses  func(visit nodelink.ExplorerVisit) error

	mutex   sync.Mutex
	parcels map[string]parcel
}

func newPair(t *testing.T) *pair {
	t.Helper()
	p := &pair{T: t, from: newBench(t), into: newBench(t), parcels: map[string]parcel{}, refuses: func(nodelink.ExplorerVisit) error { return nil }}
	var hub node.Caller = p
	p.from.executor.hub.Store(&hub)
	p.from.executor.sender = newSender(p.toHub, p.from.executor.logger)
	p.into.executor.sender = newSender(p.toHub, p.into.executor.logger)
	p.from.executor.reach = p.reach
	p.into.executor.doorway = p.into.executor.newDoorway(atHome{})
	return p
}

func (p *pair) toHub(ctx context.Context, call node.Call) (*http.Response, error) {
	p.mutex.Lock()
	one, isKnown := p.parcels[path.Base(call.Path)]
	p.mutex.Unlock()
	if !isKnown {
		return nil, errors.New("no such ticket")
	}
	answer := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}
	if call.Method == http.MethodPost {
		content, err := io.ReadAll(call.Body)
		one.content <- content
		return answer, err
	}
	select {
	case content := <-one.content:
		answer.Body = io.NopCloser(bytes.NewReader(content))
		return answer, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *pair) reach(address, _ string) (post, error) {
	return func(ctx context.Context, call node.Call) (*http.Response, error) {
		if p.isAway.Load() {
			return nil, errors.New("connection refused")
		}
		request, err := http.NewRequestWithContext(ctx, call.Method, address+"/api/v1"+call.Path, call.Body)
		if err != nil {
			return nil, err
		}
		request.Header, request.ContentLength = call.Header, call.Length
		p.straight.Add(1)
		return (&http.Client{Timeout: time.Minute}).Do(request)
	}, nil
}

func (p *pair) Call(ctx context.Context, _ string, parameters, result any) error {
	if p.isAway.Load() {
		return nodelink.ErrDisconnected
	}
	answer, err := p.answer(ctx, parameters)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(answer)
	if err != nil || result == nil {
		return err
	}
	return json.Unmarshal(encoded, result)
}

func (p *pair) answer(ctx context.Context, parameters any) (any, error) {
	switch asked := parameters.(type) {
	case nodelink.ExplorerMeet:
		if !p.isNear.Load() {
			return nil, errSilentThere
		}
		opened, err := p.asks(ctx, nodelink.MethodExplorerDoor, nodelink.ExplorerDoor{Guest: asked.Guest, SenderID: attic, Address: netip.MustParseAddr("127.0.0.1")})
		if err != nil {
			return nil, err
		}
		door, _ := opened.(nodelink.ExplorerOpenDoor)
		return nodelink.ExplorerMet{ComputerURL: fmt.Sprintf("http://127.0.0.1:%d", door.Port), SenderKey: door.SenderKey, ReceiverKey: door.ReceiverKey}, nil
	case nodelink.ExplorerRelay:
		p.mutex.Lock()
		defer p.mutex.Unlock()
		ticket := fmt.Sprint("ticket", len(p.parcels))
		p.parcels[ticket] = parcel{content: make(chan []byte, 1)}
		p.pieces.Add(1)
		return nodelink.ExplorerTicket{Ticket: ticket}, nil
	case nodelink.ExplorerThere:
		if err := p.refuses(asked.Visit); err != nil {
			return nil, err
		}
		asked.Visit.SenderID = attic
		return p.asks(ctx, nodelink.MethodExplorerVisit, asked.Visit)
	default:
		return struct{}{}, nil
	}
}

func (p *pair) asks(ctx context.Context, method string, asked any) (any, error) {
	body, err := json.Marshal(asked)
	if err != nil {
		return nil, err
	}
	return p.into.executor.Handlers(nil)[method](ctx, body, nil)
}

func (p *pair) sends(kind string, paths ...string) nodelink.ExplorerJob {
	p.Helper()
	key := fmt.Sprint(kind, paths)
	guest, err := ask[nodelink.ExplorerGuest](p.into, nodelink.MethodExplorerAdmit, nodelink.ExplorerAdmit{SenderID: attic, Key: key, To: home("Backup")})
	if err != nil {
		p.Fatal(err)
	}
	to := home("Backup")
	asked := nodelink.ExplorerSending{ExplorerNewJob: nodelink.ExplorerNewJob{Key: key, Kind: kind, To: &to, WhenThere: thereAsk}, Host: nodelink.ExplorerHost{DeviceID: cellar, Guest: guest}}
	for _, one := range paths {
		asked.Items = append(asked.Items, home(one))
	}
	told, err := ask[nodelink.ExplorerJob](p.from, nodelink.MethodExplorerSend, asked)
	if err != nil {
		p.Fatal(err)
	}
	return told
}

func (p *pair) fill(name string, size int) []byte {
	p.Helper()
	content := bytes.Repeat([]byte("0123456789abcde\n"), size/16+1)[:size]
	if err := os.WriteFile(filepath.Join(p.from.home, name), content, 0o640); err != nil {
		p.Fatal(err)
	}
	return content
}

func (p *pair) wantNoGuest(what string) {
	p.Helper()
	until.True(p.T, what+": no permit is left", func() bool { return len(p.into.executor.guests.list()) == 0 })
}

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
