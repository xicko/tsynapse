//go:build darwin || linux

package agenttest

import (
	"cmp"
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

const (
	withoutOption = ".withoutoption"
	deafOption    = ".deafoption"
	deafProtocol  = ".deafprotocol"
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

func (c *Computer) CodexWithoutOption() {
	c.t.Helper()
	Write(c.t, c.Program("codex"+withoutOption), "")
}

func (c *Computer) CodexIgnoresTheOption() {
	c.t.Helper()
	Write(c.t, c.Program("codex"+deafOption), "")
}

func (c *Computer) CodexIgnoresTheProtocol() {
	c.t.Helper()
	Write(c.t, c.Program("codex"+deafProtocol), "")
}

func hasMark(kind string) bool {
	folder, name := filepath.Split(os.Args[0])
	_, err := fs.Stat(os.DirFS(folder), name+kind)
	return err == nil
}

func trustGiven(arguments []string) map[string]string {
	if len(arguments) == 0 || hasMark(deafOption) {
		return nil
	}
	return trustFrom(arguments[1])
}

func (c *fakeCodex) refusesTrust(config map[string]json.RawMessage) string {
	if hasMark(deafProtocol) {
		return ""
	}
	for _, level := range trustAsked(config) {
		if level != "trusted" && level != "untrusted" {
			return "failed to load configuration: unknown variant `" + level + "`, expected `trusted` or `untrusted`"
		}
	}
	return ""
}

func trustAsked(config map[string]json.RawMessage) map[string]string {
	if len(config["projects"]) == 0 || hasMark(deafProtocol) {
		return nil
	}
	var projects map[string]struct {
		Level string `json:"trust_level"`
	}
	must(json.Unmarshal(config["projects"], &projects))
	asked := map[string]string{}
	for folder, project := range projects {
		asked[folder] = project.Level
	}
	return asked
}

func savedSettings(directory string) string {
	saved, err := fs.ReadFile(os.DirFS(directory), "config.toml")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		must(err)
	}
	return string(saved)
}

func (c *fakeCodex) settings(params codexParams) map[string]any {
	decisions := trustFrom(savedSettings(homeOf(".codex")))
	maps.Copy(decisions, c.trust)
	projects := map[string]any{}
	for folder, level := range decisions {
		projects[folder] = map[string]string{"trust_level": level}
	}
	settings := codexMCPSettings()
	settings["projects"] = projects
	answer := map[string]any{"config": settings}
	if !params.Layers {
		return answer
	}
	layers := []map[string]any{{"name": map[string]string{"type": "user"}}}
	for folder := params.Folder; folder != filepath.Dir(folder); folder = filepath.Dir(folder) {
		if _, err := fs.Stat(os.DirFS(folder), projectHelper); err != nil {
			continue
		}
		layer := map[string]any{"name": map[string]string{"type": "project"}}
		if cmp.Or(decisions[folder], decisions[params.Folder]) != "trusted" {
			layer["disabledReason"] = folder + " is not trusted"
		}
		layers = append(layers, layer)
	}
	answer["layers"] = layers
	return answer
}

func (c *fakeCodex) trustProject(directory string, params codexParams) {
	saved := savedSettings(directory)
	decisions := trustFrom(saved)
	maps.Copy(decisions, c.trust)
	maps.Copy(decisions, trustAsked(params.Config))
	if decisions[params.Folder] == "" && params.Sandbox != "read-only" {
		decisions[params.Folder] = "trusted"
		settings, err := os.OpenRoot(directory)
		must(err)
		must(settings.WriteFile("config.toml", []byte(saved+TrustEntry(params.Folder)), 0o600))
	}
	for folder := params.Folder; folder != filepath.Dir(folder); folder = filepath.Dir(folder) {
		decision := cmp.Or(decisions[folder], decisions[params.Folder])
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
