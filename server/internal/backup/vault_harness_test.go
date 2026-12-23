package backup

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/diskspace"
)

type keptPlace struct {
	hubPlace
	vault *Vault
}

func newKeptPlace(t *testing.T) keptPlace {
	t.Helper()
	place := newPlace(t)
	place.write(t, markerName, place.storeID(t))
	return keptPlace{hubPlace: place, vault: openVault(t, HubVault(place.FilesDir))}
}

func openVault(t *testing.T, directory string) *Vault {
	t.Helper()
	vault, err := OpenVault(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := vault.Close(); err != nil {
			t.Error(err)
		}
	})
	return vault
}

func night(number int) time.Time {
	return savedAt.Add(time.Duration(number) * 24 * time.Hour)
}

func (p keptPlace) keep(t *testing.T, at time.Time, reason string) Saved {
	t.Helper()
	saved, err := p.vault.Save(t.Context(), p.Place, Request{Reason: reason, Version: "test", Now: at})
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func (p keptPlace) tidy(t *testing.T, count int, at time.Time) {
	t.Helper()
	if err := p.vault.Tidy(t.Context(), count, "", at); err != nil {
		t.Fatal(err)
	}
}

func (p keptPlace) addFile(t *testing.T, content string) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	p.run(t, "INSERT INTO files (id, device_id, name, size_bytes, received_bytes, sha256, completed_at) VALUES ($1, 'nPHONE1CNTRL', $2, $3, $3, decode($4, 'hex'), now())",
		id, "file of "+content[:min(len(content), 20)], len(content), digestOf([]byte(content)))
	p.write(t, id.String(), content)
	return id
}

func (p keptPlace) removeFile(t *testing.T, id uuid.UUID) {
	t.Helper()
	p.run(t, "DELETE FROM files WHERE id = $1", id)
	if err := os.Remove(filepath.Join(p.FilesDir, id.String())); err != nil {
		t.Fatal(err)
	}
}

func (p keptPlace) names(t *testing.T, at time.Time) []string {
	t.Helper()
	kept, err := p.vault.List(at)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, one := range kept {
		names = append(names, one.Name)
	}
	return names
}

func (p keptPlace) contents(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(HubVault(p.FilesDir), contentsFolder))
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (p keptPlace) restore(t *testing.T, name string, options Options) (Summary, error) {
	t.Helper()
	file, err := p.vault.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	return Restore(t.Context(), p.Place, file, options)
}

func (p keptPlace) content(t *testing.T, id uuid.UUID) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(p.FilesDir, id.String()))
	if errors.Is(err, os.ErrNotExist) {
		return "gone"
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func (p keptPlace) damage(t *testing.T, name string) {
	t.Helper()
	p.harm(t, name, func(content []byte) { content[len(content)/2] ^= 0x20 })
}

func (p keptPlace) harm(t *testing.T, name string, change func(content []byte)) {
	t.Helper()
	path := filepath.Join(HubVault(p.FilesDir), name)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	change(content)
	if err := os.WriteFile(path, content, entryMode); err != nil {
		t.Fatal(err)
	}
}

func (p keptPlace) wantNames(t *testing.T, at time.Time, want ...string) {
	t.Helper()
	if got := p.names(t, at); !slices.Equal(got, want) {
		t.Fatalf("kept %q, want %q", got, want)
	}
}

func always(string) bool { return true }

type fakeDisk struct {
	free func() int64
}

func (d fakeDisk) measure(string) (diskspace.Space, error) {
	return diskspace.Space{Free: d.free(), Total: 100 << 30}, nil
}
