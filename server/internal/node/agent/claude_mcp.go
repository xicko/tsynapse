package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudePlugin = "plugin:"
	claudeDenies = "deniedMcpServers"
)

var (
	claudeMCPStates = map[string]string{
		"connected": nodelink.MCPReady, "disabled": nodelink.MCPOff, "needs-auth": nodelink.MCPLogin, "pending": nodelink.MCPStarting,
	}
	claudeMCPScopes = map[string]string{
		"claudeai": nodelink.MCPFromAccount, "enterprise": nodelink.MCPFromManager, "managed": nodelink.MCPFromManager,
	}
)

type claudeMCPServer struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Error  string `json:"error"`
	Scope  string `json:"scope"`
	Host   string `json:"urlHost"`
	Info   struct {
		Title   string `json:"title"`
		Version string `json:"version"`
	} `json:"serverInfo"`
	Tools []struct {
		Name  string `json:"name"`
		About string `json:"description"`
		Hints struct {
			ReadOnly    bool `json:"readOnly"`
			Destructive bool `json:"destructive"`
		} `json:"annotations"`
	} `json:"tools"`
}

type claudeDenied struct {
	Name string `json:"serverName"`
}

func deniedByClaude(names []string) []claudeDenied {
	denied := make([]claudeDenied, 0, len(names))
	for _, name := range names {
		denied = append(denied, claudeDenied{Name: name})
	}
	return denied
}

func claudeMCPProbe(off []string) ([]string, error) {
	settings, err := json.Marshal(map[string]any{"disableAllHooks": true, claudeDenies: deniedByClaude(off)})
	if err != nil {
		return nil, fmt.Errorf("encode the settings for the agent: %w", err)
	}
	return []string{
		"--print", "--verbose", "--input-format", "stream-json", "--output-format", "stream-json",
		"--setting-sources", "user", "--settings", string(settings), "--no-session-persistence",
	}, nil
}

func (claude) mcpServers(ctx context.Context, program, directory string, off []string, patience mcpPatience) ([]nodelink.AgentMCPServer, error) {
	arguments, err := claudeMCPProbe(off)
	if err != nil {
		return nil, err
	}
	var answer struct {
		Servers []claudeMCPServer `json:"mcpServers"`
	}
	wanted := visit{program: program, folder: directory, arguments: arguments, patience: patience.start + probeTimeout, hasOthers: true}
	err = wanted.make(ctx, func(asked probe) error {
		if err := asked.control(map[string]any{"subtype": "initialize"}, &struct{}{}); err != nil {
			return err
		}
		for begun := clock.Now(); ; time.Sleep(patience.look) {
			answer.Servers = nil
			if err := asked.control(map[string]any{"subtype": "mcp_status"}, &answer); err != nil {
				return err
			}
			isStarting := slices.ContainsFunc(answer.Servers, func(server claudeMCPServer) bool { return server.Status == "pending" })
			if !isStarting || clock.AwakeSince(begun) >= patience.start {
				return nil
			}
		}
	})
	if err != nil {
		return nil, err
	}
	found := make([]nodelink.AgentMCPServer, 0, len(answer.Servers))
	for _, server := range answer.Servers {
		found = append(found, server.told())
	}
	for _, name := range off {
		found = append(found, nodelink.AgentMCPServer{Name: name, State: nodelink.MCPOff, TurnedOff: true})
	}
	return tidyMCPServers(found), nil
}

func (claude) loginToMCP(ctx context.Context, program, directory string, login *mcpLogin) error {
	arguments, err := claudeMCPProbe(nil)
	if err != nil {
		return err
	}
	wanted := visit{program: program, folder: directory, arguments: arguments, patience: mcpLoginPatience, hasOthers: true}
	return wanted.make(ctx, func(asked probe) error {
		if err := asked.control(map[string]any{"subtype": "initialize"}, &struct{}{}); err != nil {
			return err
		}
		var begun struct {
			Address string `json:"authUrl"`
		}
		if err := asked.control(map[string]any{"subtype": "mcp_authenticate", "serverName": login.name}, &begun); err != nil {
			return err
		}
		if err := login.open(begun.Address); err != nil {
			return err
		}
		address, err := login.returned(ctx)
		if err != nil {
			return err
		}
		return asked.control(map[string]any{"subtype": "mcp_oauth_callback_url", "serverName": login.name, "callbackUrl": address}, &struct{}{})
	})
}

func (s claudeMCPServer) told() nodelink.AgentMCPServer {
	told := nodelink.AgentMCPServer{
		Name: s.Name, Title: s.Info.Title, Version: s.Info.Version, State: claudeMCPStates[s.Status], From: claudeMCPScopes[s.Scope], Host: s.Host,
	}
	if strings.HasPrefix(s.Name, claudePlugin) {
		told.From = nodelink.MCPFromPlugin
	}
	switch told.State {
	case "":
		told.State, told.Reason = nodelink.MCPFailed, mcpReason(s.Error)
	case nodelink.MCPStarting:
		told.State, told.Reason = nodelink.MCPFailed, nodelink.MCPTooSlow
	}
	for _, tool := range s.Tools {
		told.Tools = append(told.Tools, nodelink.AgentMCPTool{
			Name: tool.Name, About: tool.About, ReadOnly: tool.Hints.ReadOnly, Destructive: tool.Hints.Destructive,
		})
	}
	return told
}
