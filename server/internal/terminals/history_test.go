package terminals

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

func TestHistoryKeepsTheReplayAndEverythingUnseen(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	var kept history
	var everything []byte
	seen := 0
	buffer := make([]byte, 64<<10)
	for step := range 4000 {
		switch random.IntN(5) {
		case 0, 1:
			output := make([]byte, random.IntN(40<<10))
			for index := range output {
				output[index] = byte(random.Uint32())
			}
			kept.append(output)
			everything = append(everything, output...)
		case 2, 3:
			count := kept.peek(buffer[:random.IntN(len(buffer))])
			if !bytes.Equal(buffer[:count], everything[seen:seen+count]) {
				t.Fatalf("step %d: the output at %d is wrong", step, seen)
			}
			kept.advance(count)
			seen += count
		case 4:
			if random.IntN(10) == 0 {
				kept.rewind()
				seen = min(seen, max(0, len(everything)-replaySize))
			}
		}
		if got, want := kept.unseen(), len(everything)-seen; got != want {
			t.Fatalf("step %d: unseen = %d, want %d", step, got, want)
		}
		if limit := kept.unseen() + 2*replaySize; len(kept.kept) > limit {
			t.Fatalf("step %d: %d bytes are kept, want at most %d", step, len(kept.kept), limit)
		}
	}
}

func TestRewindReplaysExactlyTheLastPart(t *testing.T) {
	var kept history
	kept.append(bytes.Repeat([]byte("x"), 3*replaySize))
	kept.advance(3 * replaySize)
	kept.rewind()
	if kept.unseen() != replaySize {
		t.Fatalf("%d bytes are replayed, want %d", kept.unseen(), replaySize)
	}

	var short history
	short.append([]byte("hello"))
	short.advance(5)
	short.rewind()
	if short.unseen() != 5 {
		t.Fatalf("%d bytes are replayed, want all 5", short.unseen())
	}
}
