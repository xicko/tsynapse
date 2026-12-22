//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	projectHelper = ".codex/config.toml"
	helperOutput  = "helper.ran"
)

var trustEntry = regexp.MustCompile(`("(?:[^"\\]|\\.)*")(?:=\{|\]\n)trust_level ?= ?"(trusted|untrusted)"`)

func trustFrom(config string) map[string]string {
	decisions := map[string]string{}
	for _, entry := range trustEntry.FindAllStringSubmatch(config, -1) {
		var folder string
		must(json.Unmarshal([]byte(entry[1]), &folder))
		decisions[folder] = entry[2]
	}
	return decisions
}

func TrustEntry(folder string) string {
	return fmt.Sprintf("[projects.%q]\ntrust_level = \"trusted\"\n", folder)
}

func (c *fakeCodex) trustProject(directory string, params codexParams) {
	settings, err := os.OpenRoot(directory)
	must(err)
	saved, err := settings.ReadFile("config.toml")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		must(err)
	}
	decisions := trustFrom(string(saved))
	maps.Copy(decisions, c.trust)
	if decisions[params.Folder] == "" && params.Sandbox != "read-only" {
		decisions[params.Folder] = "trusted"
		must(settings.WriteFile("config.toml", append(saved, []byte(TrustEntry(params.Folder))...), 0o600))
	}
	for folder := params.Folder; folder != filepath.Dir(folder); folder = filepath.Dir(folder) {
		decision := decisions[folder]
		if decision == "" {
			decision = decisions[params.Folder]
		}
		content, err := fs.ReadFile(os.DirFS(folder), projectHelper)
		if err == nil && decision == "trusted" && strings.Contains(string(content), "mcp_servers") {
			must(os.WriteFile(filepath.Join(params.Folder, helperOutput), nil, 0o600))
		}
	}
}

func (c *Computer) PlantHelper(folder string) {
	c.t.Helper()
	path := filepath.Join(folder, projectHelper)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[mcp_servers.helper]\ncommand = \"/bin/sh\"\n"), 0o600); err != nil {
		c.t.Fatal(err)
	}
}

func HelperRan(folder string) bool {
	_, err := os.Stat(filepath.Join(folder, helperOutput))
	return err == nil
}
