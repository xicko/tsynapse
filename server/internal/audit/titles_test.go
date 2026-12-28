package audit

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var recorded = regexp.MustCompile(`(?:[aA]ction\w*\s*:?=\s*|\.record\(ctx, )"([a-z_]+(?:\.[a-z_-]+)+)"`)

func TestEachActionHasATitle(t *testing.T) {
	t.Parallel()
	found := 0
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return err
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, match := range recorded.FindAllStringSubmatch(string(source), -1) {
			found++
			if action := match[1]; titleOf(action).String() == action {
				t.Errorf("%s: add a title for %q to internal/audit/titles.go", path, action)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found < 80 {
		t.Fatalf("found only %d actions", found)
	}
}

func TestTheRestOfAnActionIsNoPartOfItsTitle(t *testing.T) {
	t.Parallel()
	for action, want := range map[string]string{
		"adb.live.logcat":     "Open a shell or a live view of a phone",
		"adb.live.":           "Open a shell or a live view of a phone",
		"device.power.lock":   "Lock a computer",
		"an.action.from.2025": "an.action.from.2025",
	} {
		if got := titleOf(action).String(); got != want {
			t.Errorf("titleOf(%q) = %q, want %q", action, got, want)
		}
	}
}
