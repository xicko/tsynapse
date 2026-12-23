package scrollback

import (
	"bytes"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestHistoryKeepsTheReplayAndEverythingUnread(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(1, 2))
	var kept History
	var everything []byte
	read, seen := 0, 0
	buffer := make([]byte, 64<<10)
	for step := range 4000 {
		switch random.IntN(5) {
		case 0, 1:
			output := make([]byte, random.IntN(40<<10))
			for index := range output {
				output[index] = byte(random.Uint32() | 0x80)
			}
			kept.Append(output)
			everything = append(everything, output...)
		case 2, 3:
			count := kept.Peek(buffer[:random.IntN(len(buffer))])
			if !bytes.Equal(buffer[:count], everything[read:read+count]) {
				t.Fatalf("step %d: the output at %d is wrong", step, read)
			}
			kept.Advance(count)
			kept.MarkSeen()
			read += count
			seen = max(seen, read)
		case 4:
			newest := max(0, len(everything)-Size)
			switch random.IntN(20) {
			case 0:
				read = min(read, newest)
				told := kept.Rewind()
				if want := (Replay{Bytes: max(0, seen-read), Complete: read == 0, Skipped: int64(max(0, read-seen))}); told != want {
					t.Fatalf("step %d: rewound to %+v, want %+v", step, told, want)
				}
			case 1:
				if skipped := kept.Skip(); skipped != (read < newest) {
					t.Fatalf("step %d: skipped = %t at %d of %d", step, skipped, read, len(everything))
				}
				read = max(read, newest)
			}
		}
		if got, want := kept.Unread(), len(everything)-read; got != want {
			t.Fatalf("step %d: unread = %d, want %d", step, got, want)
		}
		if kept.End() != int64(len(everything)) || kept.Next() != int64(read) || kept.Seen() != int64(seen) {
			t.Fatalf("step %d: the history is at %d, %d and %d, want %d, %d and %d", step, kept.Next(), kept.Seen(), kept.End(), read, seen, len(everything))
		}
		if limit := kept.Unread() + 2*Size; len(kept.kept) > limit {
			t.Fatalf("step %d: %d bytes are kept, want at most %d", step, len(kept.kept), limit)
		}
	}
}

func TestRewindReplaysExactlyTheLastPart(t *testing.T) {
	t.Parallel()
	var kept History
	kept.Append(bytes.Repeat([]byte("x"), 3*Size))
	kept.Advance(3 * Size)
	kept.Rewind()
	if kept.Unread() != Size {
		t.Fatalf("%d bytes are replayed, want %d", kept.Unread(), Size)
	}

	var short History
	short.Append([]byte("hello"))
	short.Advance(5)
	short.Rewind()
	if short.Unread() != 5 {
		t.Fatalf("%d bytes are replayed, want all 5", short.Unread())
	}
}

func TestAReplayThatBrokeOffCountsAsSeen(t *testing.T) {
	t.Parallel()
	var kept History
	kept.Append([]byte("hello world"))
	kept.Advance(11)
	kept.MarkSeen()
	kept.Rewind()
	kept.Advance(2)
	kept.MarkSeen()
	if told, want := kept.Rewind(), (Replay{Bytes: 11, Complete: true}); told != want {
		t.Fatalf("rewound to %+v, want %+v", told, want)
	}
}

func TestMovingFindsOnlyWhatIsKept(t *testing.T) {
	t.Parallel()
	var kept History
	kept.Append(bytes.Repeat([]byte("x"), 3*Size))
	kept.Skip()
	for position, found := range map[int64]bool{0: false, Size: false, 2 * Size: true, 3*Size - 7: true, 3 * Size: true, 3*Size + 1: false} {
		if got := kept.MoveTo(position); got != found {
			t.Errorf("MoveTo(%d) = %t, want %t", position, got, found)
		}
		if want := position; found && kept.Next() != want {
			t.Errorf("MoveTo(%d) leads to %d", position, kept.Next())
		}
		if !found && kept.Unread() != Size {
			t.Errorf("MoveTo(%d) leaves %d bytes, want the newest %d", position, kept.Unread(), Size)
		}
	}
}

func TestAHistoryThatRestartsKnowsWhatCameBefore(t *testing.T) {
	t.Parallel()
	const vim = "\x1b[?1049h\x1b[?1h"
	var kept History
	kept.Append([]byte("something else"))
	kept.RestartAt(1000, 400, vim)
	kept.Append([]byte("text"))
	if told, want := kept.Rewind(), (Replay{Modes: vim, Skipped: 600}); told != want {
		t.Fatalf("rewound to %+v, want %+v", told, want)
	}
	if kept.Next() != 1000 || kept.Unread() != 4 {
		t.Fatalf("the history is at %d with %d bytes, want 1000 and 4", kept.Next(), kept.Unread())
	}
}

func TestAReplayNamesTheModesBeforeTheCut(t *testing.T) {
	t.Parallel()
	const start = "\x1b[?1049h\x1b[?1h"
	for cut := range len(start) + 1 {
		var kept History
		kept.Append([]byte(start))
		kept.Append([]byte(strings.Repeat("x", Size-len(start)+cut)))
		kept.Advance(kept.Unread())
		kept.MarkSeen()
		told := kept.Rewind()
		shown := make([]byte, kept.Unread())
		kept.Peek(shown)
		var after modes
		after.follow([]byte(told.Modes))
		after.follow(shown)
		if got := after.String(); got != start {
			t.Fatalf("cut after %d bytes the modes are %q, want %q", cut, got, start)
		}
		if told.Complete != (cut == 0) || told.Bytes != len(shown) {
			t.Fatalf("cut after %d bytes the history tells of %+v and sends %d bytes", cut, told, len(shown))
		}
	}
}
