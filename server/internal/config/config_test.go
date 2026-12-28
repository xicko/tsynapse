package config

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestLoadHub(t *testing.T) {
	cases := map[string]struct {
		environment map[string]string
		valid       bool
	}{
		"production on a tailnet address": {
			map[string]string{"TSYN_LISTEN": "100.64.0.1:7420", "TSYN_ALLOWED_LOGINS": "me@example.com"}, true,
		},
		"production on its own tailnet address": {
			map[string]string{"TSYN_LISTEN": "tailscale:7420", "TSYN_ALLOWED_LOGINS": "me@example.com"}, true,
		},
		"development on its tailnet address": {
			map[string]string{"TSYN_ENV": "development", "TSYN_LISTEN": "tailscale:7420"}, false,
		},
		"another name": {
			map[string]string{"TSYN_LISTEN": "hub.example.ts.net:7420", "TSYN_ALLOWED_LOGINS": "me@example.com"}, false,
		},
		"development on loopback":   {map[string]string{"TSYN_ENV": "development"}, true},
		"production without logins": {map[string]string{}, false},
		"every interface": {
			map[string]string{"TSYN_LISTEN": "0.0.0.0:7420", "TSYN_ALLOWED_LOGINS": "me@example.com"}, false,
		},
		"development off loopback": {
			map[string]string{"TSYN_ENV": "development", "TSYN_LISTEN": "100.64.0.1:7420"}, false,
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TSYN_DATABASE_URL", "postgres://localhost/tsynapse")
			for key, value := range testCase.environment {
				t.Setenv(key, value)
			}
			_, err := LoadHub()
			if (err == nil) != testCase.valid {
				t.Fatalf("LoadHub() error = %v, want valid = %v", err, testCase.valid)
			}
		})
	}
}

func TestLoadHubReadsAppAliases(t *testing.T) {
	for name, test := range map[string]struct {
		setting string
		want    AppAliases
	}{
		"nothing":             {"", nil},
		"two copies":          {"org.sample.torch:com.example.chat,net.invented.ruler:com.example.chat", AppAliases{"org.sample.torch": "com.example.chat", "net.invented.ruler": "com.example.chat"}},
		"two apps":            {"org.sample.torch:com.example.chat,net.invented.ruler:com.example.mail", AppAliases{"org.sample.torch": "com.example.chat", "net.invented.ruler": "com.example.mail"}},
		"spaces and case":     {" Org.Sample.Torch : com.example.Chat ,\n net.invented.ruler:COM.example.chat ", AppAliases{"org.sample.torch": "com.example.Chat", "net.invented.ruler": "com.example.Chat"}},
		"the same pair twice": {"org.sample.torch:com.example.chat,ORG.sample.torch:com.example.CHAT", AppAliases{"org.sample.torch": "com.example.chat"}},
	} {
		t.Run(name, func(t *testing.T) {
			hub, err := loadWithAliases(t, test.setting)
			if err != nil || !maps.Equal(hub.AppAliases, test.want) {
				t.Fatalf("LoadHub() read %v, %v, want %v", hub.AppAliases, err, test.want)
			}
		})
	}
}

func TestLoadHubRefusesBrokenAppAliases(t *testing.T) {
	for name, test := range map[string]struct{ setting, problem string }{
		"no app":             {"org.sample.torch:", "is not an alias:app pair"},
		"blank app":          {"org.sample.torch: ", "is not an alias:app pair"},
		"no alias":           {":com.example.chat", "is not an alias:app pair"},
		"no separator":       {"org.sample.torch", "is not an alias:app pair"},
		"three names":        {"org.sample.torch:com.example.chat:com.example.mail", "is not an alias:app pair"},
		"trailing comma":     {"org.sample.torch:com.example.chat,", "is not an alias:app pair"},
		"itself":             {"com.example.chat:com.example.chat", "is an alias of itself"},
		"itself in capitals": {"com.example.chat: COM.Example.Chat", "is an alias of itself"},
		"chain":              {"org.sample.torch:net.invented.ruler,net.invented.ruler:com.example.chat", "is itself an alias"},
		"chain backwards":    {"net.invented.ruler:com.example.chat,org.sample.torch:Net.Invented.Ruler", "is itself an alias"},
		"circle":             {"org.sample.torch:com.example.chat,com.example.chat:org.sample.torch", "is itself an alias"},
		"two apps":           {"org.sample.torch:com.example.chat,Org.sample.torch:com.example.mail", "is an alias of both"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := loadWithAliases(t, test.setting)
			if err == nil || !strings.Contains(err.Error(), "TSYN_APP_ALIASES") || !strings.Contains(err.Error(), test.problem) {
				t.Fatalf("LoadHub() = %v, want TSYN_APP_ALIASES and %q", err, test.problem)
			}
		})
	}
}

func loadWithAliases(t *testing.T, setting string) (Hub, error) {
	t.Helper()
	t.Setenv("TSYN_ENV", "development")
	t.Setenv("TSYN_DATABASE_URL", "postgres://localhost/tsynapse")
	t.Setenv("TSYN_APP_ALIASES", setting)
	return LoadHub()
}

func TestANodeStaysAwakeUnlessItsOwnerSaysNo(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "http://hub.test")
	if settings, err := LoadNode(); err != nil || !settings.StayAwake {
		t.Fatalf("LoadNode() = %v, %v", settings.StayAwake, err)
	}
	t.Setenv("TSYN_NODE_STAY_AWAKE", "false")
	if settings, err := LoadNode(); err != nil || settings.StayAwake {
		t.Fatalf("LoadNode() = %v, %v, want the choice of the owner", settings.StayAwake, err)
	}
}

func TestCapabilitiesWrittenByHandAreRead(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "http://hub.test")
	t.Setenv("TSYN_NODE_CAPABILITIES", "battery, Terminal,filez,")
	settings, err := LoadNode()
	if err != nil || !settings.Allows("battery") || !settings.Allows("terminal") {
		t.Fatalf("LoadNode() allows %q, %v", settings.Capabilities, err)
	}
	if unknown := settings.UnknownCapabilities(); !slices.Equal(unknown, []string{"filez"}) {
		t.Fatalf("UnknownCapabilities() = %q, want only the wrong word", unknown)
	}
}

func TestANodeOffersToKeepBackupsUnlessItsOwnerSaysNo(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "http://hub.test")
	t.Setenv("TSYN_NODE_CAPABILITIES", "battery")
	if settings, err := LoadNode(); err != nil || !settings.Allows("backup") {
		t.Fatalf("LoadNode() = %v, %v", settings.KeepBackups, err)
	}
	t.Setenv("TSYN_NODE_KEEP_BACKUPS", "false")
	if settings, err := LoadNode(); err != nil || settings.Allows("backup") {
		t.Fatalf("LoadNode() = %v, %v, want the choice of the owner", settings.KeepBackups, err)
	}
}

func TestLoadNodeReadsWhereFilesLand(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "http://hub.test")
	settings, err := LoadNode()
	if err != nil || settings.ReceiveDir != "" || settings.ReceivePort != 0 {
		t.Fatalf("receiving is set to %q and %d without a setting, %v", settings.ReceiveDir, settings.ReceivePort, err)
	}
	t.Setenv("TSYN_RECEIVE_DIR", "/srv/received")
	t.Setenv("TSYN_RECEIVE_PORT", "7430")
	settings, err = LoadNode()
	if err != nil || settings.ReceiveDir != "/srv/received" || settings.ReceivePort != 7430 {
		t.Fatalf("receiving is set to %q and %d, %v", settings.ReceiveDir, settings.ReceivePort, err)
	}
	t.Setenv("TSYN_RECEIVE_PORT", "70000")
	if _, err := LoadNode(); err == nil {
		t.Fatal("a port that does not exist was accepted")
	}
}

func TestANodeReadsNothingPrivateUnlessItIsToldTo(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "http://127.0.0.1:7420")
	node, err := LoadNode()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"battery", "wake", "adb"}; !slices.Equal(node.Capabilities, want) {
		t.Fatalf("a node starts with %v, want %v", node.Capabilities, want)
	}
}

func TestAWrongValueNamesItsSetting(t *testing.T) {
	t.Setenv("TSYN_DATABASE_URL", "postgres://hub")
	t.Setenv("TSYN_NOTIFICATION_RETENTION", "30d")
	t.Setenv("TSYN_LOG_LEVEL", "loud")
	_, err := LoadHub()
	if err == nil || !strings.Contains(err.Error(), "TSYN_NOTIFICATION_RETENTION: ") || !strings.Contains(err.Error(), "TSYN_LOG_LEVEL: ") {
		t.Errorf("LoadHub() = %v", err)
	}
	_, err = LoadNodeFrom(map[string]string{"TSYN_HUB_URL": "http://hub.example.ts.net:7420", "TSYN_RECEIVE_PORT": "many"})
	if err == nil || !strings.Contains(err.Error(), "TSYN_RECEIVE_PORT: ") {
		t.Errorf("LoadNodeFrom() = %v", err)
	}
}
