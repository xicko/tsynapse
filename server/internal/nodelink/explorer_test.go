package nodelink

import (
	"strings"
	"testing"
)

func TestAPathOfTheExplorerStaysInItsPlace(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]bool{
		"": true, "a": true, "Holiday/2026/a.jpg": true, "caf‛E9.txt": true, "...": true, "a\nb": true, " ": true, `a\b`: true,
		"/": false, "/etc": false, "a/": false, "a//b": false, ".": false, "..": false, "a/../../b": false, "a/./b": false,
		"a\x00b": false, "a\xff": false, strings.Repeat("a", LongestExplorerPath+1): false,
	} {
		if got := IsExplorerPath(path); got != want {
			t.Errorf("IsExplorerPath(%.40q) = %v", path, got)
		}
	}
	for name, want := range map[string]bool{"a.txt": true, "": false, "a/b": false, "..": false, strings.Repeat("ö", 255): true, strings.Repeat("ö", 256): false} {
		if got := IsExplorerName(name); got != want {
			t.Errorf("IsExplorerName(%.40q) = %v", name, got)
		}
	}
}
