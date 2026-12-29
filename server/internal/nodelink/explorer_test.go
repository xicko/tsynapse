package nodelink

import (
	"strings"
	"testing"
)

func TestANameThatIsNoUTF8ComesBackAsItIs(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"a.txt": "a.txt", "Монгол.txt": "Монгол.txt", "caf\xe9.txt": "caf‛E9.txt", "\xff\xfe": "‛FF‛FE", "‛": "‛‛", "a‛E9": "a‛‛E9", "\xe9‛": "‛E9‛‛", "\uFFFD": "\uFFFD",
	} {
		if got := ShownExplorerName(name); got != want {
			t.Errorf("%q is shown as %q, want %q", name, got, want)
		}
		if back, isPath := ExplorerPathOnDisk(ShownExplorerName(name)); !isPath || back != name {
			t.Errorf("%q comes back as %q, %v", name, back, isPath)
		}
	}
}

func TestAPathOfTheExplorerStaysInItsPlace(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]bool{
		"": true, "a": true, "Holiday/2026/a.jpg": true, "caf‛E9.txt": true, "...": true, "a\nb": true, " ": true, `a\b`: true,
		"/": false, "/etc": false, "a/": false, "a//b": false, ".": false, "..": false, "a/../../b": false, "a/./b": false,
		"‛2E‛2E/‛2E‛2E/etc": false, "a‛2Fb": false, "a‛00": false, "‛": false, "a‛": false, "a‛E": false, "a‛zz": false, "‛C3‛A9": false, "‛e9": false, "‛‛": true, "‛EF‛BF": true,
		"a\x00b": false, "a\xff": false, strings.Repeat("a", LongestExplorerPath+1): false,
	} {
		if got := IsExplorerPath(path); got != want {
			t.Errorf("IsExplorerPath(%.40q) = %v", path, got)
		}
	}
	for name, want := range map[string]bool{"a.txt": true, "‛2E‛2E": false, "a‛2Fb": false, "caf‛E9": true, "": false, "a/b": false, "..": false, strings.Repeat("ö", 255): true, strings.Repeat("ö", 256): false} {
		if got := IsExplorerName(name); got != want {
			t.Errorf("IsExplorerName(%.40q) = %v", name, got)
		}
	}
}
