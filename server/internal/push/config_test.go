package push

import (
	"context"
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
		err := New(core.Dependencies{Config: testCase.settings}).Run(ctx)
		cancel()
		if err == nil || !strings.Contains(err.Error(), testCase.want) || strings.Contains(err.Error(), "secret-content") {
			t.Errorf("%s: Run() = %v, want it to name %s", name, err, testCase.want)
		}
	}
}
