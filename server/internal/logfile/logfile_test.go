package logfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestALogKeepsOnlyItsNewestPart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.log")
	log, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const writers, entries = 8, 500
	padding := strings.Repeat("x", 1000)
	var group sync.WaitGroup
	for writer := range writers {
		group.Go(func() {
			for entry := range entries {
				if _, err := fmt.Fprintf(log, "%d-%d %s\n", writer, entry, padding); err != nil {
					t.Error(err)
				}
			}
		})
	}
	group.Wait()
	if _, err := log.Write([]byte("the last entry\n")); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{path, path + previousSuffix} {
		content, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if len(content) == 0 || len(content) > limit {
			t.Errorf("%s has %d bytes", name, len(content))
		}
		for line := range strings.Lines(string(content)) {
			if !strings.HasSuffix(line, padding+"\n") && line != "the last entry\n" {
				t.Fatalf("a torn line: %.40q", line)
			}
		}
	}
	if content, err := os.ReadFile(path); err != nil || !strings.HasSuffix(string(content), "the last entry\n") {
		t.Fatalf("the newest entry is missing, %v", err)
	}
	if entries, err := os.ReadDir(filepath.Dir(path)); err != nil || len(entries) != 2 {
		t.Fatalf("files = %v, %v, want two", entries, err)
	}
}

func TestALogGoesOnAfterARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.log")
	for _, entry := range []string{"first\n", "second\n"} {
		log, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := log.Write([]byte(entry)); err != nil {
			t.Fatal(err)
		}
		if err := log.Close(); err != nil {
			t.Fatal(err)
		}
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != "first\nsecond\n" {
		t.Fatalf("content = %q, %v", content, err)
	}
	if information, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && information.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, %v", information.Mode(), err)
	}
}

func TestALargeEntryAfterARestartStillRotates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.log")
	if err := os.WriteFile(path, make([]byte, limit), 0o600); err != nil {
		t.Fatal(err)
	}
	log, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	if _, err := log.Write([]byte("new\n")); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != "new\n" {
		t.Fatalf("content = %q, %v", content, err)
	}
}

func TestALogThatCouldNotBeOpenedOnceGoesOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.log")
	if err := os.WriteFile(path, make([]byte, limit), 0o600); err != nil {
		t.Fatal(err)
	}
	log, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	inTheWay := filepath.Join(path+previousSuffix, "a folder")
	if err := errors.Join(os.MkdirAll(inTheWay, 0o700), os.Remove(path), os.Mkdir(path, 0o700)); err != nil {
		t.Fatal(err)
	}
	if _, err := log.Write([]byte("lost\n")); err == nil {
		t.Fatal("wrote to a log that cannot be opened")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	for _, entry := range []string{"first\n", "second\n"} {
		if _, err := log.Write([]byte(entry)); err != nil {
			t.Fatal(err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != "first\nsecond\n" {
		t.Fatalf("content = %q, %v", content, err)
	}
}
