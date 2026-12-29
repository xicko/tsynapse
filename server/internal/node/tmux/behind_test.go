//go:build darwin || linux

package tmux

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	standsStillFor   = 5 * time.Second
	mostBeforeTheGap = 1 << 20
	newestWithin     = 50_000
)

var (
	wholeNumber   = regexp.MustCompile(`(?m)^\d+$`)
	anySequence   = regexp.MustCompile(`\x1b(\[[0-9;?]*[@-~]|[()].|[=>])`)
	moreThanDrawn = linesKept + 200
)

func TestAReaderThatStandsStillGetsTheNewestAndNotTheBacklog(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	other, _ := keeper.script(t, "sleep 600")
	t.Cleanup(other.Close)
	progress := filepath.Join(t.TempDir(), "progress")
	opened, _ := keeper.script(t, fmt.Sprintf(
		`awk 'BEGIN { for (i = 1; ; i++) { print i; if (i %% 5000 == 0) { print i > "%[1]s"; fflush(); fflush("%[1]s") } } }'`, progress))
	t.Cleanup(opened.Close)
	buffer := make([]byte, 64<<10)
	readUntil := func(isEnough func(shown []byte) bool) []byte {
		t.Helper()
		var shown []byte
		for deadline := time.Now().Add(until.Patience()); !isEnough(shown); {
			count, err := opened.Read(buffer)
			if err != nil || time.Now().After(deadline) {
				t.Fatalf("it never came after %d bytes: %v", len(shown), err)
			}
			shown = append(shown, buffer[:count]...)
		}
		return shown
	}
	readUntil(func(shown []byte) bool { return bytes.Contains(shown, []byte("\n5000\r")) })
	time.Sleep(standsStillFor)
	reached := lastNumberIn(t, progress)

	before, after, _ := bytes.Cut(readUntil(func(shown []byte) bool {
		_, drawn, isDrawn := bytes.Cut(shown, []byte(startOver))
		return isDrawn && len(numbersIn(drawn)) >= moreThanDrawn
	}), []byte(startOver))
	if len(before) > mostBeforeTheGap {
		t.Errorf("%d bytes waited for the reader, want at most %d", len(before), mostBeforeTheGap)
	}
	for drawnAgain := range bytes.SplitSeq(after, []byte(startOver)) {
		if first := firstOfNumbersInOrder(t, drawnAgain); first > 0 && first < reached-newestWithin {
			t.Errorf("the reader goes on at %d, and the program was at %d", first, reached)
		}
	}

	opened.Type([]byte{3})
	for {
		if _, err := opened.Read(buffer); err != nil {
			return
		}
	}
}

func numbersIn(shown []byte) [][]byte {
	lines := bytes.ReplaceAll(anySequence.ReplaceAll(shown, nil), []byte("\r"), nil)
	return wholeNumber.FindAll(lines[:bytes.LastIndexByte(lines, '\n')+1], -1)
}

func firstOfNumbersInOrder(t *testing.T, shown []byte) (first int) {
	t.Helper()
	before := 0
	for _, found := range numbersIn(shown) {
		number, err := strconv.Atoi(string(found))
		if err != nil {
			t.Fatal(err)
		}
		if first == 0 {
			first = number
		} else if number != before+1 {
			t.Fatalf("%d comes after %d", number, before)
		}
		before = number
	}
	return first
}

func lastNumberIn(t *testing.T, path string) int {
	t.Helper()
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(written), "\n")
	number, err := strconv.Atoi(lines[len(lines)-2])
	if err != nil {
		t.Fatal(err)
	}
	return number
}
