//go:build darwin || linux

package printed

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func shell(t *testing.T, script string) *exec.Cmd {
	t.Helper()
	return exec.CommandContext(t.Context(), "/bin/sh", "-c", script)
}

func TestAProgramThatPrintsWithoutAnEndIsStopped(t *testing.T) {
	t.Parallel()
	said, err := Answer(shell(t, "yes"))
	if !errors.Is(err, ErrTooMuch) || said != nil {
		t.Fatalf("the answer has %d bytes and the error %v", len(said), err)
	}
}

func TestAnAnswerIsWholeAndHasNoComplaint(t *testing.T) {
	t.Parallel()
	said, err := Answer(shell(t, "echo complaint >&2; echo one; echo two"))
	if err != nil || string(said) != "one\ntwo\n" {
		t.Fatalf("the answer is %q and the error %v", said, err)
	}
}

func TestTheReasonOfAFailureIsKept(t *testing.T) {
	t.Parallel()
	said, err := Words(shell(t, "echo began; echo reason >&2; exit 3"))
	var exited *exec.ExitError
	if !errors.As(err, &exited) || exited.ExitCode() != 3 || said != "began\nreason\n" {
		t.Fatalf("the program said %q and ended with %v", said, err)
	}
}

func TestOnlyTheEndsOfALongOutputAreKept(t *testing.T) {
	t.Parallel()
	said, err := Words(shell(t, "echo first; yes өө | head -c 20000001; echo; echo last"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(said, "first\nөө\n") || !strings.HasSuffix(said, "\nlast\n") || !strings.Contains(said, gap) {
		t.Fatalf("it begins with %q and ends with %q", said[:20], said[len(said)-20:])
	}
	if len(said) > 2*longestEnd+len(gap) || strings.ContainsRune(said, '\uFFFD') {
		t.Fatalf("%d bytes are kept", len(said))
	}
}

func TestEverySizeOfAPieceKeepsTheSameEnds(t *testing.T) {
	t.Parallel()
	text := strings.Repeat("0123456789", longestEnd/2)
	for _, length := range []int{longestEnd, 2 * longestEnd, 2*longestEnd + 1, len(text)} {
		for _, size := range []int{1, 1000, longestEnd + 1, len(text)} {
			said := &Ends{}
			for left := text[:length]; left != ""; {
				piece := left[:min(size, len(left))]
				if written, err := said.Write([]byte(piece)); written != len(piece) || err != nil {
					t.Fatal(written, err)
				}
				left = left[len(piece):]
			}
			want := text[:length]
			if length > 2*longestEnd {
				want = text[:longestEnd] + gap + text[length-longestEnd:length]
			}
			if said.String() != want {
				t.Fatalf("%d bytes in pieces of %d are kept as %d bytes", length, size, len(said.String()))
			}
		}
	}
}

func TestAnAnswerCountsAlsoWhenItsOutputStaysOpen(t *testing.T) {
	t.Parallel()
	for name, ask := range map[string]func(*exec.Cmd) (string, error){
		"answer": func(command *exec.Cmd) (string, error) {
			said, err := Answer(command)
			return string(said), err
		},
		"words": Words,
	} {
		for script, isWell := range map[string]bool{"sleep 6 & echo said": true, "sleep 6 & echo said; exit 3": false} {
			command := shell(t, script)
			command.WaitDelay = time.Second
			if said, err := ask(command); said != "said\n" || (err == nil) != isWell {
				t.Errorf("%s of %q is %q, %v", name, script, said, err)
			}
		}
	}
}
