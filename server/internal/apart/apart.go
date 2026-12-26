package apart

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	marker      = "TSYN_TEST_APART"
	raceWarning = "WARNING: DATA RACE"
	lastWords   = 5 * time.Second
)

func Ran(t *testing.T) bool {
	t.Helper()
	if os.Getenv(marker) == t.Name() {
		return false
	}
	t.Parallel()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	output, err := runAlone(t, program)
	if bytes.Contains(output, []byte(raceWarning)) {
		fmt.Println(raceWarning)
	}
	shown := bytes.ReplaceAll(output, []byte("--- "), []byte("| "))
	switch {
	case err != nil:
		t.Fatalf("in a process of its own: %v\n%s", err, shown)
	case bytes.Contains(output, []byte("\n--- SKIP: "+t.Name()+" ")):
		t.Skipf("%s", shown)
	case !bytes.Contains(output, []byte("\n--- PASS: "+t.Name()+" ")):
		t.Fatalf("the test did not run in a process of its own:\n%s", shown)
	}
	return true
}

func runAlone(t *testing.T, program string) ([]byte, error) {
	t.Helper()
	command := exec.CommandContext(t.Context(), program)
	command.Args = append(command.Args, "-test.run=^"+regexp.QuoteMeta(t.Name())+"$", "-test.v")
	if deadline, limited := t.Deadline(); limited {
		command.Args = append(command.Args, "-test.timeout="+max(clock.AwakeUntil(deadline)-lastWords, lastWords).String())
	}
	command.Env = append(os.Environ(), marker+"="+t.Name())
	return command.CombinedOutput()
}
