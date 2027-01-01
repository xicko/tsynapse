package crew

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestNoToolOfAnAgentReachesACamera(t *testing.T) {
	for _, role := range []string{"", nodelink.CrewManager, nodelink.CrewWorker} {
		desk, err := Open(Offer{Role: role, Phones: true, Devices: true, Notifications: true, Pages: true, Pictures: true, Leaves: true}, func(context.Context, string, any) (nodelink.AgentCrewAnswer, error) {
			return nodelink.AgentCrewAnswer{}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(desk.Close)
		there, here := mcp.NewInMemoryTransports()
		if _, err := desk.agents.Connect(t.Context(), there, nil); err != nil {
			t.Fatal(err)
		}
		agent, err := mcp.NewClient(&mcp.Implementation{Name: "agent", Version: "1"}, nil).Connect(t.Context(), here, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = agent.Close() })
		offered, err := agent.ListTools(t.Context(), nil)
		if err != nil || len(offered.Tools) < len(phoneTools)+len(deviceTools) {
			t.Fatalf("the role %q has %+v, %v", role, offered, err)
		}
		for _, one := range offered.Tools {
			described, err := json.Marshal(one)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(strings.ToLower(string(described)), "camera") {
				t.Errorf("the role %q has the tool %s about a camera", role, one.Name)
			}
		}
	}
}
