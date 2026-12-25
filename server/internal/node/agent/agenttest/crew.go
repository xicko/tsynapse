//go:build darwin || linux

package agenttest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	crewPatience = 20 * time.Second
	noCrew       = "no tools"
)

type crewClient struct {
	address string
	token   string
}

func (c crewClient) RoundTrip(request *http.Request) (*http.Response, error) {
	carrying := request.Clone(request.Context())
	carrying.Header.Set("Authorization", c.token)
	return http.DefaultTransport.RoundTrip(carrying)
}

func crewFromClaude(option string) (crewClient, bool) {
	var config struct {
		Servers map[string]struct {
			Type    string            `json:"type"`
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	must(json.Unmarshal([]byte(option), &config))
	server, isGiven := config.Servers["tsynapse"]
	return crewClient{address: server.URL, token: os.Expand(server.Headers["Authorization"], os.Getenv)}, isGiven && server.Type == "http"
}

func crewFromCodex(options []string) (crewClient, bool) {
	given := map[string]string{}
	for _, option := range options {
		if name, value, isEntry := strings.Cut(option, "="); isEntry {
			given[name] = strings.Trim(value, `"`)
		}
	}
	address, isGiven := given["mcp_servers.tsynapse.url"]
	return crewClient{address: address, token: "Bearer " + os.Getenv(given["mcp_servers.tsynapse.bearer_token_env_var"])}, isGiven
}

func crewGiven() (crewClient, bool) {
	arguments := os.Args[1:]
	if index := slices.Index(arguments, "--mcp-config"); index >= 0 {
		return crewFromClaude(arguments[index+1])
	}
	return crewFromCodex(arguments)
}

func useCrew(actor actor, wanted string) {
	client, isGiven := crewGiven()
	if !isGiven {
		actor.tell(noCrew)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), crewPatience)
	defer cancel()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "fake", Version: "1"}, nil).Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint: client.address, HTTPClient: &http.Client{Transport: client},
	}, nil)
	must(err)
	defer func() { _ = session.Close() }()
	if wanted == "" {
		actor.tell(crewTools(ctx, session))
		return
	}
	tool, arguments, _ := strings.Cut(wanted, " ")
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: json.RawMessage(arguments)})
	if err != nil {
		actor.tell("refused: " + err.Error())
		return
	}
	told := make([]string, 0, len(result.Content))
	for _, content := range result.Content {
		switch content := content.(type) {
		case *mcp.TextContent:
			told = append(told, content.Text)
		case *mcp.ImageContent:
			told = append(told, fmt.Sprintf("[%s of %d bytes]", content.MIMEType, len(content.Data)))
		}
	}
	outcome := "answered: "
	if result.IsError {
		outcome = "failed: "
	}
	actor.tell(outcome + strings.Join(told, "\n"))
}

func crewTools(ctx context.Context, session *mcp.ClientSession) string {
	offered, err := session.ListTools(ctx, nil)
	must(err)
	opening := strings.Fields(session.InitializeResult().Instructions)
	names := opening[:min(3, len(opening))]
	for _, tool := range offered.Tools {
		names = append(names, tool.Name)
	}
	return strings.TrimSpace(strings.Join(names, " "))
}
