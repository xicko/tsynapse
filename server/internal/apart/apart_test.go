package apart

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

const wanted = "TSYN_TEST_APART_WANTED"

func TestEachTestHasItsOwnEnvironment(t *testing.T) {
	if Ran(t) {
		return
	}
	t.Setenv("HOME", t.TempDir())
	if os.Getenv(marker) != t.Name() {
		t.Fatal("this is the process of all tests")
	}
}

func TestInside(t *testing.T) {
	outcome := os.Getenv(wanted)
	if outcome == "" {
		return
	}
	if Ran(t) {
		return
	}
	if outcome == "skipped" {
		t.Skip("not here")
	}
	t.Fatal("it broke")
}

func TestTheOutcomeInsideCounts(t *testing.T) {
	t.Parallel()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for outcome, says := range map[string][]string{
		"failed":  {"--- FAIL: TestInside", "it broke"},
		"skipped": {"--- SKIP: TestInside", "not here"},
	} {
		command := exec.CommandContext(t.Context(), program, "-test.run=^TestInside$", "-test.v")
		command.Env = append(os.Environ(), wanted+"="+outcome)
		output, err := command.CombinedOutput()
		if (err != nil) != (outcome == "failed") {
			t.Errorf("%s: the program ended with %v", outcome, err)
		}
		for _, part := range says {
			if !strings.Contains(string(output), part) {
				t.Errorf("%s: %q is missing in\n%s", outcome, part, output)
			}
		}
	}
}
