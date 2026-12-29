package crew

import (
	"context"
	"net/http"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/xicko/tsynapse/server/internal/node/agent/loopback"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/version"
)

const (
	Name = "tsynapse"

	page      = "/crew"
	variable  = "AGENT_CREW_TOKEN"
	bodyLimit = 1 << 20

	pictureType = "image/jpeg"
)

type Ask func(ctx context.Context, tool string, arguments any) (nodelink.AgentCrewAnswer, error)

type Desk struct {
	ask    Ask
	agents *mcp.Server
	page   *loopback.Page

	mutex   sync.Mutex
	offered Offer
}

type Offer struct {
	Role          string
	Phones        bool
	Devices       bool
	Notifications bool
	Pages         bool
	Pictures      bool
	Leaves        bool
}

func (o Offer) words() string {
	parts := []string{words[o.Role]}
	if o.Leaves {
		parts = append(parts, leftWords)
	}
	if o.Leaves && o.Role == nodelink.CrewManager {
		parts = append(parts, leftOfManager)
	}
	if o.Phones {
		parts = append(parts, phoneWords)
	}
	if o.Devices {
		parts = append(parts, deviceWords)
	}
	if o.Notifications {
		parts = append(parts, notificationWords)
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

var schemas = mcp.NewSchemaCache()

func Open(offer Offer, ask Ask) (*Desk, error) {
	opened := &Desk{ask: ask, agents: mcp.NewServer(
		&mcp.Implementation{Name: Name, Version: version.Current()},
		&mcp.ServerOptions{Instructions: offer.words(), SchemaCache: schemas, Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{ListChanged: true}}},
	)}
	if offer.Pages {
		opened.change(nil, pageTools)
	}
	if offer.Pictures {
		opened.change(nil, pictureTools)
	}
	if offer.Leaves {
		opened.change(nil, leftTools)
	}
	opened.Offer(offer)
	served, err := loopback.Open(page, variable, mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return opened.agents }, &mcp.StreamableHTTPOptions{MaxRequestBodyBytes: bodyLimit},
	))
	if err != nil {
		return nil, err
	}
	opened.page = served
	return opened, nil
}

func (d *Desk) Offer(offer Offer) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if offer.Role != d.offered.Role {
		d.change(tools[d.offered.Role], tools[offer.Role])
	}
	d.turn(d.offered.Phones, offer.Phones, phoneTools)
	d.turn(d.offered.Devices, offer.Devices, deviceTools)
	d.turn(d.offered.Notifications, offer.Notifications, notificationTools)
	d.offered = offer
}

func (d *Desk) turn(was, is bool, switched []tool) {
	switch {
	case is && !was:
		d.change(nil, switched)
	case was && !is:
		d.change(switched, nil)
	}
}

func (d *Desk) change(old, added []tool) {
	for _, gone := range old {
		d.agents.RemoveTools(gone.name)
	}
	for _, offered := range added {
		offered.offer(d)
	}
}

func (d *Desk) Address() string {
	return d.page.Address()
}

func (d *Desk) Variable() string {
	return d.page.Variable()
}

func (d *Desk) Environment() string {
	return d.page.Environment()
}

func (d *Desk) Close() {
	d.page.Close()
}

func (d *Desk) pass(ctx context.Context, tool string, arguments any) *mcp.CallToolResult {
	answer, err := d.ask(ctx, tool, arguments)
	if err != nil {
		answer = nodelink.AgentCrewAnswer{Text: err.Error(), Failed: true}
	}
	result := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: answer.Text}}, IsError: answer.Failed}
	if answer.Shown != "" {
		result.Content = append(result.Content, &mcp.TextContent{Text: answer.Shown})
	}
	if len(answer.Picture) > 0 {
		result.Content = append(result.Content, &mcp.ImageContent{Data: answer.Picture, MIMEType: pictureType})
	}
	return result
}
