package filename

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestANameIsSafeOnEverySystem(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"report.pdf":              "report.pdf",
		"Résumé – 履歴書.docx":       "Résumé – 履歴書.docx",
		"../../etc/passwd":        "_.._etc_passwd",
		`..\..\Windows\x.dll`:     "_.._Windows_x.dll",
		"/etc/hosts":              "_etc_hosts",
		`C:\boot.ini`:             "C__boot.ini",
		"notes.txt:hidden":        "notes.txt_hidden",
		"a\x00b\nc\x7f.txt":       "a_b_c_.txt",
		"invoice\u202efdp.exe":    "invoice_fdp.exe",
		"bad\xff\xfename.txt":     "bad__name.txt",
		"..":                      "file",
		".":                       "file",
		"   ":                     "file",
		"...   ...":               "file",
		".bashrc":                 "bashrc",
		"trailing. . .":           "trailing",
		"name .txt":               "name .txt",
		"new\uffff\U0010ffff.txt": "new__.txt",
		"👩\u200d🚀 \uf8ff.txt":     "👩\u200d🚀 \uf8ff.txt",
		"CON":                     "_CON",
		"con.txt":                 "_con.txt",
		"Nul.tar.gz":              "_Nul.tar.gz",
		"COM1":                    "_COM1",
		"lpt³.log":                "_lpt³.log",
		"CONTRACT.pdf":            "CONTRACT.pdf",
		"com10.txt":               "com10.txt",
		"what?*<is>|\"this\".txt": "what___is___this_.txt",
	} {
		if got := Safe(name); got != want {
			t.Errorf("Safe(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestALongNameKeepsItsExtension(t *testing.T) {
	t.Parallel()
	for name, extension := range map[string]string{
		strings.Repeat("a", 255) + ".jpeg":                       ".jpeg",
		strings.Repeat("履", 85) + ".pdf":                         ".pdf",
		"x." + strings.Repeat("e", 253):                          "",
		strings.Repeat("a", 190) + strings.Repeat(" ", 40) + "b": "",
	} {
		got := Safe(name)
		if len(got) > longestName || !utf8.ValidString(got) || !strings.HasSuffix(got, extension) {
			t.Errorf("Safe(%d bytes) = %q", len(name), got)
		}
		if strings.HasSuffix(got, " ") || filepath.Base(got) != got {
			t.Errorf("Safe(%d bytes) = %q, which is not one plain name", len(name), got)
		}
	}
}

func TestAPlainerNameFollowsOneThatTheDiskRefuses(t *testing.T) {
	t.Parallel()
	for name, want := range map[string][]string{
		"report.pdf":     {"report.pdf"},
		"Résumé.pdf":     {"Résumé.pdf", "R_sum_.pdf"},
		"履歴書 🚀.docx":     {"履歴書 🚀.docx", "履歴書 _.docx", "___ _.docx"},
		"🚀":              {"🚀", "_"},
		"CON é.txt":      {"CON é.txt", "CON _.txt"},
		"CON\U0001f680.": {"CON🚀", "CON_"},
	} {
		if got := Candidates(name); !slices.Equal(got, want) {
			t.Errorf("Candidates(%q) = %q, want %q", name, got, want)
		}
	}
	long := strings.Repeat("a", 180) + ".txt"
	if got := Candidates(long); len(got) != 2 || len(got[0]) != len(long) || len(got[1]) != longestPlainName {
		t.Errorf("Candidates() of a long name = %q", got)
	}
}

func TestCopiesAreNumberedBeforeTheExtension(t *testing.T) {
	t.Parallel()
	for number, want := range map[int]string{1: "a.tar.gz", 2: "a.tar (2).gz", 11: "a.tar (11).gz"} {
		if got := Numbered("a.tar.gz", number); got != want {
			t.Errorf("Numbered(%d) = %q, want %q", number, got, want)
		}
	}
	if got := Numbered("README", 2); got != "README (2)" {
		t.Errorf("Numbered() = %q", got)
	}
}

func TestAFolderStaysBelowTheOneItIsIn(t *testing.T) {
	t.Parallel()
	for path, want := range map[string][]string{
		"summer/day 1":      {"summer", "day 1"},
		"../../etc":         {"file", "file", "etc"},
		"/etc":              {"file", "etc"},
		`C:\Windows/aux`:    {"C__Windows", "_aux"},
		"nul/com1.txt/ok. ": {"_nul", "_com1.txt", "ok"},
	} {
		if got := Folder(path); !slices.Equal(got, want) {
			t.Errorf("Folder(%q) = %q, want %q", path, got, want)
		}
	}
	for path, want := range map[string]bool{
		"summer": true, "summer/day 1": true, ".config/x": true, "...": true,
		"": false, "/etc": false, "a//b": false, "a/": false, "..": false, "a/../b": false, "./a": false,
	} {
		if got := IsFolder(path); got != want {
			t.Errorf("IsFolder(%q) = %v", path, got)
		}
	}
}

func FuzzSafe(f *testing.F) {
	for _, seed := range []string{"a.txt", "../x", "CON.", "\x00", ".. .", "aux .txt", strings.Repeat("é", 200)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		for _, got := range Candidates(name) {
			checkSafe(t, name, got)
		}
	})
}

func checkSafe(t *testing.T, name, got string) {
	t.Helper()
	if got == "" || len(got) > longestName+1 || !utf8.ValidString(got) || !filepath.IsLocal(got) || filepath.Base(got) != got {
		t.Fatalf("%q becomes %q", name, got)
	}
	if strings.ContainsAny(got, `/\:*?"<>|`) || strings.HasPrefix(got, ".") || strings.HasSuffix(got, ".") || strings.HasSuffix(got, " ") {
		t.Fatalf("%q becomes %q", name, got)
	}
	if stem, _, _ := strings.Cut(got, "."); isReserved(stem) {
		t.Fatalf("%q becomes %q, which Windows reserves", name, got)
	}
}
