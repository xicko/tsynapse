package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWhatABackupDoesNotHoldIsNamedWithoutItsValue(t *testing.T) {
	t.Parallel()
	if names := (Hub{NtfyMirrored: NtfySomeMirrored}).Unsaved(); len(names) != 0 {
		t.Fatalf("Unsaved() = %q for a hub with nothing of its own", names)
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "firebase.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	names := Hub{AllowedLogins: []string{"me@example.com"}, NtfyToken: "a-secret", CredentialsDir: folder}.Unsaved()
	want := []string{"TSYN_ALLOWED_LOGINS", "TSYN_NTFY_TOKEN", "the key for push messages in credentials"}
	if !slices.Equal(names, want) {
		t.Fatalf("Unsaved() = %q, want %q", names, want)
	}
}
