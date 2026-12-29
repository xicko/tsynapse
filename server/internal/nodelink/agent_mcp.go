package nodelink

const (
	MethodAgentMCPServers   = "agent.mcpServers"
	MethodAgentMCPLogin     = "agent.mcpLogin"
	MethodAgentMCPLoginBack = "agent.mcpLoginBack"
)

const (
	MCPReady    = "ready"
	MCPOff      = "off"
	MCPLogin    = "login"
	MCPFailed   = "failed"
	MCPStarting = "starting"

	MCPNoProgram    = "no_program"
	MCPNotRunnable  = "not_runnable"
	MCPNoKey        = "no_key"
	MCPEnded        = "ended"
	MCPTooSlow      = "too_slow"
	MCPRefused      = "refused"
	MCPWrongAddress = "wrong_address"
	MCPUnreachable  = "unreachable"
	MCPOther        = "other"

	MCPFromPlugin  = "plugin"
	MCPFromAccount = "account"
	MCPFromManager = "organization"

	OwnMCPServer = "tsynapse"

	MostMCPServers       = 200
	MostMCPServersOff    = 200
	MostMCPTools         = 200
	LongestMCPName       = 200
	LongestMCPTitle      = 200
	LongestMCPToolAbout  = 500
	LongestMCPServerHost = 255
	LongestMCPAddress    = 8192
)

type AgentMCPServersWanted struct {
	Provider string   `json:"provider"`
	Off      []string `json:"off,omitempty"`
}

type AgentMCPTool struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	About       string `json:"about,omitempty"`
	ReadOnly    bool   `json:"readOnly,omitempty"`
	Destructive bool   `json:"destructive,omitempty"`
}

type AgentMCPServer struct {
	Name      string         `json:"name"`
	Title     string         `json:"title,omitempty"`
	Version   string         `json:"version,omitempty"`
	State     string         `json:"state"`
	TurnedOff bool           `json:"turnedOff,omitempty"`
	Fixed     bool           `json:"fixed,omitempty"`
	Reason    string         `json:"reason,omitempty"`
	From      string         `json:"from,omitempty"`
	Host      string         `json:"host,omitempty"`
	Tools     []AgentMCPTool `json:"tools,omitempty"`
	MoreTools int            `json:"moreTools,omitempty"`
}

type AgentMCPServers struct {
	Servers  []AgentMCPServer `json:"servers"`
	Complete bool             `json:"complete"`
}

type AgentMCPLoginWanted struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
}

type AgentMCPLoginBegun struct {
	ID      string `json:"id"`
	Address string `json:"address"`
}

type AgentMCPLoginBack struct {
	ID      string `json:"id"`
	Address string `json:"address"`
}
