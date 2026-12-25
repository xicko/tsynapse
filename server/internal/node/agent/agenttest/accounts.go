//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	AccountName  = "ada@example.com"
	Organization = "Example Engines"

	accountSuffix = ".account"
	usageSuffix   = ".usage"
)

func (c *Computer) TellAccount(program string, account map[string]any) {
	c.t.Helper()
	c.tells(program+accountSuffix, account)
}

func (c *Computer) TellUsage(program string, usage map[string]any) {
	c.t.Helper()
	c.tells(program+usageSuffix, usage)
}

func (c *Computer) tells(name string, answer map[string]any) {
	c.t.Helper()
	encoded, err := json.Marshal(answer)
	if err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.Programs, name), encoded, 0o600); err != nil {
		c.t.Fatal(err)
	}
}

func told(suffix string, usual map[string]any) map[string]any {
	folder, name := filepath.Split(os.Args[0])
	content, err := fs.ReadFile(os.DirFS(folder), name+suffix)
	if err != nil {
		return usual
	}
	var answer map[string]any
	must(json.Unmarshal(content, &answer))
	return answer
}

func claudeAccount() map[string]any {
	if isLoggedOut() {
		return map[string]any{"tokenSource": "none", "apiProvider": "firstParty"}
	}
	return told(accountSuffix, map[string]any{
		"email": AccountName, "organization": Organization, "subscriptionType": "Claude Max", "apiProvider": "firstParty",
	})
}

func codexAccount() map[string]any {
	if isLoggedOut() {
		return map[string]any{"account": nil, "requiresOpenaiAuth": true}
	}
	return map[string]any{"requiresOpenaiAuth": true, "account": told(accountSuffix, map[string]any{
		"type": "chatgpt", "email": AccountName, "planType": "plus", "workspaceName": nil,
	})}
}
