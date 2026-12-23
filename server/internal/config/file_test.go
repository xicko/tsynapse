package config

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSettingsSurviveTheirFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.env")
	want := map[string]string{
		"TSYN_HUB_URL":     "http://hub.example.ts.net:7420",
		"TSYN_AGENT_ROOTS": "/home/me/My Code,/srv/a=b",
		"TSYN_LOG_LEVEL":   "",
	}
	if err := WriteFile(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("ReadFile() = %v, %v, want %v", got, err, want)
	}
	node, err := LoadNodeFrom(got)
	if err != nil || node.HubURL != want["TSYN_HUB_URL"] || len(node.AgentRoots) != 2 {
		t.Fatalf("LoadNodeFrom() = %+v, %v", node, err)
	}
}

func TestAWrittenFileIsPrivateAlsoWhenItReplacesAnother(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no permission bits")
	}
	path := filepath.Join(t.TempDir(), "node.env")
	for _, left := range []string{path, path + ".new"} {
		if err := os.WriteFile(left, []byte("TSYN_OLD=1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := WriteFile(path, map[string]string{"TSYN_HUB_URL": "http://hub"}); err != nil {
		t.Fatal(err)
	}
	information, err := os.Stat(path)
	if err != nil || information.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, %v, want 0600", information.Mode(), err)
	}
}

func TestAFileThatOthersCanReadIsRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no permission bits")
	}
	path := filepath.Join(t.TempDir(), "node.env")
	if err := os.WriteFile(path, []byte("TSYN_HUB_URL=http://hub\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil || !strings.Contains(err.Error(), "chmod 600") {
		t.Fatalf("ReadFile() = %v, want advice", err)
	}
}

func TestSettingsLines(t *testing.T) {
	values, err := parseLines("\n# mine\n TSYN_A = b c \r\nTSYN_URL=http://x?y=z\n")
	if err != nil || !maps.Equal(values, map[string]string{"TSYN_A": "b c", "TSYN_URL": "http://x?y=z"}) {
		t.Fatalf("parseLines() = %v, %v", values, err)
	}
	for name, content := range map[string]string{
		"no value":        "TSYN_A=1\nTSYN_B\n",
		"another program": "TSYN_A=1\nPATH=/tmp\n",
		"export":          "TSYN_A=1\nexport TSYN_B=1\n",
		"twice":           "TSYN_A=1\nTSYN_A=2\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseLines(content); err == nil || !strings.Contains(err.Error(), "line 2") {
				t.Fatalf("parseLines() = %v, want a problem in line 2", err)
			}
		})
	}
}

func TestAValueWithALineBreakIsNotWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.env")
	err := WriteFile(path, map[string]string{"TSYN_HUB_URL": "http://hub\nTSYN_NODE_CAPABILITIES=terminal"})
	if err == nil {
		t.Fatal("a second setting got in through the value of the first")
	}
}

func TestOnlyTheFileCounts(t *testing.T) {
	t.Setenv("TSYN_NODE_CAPABILITIES", "terminal")
	node, err := LoadNodeFrom(map[string]string{"TSYN_HUB_URL": "http://hub"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(node.Capabilities, ",") != "battery,wake,adb" {
		t.Fatalf("capabilities = %v, want the defaults", node.Capabilities)
	}
}
