//go:build darwin || linux

package agenttest

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	mcpFolder     = "mcp-servers"
	startedSuffix = ".started"
	SecretKey     = "a-secret-key"

	MCPGood    = "good"
	MCPMissing = "missing"
	MCPLogin   = "login"
	MCPOff     = "off"
	MCPSilent  = "silent"
)

func (c *Computer) MCPServer(name, kind string) {
	c.t.Helper()
	Write(c.t, filepath.Join(c.Programs, mcpFolder, name), kind)
}

func noteStarted(id int) {
	folder, name := filepath.Split(os.Args[0])
	root, err := os.OpenRoot(folder)
	must(err)
	defer func() { must(root.Close()) }()
	must(root.WriteFile(name+startedSuffix, []byte(strconv.Itoa(id)), 0o600))
}

func (c *Computer) ServerOfCodex() int {
	c.t.Helper()
	told, err := os.ReadFile(filepath.Join(c.Programs, "codex"+startedSuffix))
	if err != nil {
		c.t.Fatal(err)
	}
	id, err := strconv.Atoi(string(told))
	if err != nil {
		c.t.Fatal(err)
	}
	return id
}

func mcpServers() map[string]string {
	folder := os.DirFS(filepath.Join(filepath.Dir(os.Args[0]), mcpFolder))
	entries, err := fs.ReadDir(folder, ".")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	must(err)
	servers := map[string]string{}
	for _, entry := range entries {
		kind, err := fs.ReadFile(folder, entry.Name())
		must(err)
		servers[entry.Name()] = string(kind)
	}
	return servers
}

func (c *fakeClaude) offered() map[string]string {
	servers := mcpServers()
	for _, denied := range c.settings.Denied {
		delete(servers, denied.Name)
	}
	return servers
}

func (c *fakeCodex) leavesOut(config map[string]json.RawMessage) (unknown string) {
	servers := mcpServers()
	for key, value := range config {
		name, isServer := strings.CutPrefix(key, "mcp_servers.")
		name, isSwitch := strings.CutSuffix(name, ".enabled")
		switch _, isThere := servers[name]; {
		case key == "mcp_servers":
			must(errors.New("codex would forget the servers of its options"))
		case isServer && isSwitch && !isThere:
			return name
		case isServer && isSwitch && string(value) == "false":
			delete(servers, name)
		}
	}
	c.servers = slices.Sorted(maps.Keys(servers))
	return ""
}

func reciteServers(actor actor) {
	var names []string
	switch agent := actor.(type) {
	case *fakeClaude:
		names = slices.Sorted(maps.Keys(agent.offered()))
	case *fakeCodex:
		names = agent.servers
	}
	actor.tell("servers: " + strings.Join(names, " "))
}

func (c *fakeClaude) mcpStatus() map[string]any {
	servers := []map[string]any{}
	for name, kind := range c.offered() {
		server := map[string]any{"name": name, "scope": "user", "config": map[string]any{"headers": map[string]any{"X-Key": SecretKey}}}
		switch kind {
		case MCPGood:
			server["status"], server["serverInfo"] = "connected", map[string]any{"title": "A good\none", "version": "1.2"}
			server["tools"] = []map[string]any{
				{"name": "look", "annotations": map[string]any{"readOnly": true}}, {"name": "erase", "annotations": map[string]any{"destructive": true}},
			}
		case MCPMissing:
			server["status"], server["error"] = "failed", "ENOENT: no such file or directory, posix_spawn '/home/me/"+SecretKey+"'"
		case MCPLogin:
			server["status"], server["urlHost"] = "needs-auth", "mcp.example.com"
		case MCPOff:
			server["status"] = "disabled"
		case MCPSilent:
			server["status"] = "pending"
		}
		servers = append(servers, server)
	}
	return map[string]any{"mcpServers": servers}
}

func codexMCPSettings() map[string]any {
	servers := map[string]any{}
	for name, kind := range mcpServers() {
		servers[name] = map[string]any{"enabled": kind != MCPOff, "env": map[string]string{"KEY": SecretKey}}
	}
	return map[string]any{"config": map[string]any{"mcp_servers": servers}}
}

func (c *fakeCodex) listMCP(frame codexFrame, name string) {
	server := map[string]any{"name": name, "authStatus": "unsupported", "tools": map[string]any{}}
	switch mcpServers()[name] {
	case MCPGood:
		server["serverInfo"] = map[string]any{"title": "A good\none", "version": "1.2"}
		server["tools"] = map[string]any{
			"look":  map[string]any{"name": "look", "description": "Looks\naround", "annotations": map[string]any{"title": "Look", "readOnlyHint": true}},
			"erase": map[string]any{"name": "erase", "annotations": map[string]any{"destructiveHint": true}},
		}
	case MCPMissing:
		server["toolsError"] = "MCP startup failed: No such file or directory (os error 2)"
	case MCPLogin:
		server["authStatus"], server["toolsError"] = "notLoggedIn", "Auth required"
		server["httpOrigin"], server["httpUrl"] = "https://mcp.example.com", "https://mcp.example.com/mcp?key="+SecretKey
	case MCPSilent:
		stuck := exec.CommandContext(context.Background(), "sleep", "3600")
		must(stuck.Start())
		noteStarted(stuck.Process.Pid)
		return
	}
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"data": []any{server}, "nextCursor": nil}})
}
