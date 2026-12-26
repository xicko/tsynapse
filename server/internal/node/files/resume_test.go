package files

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type limitedHub struct {
	*fakeHub
	sends map[string]int64
}

func (l *limitedHub) FileContent(ctx context.Context, id string, offset int64) (*http.Response, error) {
	response, err := l.fakeHub.FileContent(ctx, id, offset)
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if rest := l.sends[id] - offset; err == nil && rest > 0 {
		response.Body = silentBody{first: io.LimitReader(response.Body, rest), closed: ctx.Done()}
	}
	return response, err
}

func (h *harness) collectUntil(hub *fakeHub, sends map[string]int64) {
	h.t.Helper()
	collected := h.deliveriesFrom(hub)
	collected.content = &limitedHub{fakeHub: hub, sends: sends}
	ctx, lose := context.WithTimeout(h.t.Context(), time.Second)
	defer lose()
	collected.collectAll(ctx, hub)
}

func (h *harness) wantAsked(hub *fakeHub, want ...int64) {
	h.t.Helper()
	if !slices.Equal(hub.offsets, want) {
		h.t.Fatalf("asked for %v, want %v", hub.offsets, want)
	}
}

func TestADeliveryContinuesAfterARestart(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		h.collectUntil(hub, map[string]int64{"f1": 60})
		h.wantAside(1)
		h.stop()

		again := h.startAgain()
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)
		again.wantAsked(hub, 0, 60)
		again.wantNames("a.txt")
		again.wantContent("a.txt", content)
		again.wantSettled()
	})
}

func TestSeveralFilesContinueAfterARestart(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		reached := map[string]int64{"f1": 10, "f2": 20, "f3": 30}
		contents := map[string][]byte{"f1": pattern(100, 1), "f2": pattern(80, 2), "f3": pattern(50, 3)}
		for _, id := range []string{"f1", "f2", "f3"} {
			hub.store(id, id+".txt", contents[id])
			h.collectUntil(hub, reached)
		}
		h.wantAside(3)
		h.stop()

		again := h.startAgain()
		again.wantAside(3)
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)
		again.wantAsked(hub, 0, 0, 0, 30, 20, 10)
		for id, content := range contents {
			again.wantContent(id+".txt", content)
		}
		again.wantSettled()
	})
}

func TestADeliveryContinuesAtTheLastFlushAfterACrash(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		h.folder.flushEvery = 40
		wanted := transferOf(hub.waiting[0])
		crashed, err := h.ledger.take(t.Context(), wanted)
		if err != nil {
			t.Fatal(err)
		}
		for _, piece := range [][]byte{content[:40], content[40:70]} {
			if _, err := crashed.Write(piece); err != nil {
				t.Fatal(err)
			}
		}

		again := h.startAgain()
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)
		again.wantAsked(hub, 40)
		again.wantContent("a.txt", content)
	})
}

func TestAPartWithoutAStateIsRemovedAfterACrash(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		crashed, err := h.ledger.take(t.Context(), transferOf(hub.waiting[0]))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := crashed.Write(content[:70]); err != nil {
			t.Fatal(err)
		}

		again := h.startAgain()
		again.wantSettled()
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)
		again.wantAsked(hub, 0)
		again.wantContent("a.txt", content)
	})
}

func TestALeftoverIsUsedOnlyIfItIsWhole(t *testing.T) {
	for name, test := range map[string]struct {
		change func(t *testing.T, h *harness)
		asked  []int64
	}{
		"edited": {func(t *testing.T, h *harness) {
			edit(t, filepath.Join(h.directory, h.parts()[0]), pattern(60, 9))
		}, []int64{0, 0}},
		"touched": {func(t *testing.T, h *harness) {
			edit(t, filepath.Join(h.directory, h.parts()[0]), pattern(60, 1))
		}, []int64{0, 60}},
		"longer": {func(t *testing.T, h *harness) {
			write(t, filepath.Join(h.directory, h.parts()[0]), string(append(pattern(60, 1), "more"...)))
		}, []int64{0, 60}},
		"shorter": {func(t *testing.T, h *harness) {
			write(t, filepath.Join(h.directory, h.parts()[0]), string(pattern(59, 1)))
		}, []int64{0, 0}},
		"gone": {func(t *testing.T, h *harness) {
			remove(t, filepath.Join(h.directory, h.parts()[0]))
		}, []int64{0, 0}},
		"replaced by a link": {func(t *testing.T, h *harness) {
			part := filepath.Join(h.directory, h.parts()[0])
			remove(t, part)
			write(t, filepath.Join(h.directory, "mine.txt"), string(pattern(60, 1)))
			link(t, "mine.txt", part)
		}, []int64{0, 0}},
		"without a readable state": {func(t *testing.T, h *harness) {
			write(t, filepath.Join(h.state, h.saved()[0].fileName()), "{")
		}, []int64{0, 0}},
		"with a state that names another file": {func(t *testing.T, h *harness) {
			write(t, filepath.Join(h.directory, "mine.txt"), string(pattern(60, 1)))
			h.change(func(saved *record) { saved.Part = "mine.txt" })
		}, []int64{0, 0}},
		"with a state of another program": {func(t *testing.T, h *harness) {
			h.change(func(saved *record) { saved.HashState = []byte("something else") })
		}, []int64{0, 0}},
		"with a wrong state": {func(t *testing.T, h *harness) {
			h.change(func(saved *record) { saved.HashState = nil })
		}, []int64{0, 60, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
				content := pattern(100, 1)
				hub.store("f1", "a.txt", content)
				h.collectUntil(hub, map[string]int64{"f1": 60})
				h.stop()
				test.change(t, h)

				again := h.startAgain()
				again.deliveriesFrom(hub).collectAll(t.Context(), hub)
				again.wantAsked(hub, test.asked...)
				again.wantContent("a.txt", content)
				again.wantSettled()
				if want := []nodelink.FileDelivered{{FileID: "f1"}}; !slices.Equal(hub.delivered, want) {
					t.Fatalf("delivered = %+v, want %+v", hub.delivered, want)
				}
				if mine, err := os.ReadFile(filepath.Join(h.directory, "mine.txt")); err == nil && !slices.Equal(mine, pattern(60, 1)) {
					t.Fatal("a file of the owner was changed")
				}
			})
		})
	}
}

func (h *harness) change(edit func(*record)) {
	h.t.Helper()
	saved := h.saved()[0]
	edit(&saved)
	state, err := openArchive(h.state)
	if err != nil {
		h.t.Fatal(err)
	}
	defer state.close()
	if err := state.save(saved); err != nil {
		h.t.Fatal(err)
	}
}

func edit(t *testing.T, path string, content []byte) {
	t.Helper()
	write(t, path, string(content))
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
}

func TestLeftoversGoAway(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.txt", pattern(100, 1))
		h.collectUntil(hub, map[string]int64{"f1": 60})
		h.stop()
		until.StillAfter(keptForHub)
		later := h.startAgain()
		later.wantAside(1)
		later.stop()
		until.StillAfter(time.Hour)
		h.startAgain().wantSettled()
	})
}

func TestAnotherFolderKeepsItsLeftoversUntilTheirTimeIsOver(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		waiting := slices.Clone(hub.waiting)
		h.collectUntil(hub, map[string]int64{"f1": 60})
		h.stop()

		moved := startIn(t, realDirectory(t), h.state)
		moved.deliveriesFrom(hub).collectAll(t.Context(), hub)
		moved.wantAsked(hub, 0, 0)
		moved.wantContent("a.txt", content)
		moved.stop()
		hub.waiting = waiting
		back := h.startAgain()
		back.deliveriesFrom(hub).collectAll(t.Context(), hub)
		back.wantContent("a.txt", content)

		hub.store("f2", "b.txt", content)
		back.collectUntil(hub, map[string]int64{"f2": 60})
		back.stop()
		until.StillAfter(keptForHub + time.Hour)
		moved.startAgain().stop()
		back.wantNames("a.txt")
		back.wantSettled()
	})
}

func TestSwitchingOffRemovesTheLeftovers(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		h.ledger.finish(transfer{key: "k", storedAs: "k", sum: "s", direct: &nodelink.FileReceived{Key: "k", Name: "contract.pdf"}})
		hub.store("f1", "a.txt", pattern(100, 1))
		h.collectUntil(hub, map[string]int64{"f1": 60})
		h.stop()
		executor := New(config.Node{}, io.Discard, slog.New(slog.DiscardHandler))
		executor.archive = h.state
		executor.SwitchedOff()
		h.wantNames()
		if left := h.saved(); len(left) != 0 {
			t.Fatalf("the records %+v are left", left)
		}
		executor.archive = filepath.Join(h.state, "missing")
		executor.SwitchedOff()
		if _, err := os.Lstat(executor.archive); err == nil {
			t.Fatal("a computer that takes no files got a folder for them")
		}
	})
}

func TestAStoredFileIsRememberedAfterARestart(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.txt", pattern(100, 1))
		waiting := slices.Clone(hub.waiting)
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.stop()

		again := h.startAgain()
		hub.waiting = waiting
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)
		again.wantNames("a.txt")
		again.wantAsked(hub, 0)
		if len(hub.delivered) != 2 {
			t.Fatalf("told %+v", hub.delivered)
		}
		again.stop()
		until.StillAfter(remembered + time.Hour)
		if left := h.startAgain().saved(); len(left) != 0 {
			t.Fatalf("still remembers %+v", left)
		}
	})
}

func TestAFileWithoutRoomTakesNothingFromAnother(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.txt", pattern(100, 1))
		hub.store("f2", "b.txt", pattern(50, 2))
		h.collectUntil(hub, map[string]int64{"f2": 40})
		h.setFree(reservedBytes + 20)
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.wantAsked(hub, 0, 40)
		h.wantNames("b.txt")
		if want := []nodelink.FileDelivered{{FileID: "f2"}, {FileID: "f1", Problem: errNoRoom.Error()}}; !slices.Equal(hub.delivered, want) {
			t.Fatalf("delivered = %+v, want %+v", hub.delivered, want)
		}
	})
}

func TestADirectTransferContinuesWithinADay(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content[:60]), 60, "incomplete")
	h.stop()

	h = h.startAgain()
	h.wantAside(1)
	sent = h.introduce(described("a.txt", content))
	if got := sent.received(); got != 60 {
		t.Fatalf("the transfer continues at %d, want 60", got)
	}
	sent.want(sent.append(0, content), http.StatusConflict)
	sent.wantAppended(sent.append(60, content[60:]), 100, "complete")
	h.wantNames("a.txt")
	h.wantContent("a.txt", content)

	h.introduce(described("a.txt", content))
	h.stop()
	h = h.startAgain()
	if got := h.introduce(described("a.txt", content)).received(); got != 100 {
		t.Fatalf("a file that arrived before the restart is asked for again from %d", got)
	}
	h.wantNames("a.txt")
}

func TestATouchedLeftoverIsReadBeforeASenderContinues(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		left []byte
		want int64
	}{"same": {pattern(60, 1), 60}, "other": {pattern(60, 2), 0}} {
		h := newHarness(t)
		content := pattern(100, 1)
		sent := h.introduce(described("a.txt", content))
		sent.wantAppended(sent.append(0, content[:60]), 60, "incomplete")
		h.stop()
		edit(t, filepath.Join(h.directory, h.parts()[0]), test.left)
		h = h.startAgain()
		sent = h.introduce(described("a.txt", content))
		if got := sent.received(); got != test.want {
			t.Fatalf("%s: the transfer continues at %d, want %d", name, got, test.want)
		}
		sent.wantAppended(sent.append(test.want, content[test.want:]), 100, "complete")
		h.wantContent("a.txt", content)
		h.wantSettled()
	}
}

func TestADirectLeftoverGoesAwayAfterADay(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		direct := transfer{key: "n-sender/request-1", storedAs: "n-sender/request-1", sum: hashOf(pattern(100, 1)), sizeBytes: 100, direct: &nodelink.FileReceived{}}
		left, err := h.ledger.take(t.Context(), direct)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := left.Write(pattern(60, 1)); err != nil {
			t.Fatal(err)
		}
		if err := left.pause(); err != nil {
			t.Fatal(err)
		}
		collected := h.deliveriesFrom(hub)
		until.StillAfter(keptDirect)
		collected.collectAll(t.Context(), hub)
		h.wantAside(1)
		until.StillAfter(time.Minute)
		collected.collectAll(t.Context(), hub)
		h.wantSettled()
	})
}

func (h *harness) leaveDirect(key string, size int) {
	h.t.Helper()
	left, err := h.ledger.take(h.t.Context(), transfer{key: key, storedAs: key, sum: hashOf(nil), sizeBytes: int64(size) + 1, direct: &nodelink.FileReceived{}})
	if err != nil {
		h.t.Fatal(err)
	}
	if _, err := left.Write(pattern(size, 1)); err != nil {
		h.t.Fatal(err)
	}
	if err := left.pause(); err != nil {
		h.t.Fatal(err)
	}
	until.StillAfter(time.Second)
}

func TestLeftoversOfSendersGiveWayToAFileThatNeedsTheRoom(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.txt", pattern(100, 1))
		h.collectUntil(hub, map[string]int64{"f1": 60})
		for _, key := range []string{"first", "second", "third"} {
			h.leaveDirect(key, 50)
		}
		var free int64 = reservedBytes + 10
		h.folder.measure = func(string) (diskspace.Space, error) {
			return diskspace.Space{Free: free + 50*int64(4-len(h.parts()))}, nil
		}
		wanted := transfer{key: "new", storedAs: "new", sizeBytes: 161, direct: &nodelink.FileReceived{}}
		if err := h.ledger.makeRoom(wanted, 161); !errors.Is(err, errNoRoom) {
			t.Fatalf("a file that is too large for all leftovers got %v", err)
		}
		h.wantAside(4)
		if err := h.ledger.makeRoom(wanted, 90); err != nil {
			t.Fatal(err)
		}
		h.wantAside(2)
		if h.ledger.reached(transfer{key: "third", sum: hashOf(nil), sizeBytes: 51}) != 50 {
			t.Fatal("the newest leftover did not stay")
		}
		if h.ledger.reached(transferOf(hub.waiting[0])) != 60 {
			t.Fatal("a file that the hub still offers lost what had arrived")
		}
	})
}

func TestAComputerThatCannotSaveStatesStillTakesFiles(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		h.stop()
		h.ledger.archive = archive{}
		h.collectUntil(hub, map[string]int64{"f1": 60})
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.wantAsked(hub, 0, 60)
		h.wantContent("a.txt", content)
		h.wantSettled()
	})
}

func TestASenderThatCancelsLeavesNothing(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content[:60]), 60, "incomplete")
	h.stop()
	h = h.startAgain()
	sent = h.introduce(described("a.txt", content))
	sent.want(sent.ask(http.MethodDelete), http.StatusNoContent)
	h.wantSettled()
}
