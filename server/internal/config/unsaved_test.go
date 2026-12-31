package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
)

var ofThisComputer = []string{
	"ENV", "LISTEN", "DATABASE_URL", "TAILSCALE_SOCKET", "WEB_DIR", "PROGRAMS_DIR", "MAC_APPS_DIR", "FILES_DIR",
	"CREDENTIALS_DIR", "FCM_CREDENTIALS_FILE",
}

func hubWith(t *testing.T, values map[string]string) Hub {
	t.Helper()
	wanted := map[string]string{"TSYN_DATABASE_URL": "postgres://hub"}
	for name, value := range values {
		wanted["TSYN_"+name] = value
	}
	hub, err := env.ParseAsWithOptions[Hub](env.Options{Prefix: prefix, Environment: wanted})
	if err != nil {
		t.Fatal(err)
	}
	return hub
}

func TestWhatABackupDoesNotHoldIsNamedWithoutItsValue(t *testing.T) {
	t.Parallel()
	if names := hubWith(t, nil).Unsaved(); len(names) != 0 {
		t.Fatalf("Unsaved() = %q for a hub with nothing of its own", names)
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "firebase.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	hub := hubWith(t, map[string]string{"ALLOWED_LOGINS": "me@example.com", "NTFY_TOKEN": "a-secret", "CREDENTIALS_DIR": folder})
	want := []string{"TSYN_ALLOWED_LOGINS", "TSYN_NTFY_TOKEN", "the key for push messages in credentials"}
	if names := hub.Unsaved(); !slices.Equal(names, want) {
		t.Fatalf("Unsaved() = %q, want %q", names, want)
	}
}

func TestEverySettingThatARestoreMissesIsNamed(t *testing.T) {
	t.Parallel()
	values := map[string]string{
		"ALLOWED_LOGINS": "me@example.com", "ALLOWED_TAGS": "tag:hub", "ALLOWED_HOSTS": "hub.example", "ALLOWED_ORIGINS": "https://app.example",
		"APP_ALIASES": "org.example.other:org.example.app", "TRUSTED_NODES": "terminal:nTESTa1CNTRL", "TRUST_FROM": "phones", "NTFY_URL": "https://ntfy.example", "NTFY_TOPIC": "topic",
		"NTFY_TOKEN": "a-secret", "NTFY_MIRRORED": NtfyAllMirrored, "NOTIFICATION_RETENTION": (365 * 24 * time.Hour).String(), "LOG_LEVEL": "debug",
		"MAP_PLACES_URL": NoMapServer, "MAP_ROUTES_URL": NoMapServer,
	}
	named := hubWith(t, values).Unsaved()
	for setting := range reflect.TypeFor[Hub]().Fields() {
		name, _, _ := strings.Cut(setting.Tag.Get("env"), ",")
		if !slices.Contains(ofThisComputer, name) && !slices.Contains(named, prefix+name) {
			t.Errorf("a restored hub without %s%s does not hear that it is missing", prefix, name)
		}
	}
}
