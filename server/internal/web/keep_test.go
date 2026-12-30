package web

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const oldScript = "_expo/static/js/old.js"

func pageOf(text string) fstest.MapFS {
	return fstest.MapFS{"index.html": {Data: []byte(text)}, "index.html.gz": {Data: []byte(text + " in gzip")}, oldScript: {Data: []byte("script of " + text)}}
}

func kept(t *testing.T, folder string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(folder, folderOfPages))
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func startOf(t *testing.T, page fs.FS) string {
	t.Helper()
	if page == nil {
		return ""
	}
	text, err := fs.ReadFile(page, entryPage)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestTheHubKeepsItsPageAndTheOneBefore(t *testing.T) {
	folder := t.TempDir()
	one, two, three := Release{"one", 900}, Release{"two", 1000}, Release{"three", 20000}
	for _, step := range []struct {
		release Release
		before  string
		kept    []string
	}{
		{one, "", []string{one.fileName()}},
		{one, "", []string{one.fileName()}},
		{two, "one", []string{one.fileName(), two.fileName()}},
		{three, "two", []string{two.fileName(), three.fileName()}},
		{two, "", []string{two.fileName()}},
		{three, "two", []string{two.fileName(), three.fileName()}},
	} {
		before, err := Keep(folder, step.release, pageOf(step.release.Name))
		if err != nil {
			t.Fatal(err)
		}
		if got := startOf(t, before); got != step.before {
			t.Errorf("%s comes after %q, want %q", step.release.Name, got, step.before)
		}
		if names := kept(t, folder); !slices.Equal(names, step.kept) {
			t.Errorf("%s keeps %v, want %v", step.release.Name, names, step.kept)
		}
	}
}

func TestADamagedPageIsLeftOut(t *testing.T) {
	folder := t.TempDir()
	one, two := Release{"one", 1000}, Release{"two", 2000}
	if _, err := Keep(folder, one, pageOf("one")); err != nil {
		t.Fatal(err)
	}
	place := filepath.Join(folder, folderOfPages)
	for name, content := range map[string]string{one.fileName(): "half of a", "000000000500-lost" + unfinished: "rest"} {
		if err := os.WriteFile(filepath.Join(place, name), []byte(content), pageMode); err != nil {
			t.Fatal(err)
		}
	}
	before, err := Keep(folder, two, pageOf("two"))
	if err == nil || before != nil {
		t.Errorf("a damaged page gives %v %v", before, err)
	}
	if names := kept(t, folder); !slices.Equal(names, []string{two.fileName()}) {
		t.Errorf("%v stay", names)
	}
}

func TestAPageThatCannotBeKeptLeavesNothing(t *testing.T) {
	folder := t.TempDir()
	one, two := Release{"one", 1000}, Release{"two", 2000}
	if _, err := Keep(folder, one, pageOf("one")); err != nil {
		t.Fatal(err)
	}
	broken := &failingFS{MapFS: pageOf("two")}
	broken.failing.Store(true)
	before, err := Keep(folder, two, broken)
	if err == nil || !strings.Contains(err.Error(), "too many open files") {
		t.Errorf("the reason is %v", err)
	}
	if got := startOf(t, before); got != "one" {
		t.Errorf("the page before is %q", got)
	}
	if names := kept(t, folder); !slices.Equal(names, []string{one.fileName()}) {
		t.Errorf("%v stay", names)
	}
}
