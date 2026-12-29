//go:build darwin || linux

package agenttest

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const (
	MCPLoginElsewhere = "login-elsewhere"
	MCPLoginRefused   = "login-refused"

	loginState = "a-state"
	loginPage  = "https://mcp.example.com/authorize?code_challenge=c&code_challenge_method=S256&state=" + loginState + "&redirect_uri="
	elsewhere  = "https://elsewhere.example.com/callback"
)

func pageToLogIn(name, redirect string) string {
	if mcpServers()[name] == MCPLoginElsewhere {
		redirect = elsewhere
	}
	return loginPage + url.QueryEscape(redirect)
}

func logsIn(name string, told url.Values) bool {
	if len(told) != 2 || told.Get("state") != loginState || told.Get("code") == "" {
		must(errors.New("the agent got another answer than that of its login"))
	}
	if mcpServers()[name] == MCPLoginRefused {
		return false
	}
	root, err := os.OpenRoot(filepath.Join(filepath.Dir(os.Args[0]), mcpFolder))
	must(err)
	defer func() { must(root.Close()) }()
	must(root.WriteFile(name, []byte(MCPGood), 0o600))
	return true
}

func claudeLogin(order claudeOrder) map[string]any {
	return map[string]any{"authUrl": pageToLogIn(order.Server, "http://localhost:4711/callback"), "callbackExpected": true}
}

func claudeLogsIn(order claudeOrder) (refusal string) {
	back, err := url.Parse(order.Back)
	must(err)
	if back.Host != "localhost:4711" || back.Path != "/callback" {
		must(errors.New("the agent got an address that is not its own"))
	}
	if !logsIn(order.Server, back.Query()) {
		return "invalid_grant"
	}
	return ""
}

func (c *fakeCodex) login(frame codexFrame, name string) {
	const path = "/callback/x"
	var opening net.ListenConfig
	listener, err := opening.Listen(context.Background(), "tcp", "127.0.0.1:0")
	must(err)
	back := http.NewServeMux()
	back.HandleFunc("GET "+path, func(_ http.ResponseWriter, request *http.Request) {
		c.send(map[string]any{"method": "mcpServer/oauthLogin/completed", "params": map[string]any{"name": name, "success": logsIn(name, request.URL.Query())}})
	})
	server := http.Server{Handler: back, ReadHeaderTimeout: time.Minute}
	go func() { must(server.Serve(listener)) }()
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"loginId": "l1", "authorizationUrl": pageToLogIn(name, "http://"+listener.Addr().String()+path)}})
}
