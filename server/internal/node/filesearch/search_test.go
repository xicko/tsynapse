package filesearch

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func place(t *testing.T, home string, files ...string) {
	t.Helper()
	for age, name := range files {
		file := filepath.Join(home, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("1234"), 0o600); err != nil {
			t.Fatal(err)
		}
		changed := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC).Add(-time.Duration(age) * time.Hour)
		if err := os.Chtimes(file, changed, changed); err != nil {
			t.Fatal(err)
		}
	}
}

func lookFor(t *testing.T, home, query string, system list) (nodelink.FoundFiles, []string) {
	t.Helper()
	wanted, err := wishFor(query)
	if err != nil {
		t.Fatal(err)
	}
	found := search(t.Context(), newCatch(wanted, home, []string{filepath.Join(home, "Documents")}), system)
	names := []string{}
	for _, file := range found.Files {
		below, err := filepath.Rel(home, file.Path)
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, filepath.ToSlash(below))
	}
	return found, names
}

func TestAComputerWithoutAListWalksThroughTheHome(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	place(t, home,
		"old/my invoices.txt", "docs/invoice march.pdf", "docs/deep/invoice.pdf", ".config/invoice", "invoice april.pdf",
		"app/node_modules/invoice", "app/.git/invoice", ".cache/invoice", ".local/share/Trash/files/invoice", "notes.txt",
	)
	found, names := lookFor(t, home, "invoice", list{source: nodelink.SourceLocate})
	want := []string{"docs/deep/invoice.pdf", ".config/invoice", "docs/invoice march.pdf", "invoice april.pdf", "old/my invoices.txt"}
	if !slices.Equal(names, want) || found.Source != nodelink.SourceWalk || !found.Complete {
		t.Fatalf("found %q by %s, complete %v, want %q", names, found.Source, found.Complete, want)
	}
	if first := found.Files[0]; first.Name != "invoice.pdf" || first.Folder != filepath.Join(home, "docs", "deep") || first.SizeBytes != 4 || first.IsFolder || first.ChangedAt.IsZero() {
		t.Errorf("the first file is %+v", first)
	}
	if folders, names := lookFor(t, home, "docs", list{}); len(names) != 1 || !folders.Files[0].IsFolder || folders.Files[0].SizeBytes != 0 {
		t.Errorf("a folder is found as %+v", folders)
	}
}

func TestLinksAreFoundButNotFollowed(t *testing.T) {
	t.Parallel()
	home, outside := t.TempDir(), t.TempDir()
	place(t, outside, "secret plan.txt")
	if err := os.Symlink(outside, filepath.Join(home, "plan elsewhere")); err != nil {
		t.Skip("this computer makes no links")
	}
	if found, names := lookFor(t, home, "plan", list{}); !slices.Equal(names, []string{"plan elsewhere"}) || found.Files[0].IsFolder || found.Files[0].SizeBytes != 0 {
		t.Fatalf("found %+v", found)
	}
}

func TestAFolderThatMakesMacOSAskIsLeftAlone(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	place(t, home, "Documents/plan.txt", "Documents old/plan.txt")
	found, names := lookFor(t, home, "plan", list{})
	if !slices.Equal(names, []string{"Documents old/plan.txt"}) || found.Complete {
		t.Fatalf("a walk found %q, complete %v", names, found.Complete)
	}
	wanted, err := wishFor("plan")
	if err != nil {
		t.Fatal(err)
	}
	caught := newCatch(wanted, home, []string{filepath.Join(home, "Documents")})
	caught.take(filepath.Join(home, "Documents", "plan.txt"))
	files, _ := caught.files(t.Context())
	if len(files) != 1 || files[0].Name != "plan.txt" || !files[0].ChangedAt.IsZero() || files[0].SizeBytes != 0 {
		t.Fatalf("what Spotlight names there = %+v", files)
	}
}

func TestManyFilesAreCutAndSayingSo(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	files := []string{}
	for index := range 700 {
		files = append(files, fmt.Sprintf("photos/my photo %03d.jpg", index))
	}
	place(t, home, append(files, "zz/photo.jpg")...)
	found, names := lookFor(t, home, "photo", list{})
	if len(names) != nodelink.MostFoundFiles || found.Complete || names[0] != "zz/photo.jpg" {
		t.Fatalf("found %d files, complete %v, first %q", len(names), found.Complete, names[0])
	}
}

func TestAWalkEndsInTime(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	place(t, home, "a/plan.txt")
	wanted, err := wishFor("plan")
	if err != nil {
		t.Fatal(err)
	}
	over, cancel := context.WithCancel(t.Context())
	cancel()
	if err := walk(over, newCatch(wanted, home, nil)); err == nil {
		t.Fatal("a walk without time says it saw everything")
	}
	if found := search(t.Context(), newCatch(wanted, filepath.Join(home, "gone"), nil), list{}); found.Complete || found.Files == nil {
		t.Fatalf("a home that is gone = %+v", found)
	}
}

func TestARequestIsChecked(t *testing.T) {
	t.Parallel()
	for _, body := range []string{`{"query":"a"}`, `{"query":3}`, `{"query":"` + strings.Repeat("a", 300) + `"}`} {
		if _, err := Handle(t.Context(), []byte(body), nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s = %v, want invalid", body, err)
		}
	}
}
