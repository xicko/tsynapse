package push

import (
	"bytes"
	"cmp"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
)

func TestAWrongSettingStopsTheHub(t *testing.T) {
	t.Parallel()
	fake := newFakeFCM(t)
	for name, testCase := range map[string]struct {
		settings config.Hub
		want     string
	}{
		"no such file":  {config.Hub{FCMCredentialsFile: filepath.Join(t.TempDir(), "none")}, "TSYN_FCM_CREDENTIALS_FILE"},
		"not JSON":      {config.Hub{FCMCredentialsFile: writeFile(t, "secret-content")}, "TSYN_FCM_CREDENTIALS_FILE"},
		"a person":      {config.Hub{FCMCredentialsFile: fake.credentials(t, map[string]string{"type": "authorized_user"})}, "TSYN_FCM_CREDENTIALS_FILE"},
		"no project":    {config.Hub{FCMCredentialsFile: fake.credentials(t, map[string]string{"project_id": ""})}, "TSYN_FCM_CREDENTIALS_FILE"},
		"broken key":    {config.Hub{FCMCredentialsFile: fake.credentials(t, map[string]string{"private_key": "secret-content"})}, "TSYN_FCM_CREDENTIALS_FILE"},
		"only a URL":    {config.Hub{NtfyURL: "https://ntfy.example.com"}, "TSYN_NTFY_TOPIC"},
		"only a topic":  {config.Hub{NtfyTopic: "alerts"}, "TSYN_NTFY_URL"},
		"not a URL":     {config.Hub{NtfyURL: "ntfy.example.com", NtfyTopic: "alerts"}, "TSYN_NTFY_URL"},
		"broken URL":    {config.Hub{NtfyURL: "https://me:secret-content@[", NtfyTopic: "alerts"}, "TSYN_NTFY_URL"},
		"unknown proto": {config.Hub{NtfyURL: "ftp://ntfy.example.com", NtfyTopic: "alerts"}, "TSYN_NTFY_URL"},
	} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		err := New(core.Dependencies{Config: testCase.settings, Now: time.Now}).Run(ctx)
		cancel()
		if err == nil || !strings.Contains(err.Error(), testCase.want) || strings.Contains(err.Error(), "secret-content") {
			t.Errorf("%s: Run() = %v, want it to name %s", name, err, testCase.want)
		}
	}
}

func TestFindsTheKeyInTheFolderForCredentials(t *testing.T) {
	t.Parallel()
	fake := newFakeFCM(t)
	folder := t.TempDir()
	put := func(name, source string) string {
		content, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(folder, name)
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	var log bytes.Buffer
	find := func(settings config.Hub) string {
		log.Reset()
		settings.CredentialsDir = cmp.Or(settings.CredentialsDir, folder)
		return New(core.Dependencies{Config: settings, Now: time.Now, Logger: slog.New(slog.NewTextHandler(&log, nil))}).dependencies.Config.FCMCredentialsFile
	}
	put("notes.json", writeFile(t, "secret-content"))
	put("person.json", fake.credentials(t, map[string]string{"type": "authorized_user"}))
	put("key.txt", fake.credentials(t, nil))
	if found := find(config.Hub{}); found != "" || log.Len() > 0 {
		t.Fatalf("found %q without a key, log %s", found, &log)
	}
	if found := find(config.Hub{CredentialsDir: filepath.Join(folder, "none")}); found != "" || log.Len() > 0 {
		t.Fatalf("found %q without a folder, log %s", found, &log)
	}
	first := put("first.json", fake.credentials(t, nil))
	if found := find(config.Hub{}); found != first {
		t.Fatalf("found %q, want %q", found, first)
	}
	if found := find(config.Hub{FCMCredentialsFile: "named"}); found != "named" {
		t.Fatalf("found %q, want the file that was named", found)
	}
	second := put("second.json", fake.credentials(t, nil))
	if found := find(config.Hub{}); found != "" || !strings.Contains(log.String(), first) || !strings.Contains(log.String(), second) {
		t.Fatalf("found %q among two keys, log %s", found, &log)
	}
}
