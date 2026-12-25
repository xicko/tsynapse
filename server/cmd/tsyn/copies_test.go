package main

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/node/copies"
)

func TestACopyOnAnotherComputerBringsBackTheHub(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	const letter = "the content of a file"
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	if listed, err := tsyn(t, emptyHub(t), "copies"); err != nil || listed != "" {
		t.Fatalf("copies = %q, %v", listed, err)
	}
	old := emptyHub(t)
	address, stop := startHub(t, old)
	file := upload(t, address, letter)
	stop()

	base, err := copies.Folder()
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.MustParse("0197c0de-0000-7000-8000-000000000001")
	folder := filepath.Join(base, id.String())
	err = withCopies(id, func(vault *backup.Vault) error {
		_, err := vault.Save(t.Context(), placeOf(old), backup.Request{Version: "test", Now: time.Now()})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if listed, err := tsyn(t, old, "copies"); err != nil || !strings.Contains(listed, "complete") || !strings.Contains(listed, id.String()) {
		t.Fatalf("copies = %q, %v", listed, err)
	}
	if _, err := tsyn(t, old, "copies", "--export", "tsynapse-2001-01-01T000000Z.tar"); err == nil || !strings.Contains(err.Error(), "no backup with this name") {
		t.Errorf("export of an unknown copy = %v", err)
	}
	var exported bytes.Buffer
	if err := run(t.Context(), []string{"copies", "--export", "newest"}, strings.NewReader(""), &exported); err != nil {
		t.Fatal(err)
	}

	server := emptyHub(t)
	useSettings(t, server)
	if err := run(t.Context(), []string{"restore"}, &exported, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	address, _ = startHub(t, server)
	if content := call(t, http.MethodGet, address+"/api/v1/files/"+file+"/content", "", nil); string(content) != letter {
		t.Errorf("the file has %q", content)
	}

	contents, err := filepath.Glob(filepath.Join(folder, "contents", "*"))
	if err != nil || len(contents) != 1 {
		t.Fatalf("contents %q, %v", contents, err)
	}
	if err := os.Remove(contents[0]); err != nil {
		t.Fatal(err)
	}
	if listed, err := tsyn(t, old, "copies"); err != nil || !strings.Contains(listed, "files are missing") {
		t.Fatalf("copies = %q, %v", listed, err)
	}
	if _, err := tsyn(t, old, "copies", "--export", "newest"); err == nil {
		t.Error("a copy without its files counts as the newest complete one")
	}
}
