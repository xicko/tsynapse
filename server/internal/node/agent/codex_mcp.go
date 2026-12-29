package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	readCodexSettings = "config/read"
	listCodexServers  = "mcpServerStatus/list"
	codexLogsIn       = "mcpServer/oauth/login"
	codexLoggedIn     = "mcpServer/oauthLogin/completed"
)

var codexServerName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type codexMCPSettings struct {
	Config struct {
		Servers map[string]struct {
			IsEnabled *bool `json:"enabled"`
		} `json:"mcp_servers"`
		Plugins map[string]struct {
			IsEnabled *bool `json:"enabled"`
		} `json:"plugins"`
	} `json:"config"`
}

type codexMCPServer struct {
	Name     string `json:"name"`
	PluginID string `json:"pluginId"`
	Origin   string `json:"httpOrigin"`
	Login    string `json:"authStatus"`
	Problem  string `json:"toolsError"`
	Info     *struct {
		Title   string `json:"title"`
		Version string `json:"version"`
	} `json:"serverInfo"`
	Tools map[string]struct {
		Name  string `json:"name"`
		Title string `json:"title"`
		About string `json:"description"`
		Hints struct {
			Title       string `json:"title"`
			ReadOnly    bool   `json:"readOnlyHint"`
			Destructive bool   `json:"destructiveHint"`
		} `json:"annotations"`
	} `json:"tools"`
}

func isOn(enabled *bool) bool {
	return enabled == nil || *enabled
}

func (codex) mcpServers(ctx context.Context, program, directory string, off []string, patience mcpPatience) ([]nodelink.AgentMCPServer, error) {
	found := map[string]nodelink.AgentMCPServer{}
	err := visitCodex(ctx, visit{program: program, folder: directory, patience: patience.start, hasOthers: true}, nil, func(asked probe) error {
		var settings codexMCPSettings
		if err := asked.call(2, readCodexSettings, struct{}{}, &settings); err != nil {
			return err
		}
		questions := settings.questions(found, off)
		return asked.gather(3, listCodexServers, questions, func(result json.RawMessage) {
			var answer struct {
				Servers []codexMCPServer `json:"data"`
			}
			if json.Unmarshal(result, &answer) != nil {
				return
			}
			for _, server := range answer.Servers {
				if known, isKnown := found[server.Name]; !isKnown || known.State == nodelink.MCPStarting {
					found[server.Name] = server.told()
				}
			}
		})
	})
	if err != nil {
		return nil, err
	}
	servers := make([]nodelink.AgentMCPServer, 0, len(found))
	for _, server := range found {
		if server.State == nodelink.MCPStarting {
			server.State, server.Reason = nodelink.MCPFailed, nodelink.MCPTooSlow
		}
		servers = append(servers, server)
	}
	return tidyMCPServers(servers), nil
}

func (codex) loginToMCP(ctx context.Context, program, directory string, login *mcpLogin) error {
	wanted := visit{program: program, folder: directory, patience: mcpLoginPatience, hasOthers: true}
	return visitCodex(ctx, wanted, nil, func(asked probe) error {
		var begun struct {
			Address string `json:"authorizationUrl"`
		}
		params := map[string]any{"name": login.name, "timeoutSecs": int(mcpLoginPatience.Seconds())}
		if err := asked.call(2, codexLogsIn, params, &begun); err != nil {
			return err
		}
		if err := login.open(begun.Address); err != nil {
			return err
		}
		go login.deliver(ctx)
		return asked.codexLoginEnds(login.name)
	})
}

func (p probe) codexLoginEnds(name string) error {
	for p.lines.Scan() {
		var told struct {
			Method string `json:"method"`
			Params struct {
				Name string `json:"name"`
				IsIn bool   `json:"success"`
			} `json:"params"`
		}
		if json.Unmarshal(p.lines.Bytes(), &told) != nil || told.Method != codexLoggedIn || told.Params.Name != name {
			continue
		}
		if !told.Params.IsIn {
			return errRefused
		}
		return nil
	}
	return errors.New("codex ended before the login did")
}

func (s codexMCPSettings) questions(found map[string]nodelink.AgentMCPServer, off []string) []any {
	const onlyTools = "toolsAndAuthOnly"
	var questions []any
	for name, server := range s.Config.Servers {
		found[name] = nodelink.AgentMCPServer{Name: name, State: nodelink.MCPOff}
		switch {
		case slices.Contains(off, name):
			found[name] = nodelink.AgentMCPServer{Name: name, State: nodelink.MCPOff, TurnedOff: true}
		case isOn(server.IsEnabled):
			found[name] = nodelink.AgentMCPServer{Name: name, State: nodelink.MCPStarting}
			questions = append(questions, map[string]any{"detail": onlyTools, "serverName": name})
		}
	}
	for _, plugin := range s.Config.Plugins {
		if isOn(plugin.IsEnabled) {
			return append(questions, map[string]any{"detail": onlyTools})
		}
	}
	return questions
}

func (s codexMCPSettings) without(off []string) map[string]any {
	left := map[string]any{}
	for _, name := range off {
		if server, isThere := s.Config.Servers[name]; isThere && isOn(server.IsEnabled) && codexServerName.MatchString(name) {
			left["mcp_servers."+name+".enabled"] = false
		}
	}
	return left
}

func (s codexMCPServer) told() nodelink.AgentMCPServer {
	told := nodelink.AgentMCPServer{Name: s.Name, State: nodelink.MCPReady}
	if s.PluginID != "" {
		told.From, told.Fixed = nodelink.MCPFromPlugin, true
	}
	if address, err := url.Parse(s.Origin); err == nil {
		told.Host = address.Host
	}
	if s.Info != nil {
		told.Title, told.Version = s.Info.Title, s.Info.Version
	}
	switch {
	case s.Login == "notLoggedIn" || strings.Contains(s.Problem, "Auth required"):
		told.State = nodelink.MCPLogin
	case s.Problem != "":
		told.State, told.Reason = nodelink.MCPFailed, mcpReason(s.Problem)
	case s.Info == nil && len(s.Tools) == 0:
		told.State = nodelink.MCPOff
	}
	for key, tool := range s.Tools {
		told.Tools = append(told.Tools, nodelink.AgentMCPTool{
			Name: cmp.Or(tool.Name, key), Title: cmp.Or(tool.Title, tool.Hints.Title), About: tool.About, ReadOnly: tool.Hints.ReadOnly, Destructive: tool.Hints.Destructive,
		})
	}
	return told
}
