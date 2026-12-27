package main

import (
	"archive/tar"
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/config"
)

func tsyn(t *testing.T, settings config.Hub, arguments ...string) (string, error) {
	t.Helper()
	var output bytes.Buffer
	useSettings(t, settings)
	err := run(t.Context(), arguments, strings.NewReader(""), &output)
	return strings.TrimSpace(output.String()), err
}

func TestABackupThatTheHubKeepsIsRestoredByItsName(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	const letter = "the content of a file"
	settings := emptyHub(t)
	address, stop := startHub(t, settings)
	file := upload(t, address, letter)
	stop()

	name, err := tsyn(t, settings, "backup", "--keep", "before-update")
	if err != nil || !strings.HasSuffix(name, "-before-update.tar") {
		t.Fatalf("backup --keep = %q, %v", name, err)
	}
	if listed, err := tsyn(t, settings, "backups"); err != nil || !strings.HasPrefix(listed, name+" ") {
		t.Fatalf("backups = %q, %v", listed, err)
	}
	if err := os.Remove(filepath.Join(settings.FilesDir, file)); err != nil {
		t.Fatal(err)
	}
	if _, err := tsyn(t, settings, "restore", "--kept", "tsynapse-2001-01-01T000000Z.tar", "--replace"); err == nil || !strings.Contains(err.Error(), "no backup with this name") {
		t.Errorf("restore of an unknown backup = %v", err)
	}
	if _, err := tsyn(t, settings, "restore", "--kept", name, "--replace"); err != nil {
		t.Fatal(err)
	}
	address, _ = startHub(t, settings)
	if content := call(t, http.MethodGet, address+"/api/v1/files/"+file+"/content", "", nil); string(content) != letter {
		t.Errorf("the file has %q", content)
	}
}

func TestTheSizeOfABackupIsKnownBefore(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	settings := emptyHub(t)
	address, stop := startHub(t, settings)
	upload(t, address, strings.Repeat("a file ", 1000))
	stop()
	printed, err := tsyn(t, settings, "backup", "--size")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := strconv.Atoi(printed)
	if err != nil {
		t.Fatal(err)
	}
	var saved bytes.Buffer
	useSettings(t, settings)
	if err := run(t.Context(), []string{"backup"}, strings.NewReader(""), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Len() > expected || expected < 7000 {
		t.Fatalf("a backup has %d bytes, %d were expected", saved.Len(), expected)
	}
	if _, err := tsyn(t, settings, "backup", "--size", "stray"); err == nil {
		t.Error("a stray argument was taken")
	}
	if err := run(t.Context(), []string{"backup", "--help"}, strings.NewReader(""), io.Discard); err != nil {
		t.Errorf("backup --help = %v", err)
	}
}

func TestABackupThatIsTooNewSaysWhatToDo(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	settings := emptyHub(t)
	const manifest = `{"format": 99, "version": "2999-01-01-later"}`
	var saved bytes.Buffer
	archive := tar.NewWriter(&saved)
	if err := archive.WriteHeader(&tar.Header{Name: "backup.json", Mode: 0o600, Size: int64(len(manifest))}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(archive, manifest); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	useSettings(t, settings)
	err := run(t.Context(), []string{"restore"}, &saved, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "2999-01-01-later. Nothing was changed. Update the hub") {
		t.Errorf("restore = %v", err)
	}
}
