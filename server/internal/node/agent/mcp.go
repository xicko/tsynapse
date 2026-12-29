package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

var errBadServerChoice = nodelink.Errorf(nodelink.CodeInvalid, "the choice of MCP servers is not valid")

type mcpPatience struct {
	start time.Duration
	look  time.Duration
}

var usualMCPPatience = mcpPatience{start: 12 * time.Second, look: 500 * time.Millisecond}

var mcpReasons = []struct {
	reason string
	signs  []string
}{
	{nodelink.MCPNoKey, []string{"environment variable"}},
	{nodelink.MCPWrongAddress, []string{"endpoint not found", "http 404"}},
	{nodelink.MCPNotRunnable, []string{"eacces", "permission denied"}},
	{nodelink.MCPNoProgram, []string{"enoent", "no such file", "cannot find the file", "cannot find the path", "program not found"}},
	{nodelink.MCPTooSlow, []string{"timed out", "timeout"}},
	{nodelink.MCPRefused, []string{"http 401", "http 403", "authorization header"}},
	{nodelink.MCPEnded, []string{"connection closed"}},
	{nodelink.MCPUnreachable, []string{"econnrefused", "enotfound", "unable to connect", "http request failed"}},
}

func newMCPServers() *answers[[]nodelink.AgentMCPServer] {
	return newAnswers(func([]nodelink.AgentMCPServer, error) time.Duration { return 0 })
}

func (e *Executor) mcpServers(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentMCPServersWanted
	if err := json.Unmarshal(body, &request); err != nil || len(request.Off) > nodelink.MostMCPServersOff {
		return nil, errBadServerChoice
	}
	provider, program, err := e.providerFor(ctx, request.Provider)
	if err != nil {
		return nil, err
	}
	question := strings.Join(append([]string{provider.name(), program}, request.Off...), "\x00")
	found, err := e.mcpSearch.get(ctx, question, func(ctx context.Context) ([]nodelink.AgentMCPServer, error) {
		return provider.mcpServers(ctx, program, os.TempDir(), othersThanOurs(request.Off), e.mcpPatience)
	})
	switch {
	case errors.Is(err, errTooOld):
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s on this computer is too old to list its MCP servers", provider.name())
	case err != nil:
		e.logger.Warn("an agent does not list its MCP servers", "provider", provider.name(), "error", withoutPath(err))
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s does not list its MCP servers", provider.name())
	}
	return nodelink.AgentMCPServers{Servers: found[:min(len(found), nodelink.MostMCPServers)], Complete: len(found) <= nodelink.MostMCPServers}, nil
}

func othersThanOurs(names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return name == crew.Name })
}

func mcpReason(problem string) string {
	problem = strings.ToLower(problem)
	for _, known := range mcpReasons {
		if slices.ContainsFunc(known.signs, func(sign string) bool { return strings.Contains(problem, sign) }) {
			return known.reason
		}
	}
	return nodelink.MCPOther
}

func tidyMCPServers(found []nodelink.AgentMCPServer) []nodelink.AgentMCPServer {
	tidy := make([]nodelink.AgentMCPServer, 0, len(found))
	for _, server := range found {
		if server.Name == "" || len(server.Name) > nodelink.LongestMCPName {
			continue
		}
		server.Title = oneLine(server.Title, nodelink.LongestMCPTitle)
		server.Version = oneLine(server.Version, nodelink.LongestMCPTitle)
		server.Host = oneLine(server.Host, nodelink.LongestMCPServerHost)
		slices.SortFunc(server.Tools, func(one, other nodelink.AgentMCPTool) int { return cmp.Compare(one.Name, other.Name) })
		if more := len(server.Tools) - nodelink.MostMCPTools; more > 0 {
			server.Tools, server.MoreTools = server.Tools[:nodelink.MostMCPTools], more
		}
		for index, tool := range server.Tools {
			tool.Name = oneLine(tool.Name, nodelink.LongestMCPName)
			tool.Title = oneLine(tool.Title, nodelink.LongestMCPTitle)
			tool.About = oneLine(tool.About, nodelink.LongestMCPToolAbout)
			server.Tools[index] = tool
		}
		tidy = append(tidy, server)
	}
	slices.SortFunc(tidy, func(one, other nodelink.AgentMCPServer) int {
		return cmp.Or(cmp.Compare(strings.ToLower(one.Name), strings.ToLower(other.Name)), cmp.Compare(one.Name, other.Name))
	})
	return tidy
}

func oneLine(text string, longest int) string {
	return shorten.To(visible(strings.Join(strings.Fields(text), " ")), longest)
}
