package livetext_test

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/livetext/livetexttest"
)

func newScreen(t *testing.T) *screen {
	t.Helper()
	shown := &screen{Screen: livetexttest.NewScreen()}
	t.Cleanup(func() {
		if err := shown.Fault(); err != nil {
			t.Error(err)
		}
	})
	return shown
}

type screen struct {
	*livetexttest.Screen
}

func (s *screen) text(id string) string {
	for _, block := range s.Open() {
		if block.ID == id {
			return block.Text
		}
	}
	return ""
}

func take(t *testing.T, reader *livetext.Reader) []livetext.Frame {
	t.Helper()
	frames, err := reader.Take(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return frames
}

func kinds(frames []livetext.Frame) string {
	var names []string
	for _, frame := range frames {
		names = append(names, frame.Type)
	}
	return strings.Join(names, " ")
}

func message(id, text string) livetext.Frame {
	return livetext.Frame{ID: id, Kind: livetext.Message, Text: text}
}

func TestAReaderSeesWhatIsOpenAndThenEveryChange(t *testing.T) {
	t.Parallel()
	board := livetext.NewBoard()
	board.Open(message("1", "Hel"))
	reader := board.Read(0)
	defer reader.Close()
	seen := newScreen(t)
	seen.Show(take(t, reader)...)
	board.Append("1", "lo")
	board.Open(livetext.Frame{ID: "2", Kind: livetext.Output, Tool: "command", Text: "one\n"})
	seen.Show(take(t, reader)...)
	if open := seen.Open(); len(open) != 2 || open[0].Text != "Hello" || open[1].Tool != "command" {
		t.Fatalf("the reader sees %+v", open)
	}
	board.Append("1", "!")
	board.End("1", 7)
	board.Open(message("3", "short"))
	board.End("3", 8)
	frames := take(t, reader)
	if kinds(frames) != "text done" || frames[0].Text != "!" || frames[1].Sequence != 7 {
		t.Fatalf("frames = %+v", frames)
	}
	if kept, _ := board.Kept(); kept != 1 || !slices.Equal(board.OpenBlocks(), []string{"2"}) {
		t.Fatalf("%d blocks are kept, %q are open", kept, board.OpenBlocks())
	}
	if frames := take(t, reader); len(frames) > 0 {
		t.Fatalf("nothing changed, but the reader got %+v", frames)
	}
}

func TestWhatEndsDuringABreakIsNamedInTheSnapshot(t *testing.T) {
	t.Parallel()
	board := livetext.NewBoard()
	board.Open(message("1", "gone"))
	board.End("1", 4)
	board.Open(message("2", "here"))
	reader := board.Read(0)
	defer reader.Close()
	frames := take(t, reader)
	if kinds(frames) != livetext.Snapshot || len(frames[0].Blocks) != 1 || !slices.Equal(frames[0].Ended, []livetext.Ending{{ID: "1", Sequence: 4}}) {
		t.Fatalf("frames = %+v", frames)
	}
}

func TestASlowReaderEndsWithTheRightText(t *testing.T) {
	t.Parallel()
	board := livetext.NewBoard()
	board.Open(message("1", ""))
	slow, quick := board.Read(0), board.Read(0)
	defer slow.Close()
	defer quick.Close()
	behind, current := newScreen(t), newScreen(t)
	behind.Show(take(t, slow)...)
	for number := range 40_000 {
		board.Append("1", strconv.Itoa(number)+"ä ")
		if number%50 == 0 {
			current.Show(take(t, quick)...)
		}
	}
	current.Show(take(t, quick)...)
	frames := take(t, slow)
	if kinds(frames) != livetext.Snapshot {
		t.Fatalf("the slow reader got %q", kinds(frames))
	}
	behind.Show(frames...)
	text := behind.Open()[0]
	if !utf8.ValidString(text.Text) || !strings.HasSuffix(text.Text, "39998ä 39999ä ") || text.At == 0 {
		t.Fatalf("the slow reader has %d bytes from %d", len(text.Text), text.At)
	}
	if _, limit := livetext.AllowanceOf(livetext.Message); len(text.Text) > limit+limit/4 {
		t.Fatalf("%d bytes are kept", len(text.Text))
	}
	if !strings.HasSuffix(current.text("1"), text.Text) {
		t.Fatal("the quick reader has another text")
	}
}

func TestEveryReaderEndsWithTheSameText(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(3, 9))
	board := livetext.NewBoard()
	written := map[string]string{}
	var open []string
	readers := make([]*livetext.Reader, 4)
	screens := make([]*screen, len(readers))
	for index := range readers {
		readers[index], screens[index] = board.Read(0), newScreen(t)
	}
	for step := range 5000 {
		switch choice := random.IntN(10); {
		case choice == 0 && len(open) < 3:
			id := strconv.Itoa(step)
			board.Open(message(id, "x"))
			written[id], open = "x", append(open, id)
		case choice == 1 && len(open) > 0:
			board.End(open[0], int64(step))
			open = open[1:]
		case len(open) > 0:
			id := open[random.IntN(len(open))]
			board.Append(id, strconv.Itoa(step))
			written[id] += strconv.Itoa(step)
		}
		if index := random.IntN(len(readers) * 8); index < len(readers) {
			screens[index].Show(take(t, readers[index])...)
		}
	}
	for index, seen := range screens {
		seen.Show(take(t, readers[index])...)
		if shown := len(seen.Open()); shown != len(open) {
			t.Fatalf("reader %d sees %d blocks, want %d", index, shown, len(open))
		}
		for _, id := range open {
			if seen.text(id) != written[id] {
				t.Fatalf("reader %d has another text for %s", index, id)
			}
		}
	}
	for _, reader := range readers {
		reader.Close()
	}
	if kept, _ := board.Kept(); kept != len(open) {
		t.Fatalf("%d blocks are kept, %d are open", kept, len(open))
	}
}

func TestASnapshotGoesOnWithoutAGapOrARepeat(t *testing.T) {
	t.Parallel()
	board := livetext.NewBoard()
	reader := board.Read(0)
	defer reader.Close()
	seen := newScreen(t)
	board.Merge([]livetext.Block{{ID: "1", Kind: livetext.Message, Text: "one two"}})
	seen.Show(take(t, reader)...)
	board.Merge([]livetext.Block{{ID: "1", Kind: livetext.Message, Text: "one two three"}, {ID: "2", Kind: livetext.Thinking, Text: "hm"}})
	frames := take(t, reader)
	if kinds(frames) != "text open" || frames[0].Text != " three" {
		t.Fatalf("frames = %+v", frames)
	}
	seen.Show(frames...)
	board.Merge([]livetext.Block{{ID: "1", Kind: livetext.Message, At: 8, Text: "three four"}})
	seen.Show(take(t, reader)...)
	if seen.text("1") != "one two three four" {
		t.Fatalf("the text is %q", seen.text("1"))
	}
	board.Merge([]livetext.Block{{ID: "1", Kind: livetext.Message, At: 100, Text: "much later"}})
	frames = take(t, reader)
	if kinds(frames) != livetext.Snapshot || frames[0].Blocks[0] != (livetext.Block{ID: "1", Kind: livetext.Message, At: 100, Text: "much later"}) {
		t.Fatalf("frames = %+v", frames)
	}
}

func TestABoardHoldsOnlySoMuch(t *testing.T) {
	t.Parallel()
	board := livetext.NewBoard()
	reader := board.Read(0)
	defer reader.Close()
	take(t, reader)
	for number := range 500 {
		board.Open(livetext.Frame{ID: strconv.Itoa(number), Kind: livetext.Output, Text: strings.Repeat("a", 100_000)})
	}
	most, bytes := livetext.AllowanceOf(livetext.Output)
	if _, size := board.Kept(); len(board.OpenBlocks()) != most || size > 3*most*bytes {
		t.Fatalf("%d blocks are open and %d bytes are kept", len(board.OpenBlocks()), size)
	}
	for _, refused := range []livetext.Frame{{ID: "a", Kind: "other"}, {Kind: livetext.Message}, {ID: strings.Repeat("a", 200), Kind: livetext.Message}, {ID: "b", Kind: livetext.Message, At: -1}} {
		before := len(board.OpenBlocks())
		if board.Open(refused); len(board.OpenBlocks()) != before {
			t.Fatalf("the board took %+v", refused)
		}
	}
}

func TestSmallPiecesAreCollected(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		board := livetext.NewBoard()
		reader := board.Read(60 * time.Millisecond)
		defer reader.Close()
		seen, began := newScreen(t), time.Now()
		<-reader.News()
		seen.Show(take(t, reader)...)
		if waited := time.Since(began); waited != 0 {
			t.Fatalf("the first frame waited %s", waited)
		}
		go func() {
			board.Open(message("1", ""))
			for range 1000 {
				board.Append("1", "a")
				<-time.After(time.Millisecond)
			}
			board.End("1", 3)
		}()
		for isOver := false; !isOver; _, isOver = seen.Place("1") {
			<-reader.News()
			seen.Show(take(t, reader)...)
		}
		if frames, _ := seen.Frames(); len(frames) > 25 {
			t.Fatalf("a second of small pieces became %d frames", len(frames))
		}
	})
}
