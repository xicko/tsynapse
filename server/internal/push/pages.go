package push

import (
	"cmp"
	"context"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
)

type pages struct {
	tailnet core.Tailnet
	port    string

	mutex   sync.Mutex
	address string
}

func newPages(tailnet core.Tailnet, listen string) *pages {
	host, port, err := net.SplitHostPort(listen)
	if err != nil || host != config.OwnTailnetAddress {
		return &pages{}
	}
	return &pages{tailnet: tailnet, port: port}
}

func (p *pages) linkTo(ctx context.Context, about core.Message) string {
	page := pageOf(about)
	if page == "" || p.port == "" {
		return ""
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.address == "" {
		status, err := p.tailnet.Status(ctx)
		if err != nil {
			return ""
		}
		host := reachableName(status)
		if host == "" {
			return ""
		}
		p.address = "http://" + net.JoinHostPort(host, p.port)
	}
	return p.address + page
}

func reachableName(status *ipnstate.Status) string {
	if status.Self == nil {
		return ""
	}
	if status.CurrentTailnet != nil && status.CurrentTailnet.MagicDNSEnabled {
		return strings.TrimSuffix(status.Self.DNSName, ".")
	}
	if at := slices.IndexFunc(status.Self.TailscaleIPs, netip.Addr.Is4); at >= 0 {
		return status.Self.TailscaleIPs[at].String()
	}
	return ""
}

func pageOf(about core.Message) string {
	one := func(page, key string) string {
		id := about.Data[key]
		if id == "" {
			return ""
		}
		return page + url.PathEscape(id)
	}
	switch about.Category {
	case "agents":
		if project, number := one("/agents/pulls/", "projectId"), one("/", "pullRequest"); project != "" && number != "" {
			return project + number
		}
		return cmp.Or(one("/agents/approvals/", "approvalId"), one("/agents/", "sessionId"), "/agents")
	case "devices":
		return cmp.Or(one("/devices/", "deviceId"), "/devices")
	case "files":
		return cmp.Or(one("/storage?open=", "fileId"), "/storage")
	case "jobs":
		return cmp.Or(one("/jobs/", "jobId"), "/crons")
	case "morning":
		return "/agents/away"
	case "note":
		return cmp.Or(one("/message/", "chatWith"), "/message")
	case "notification":
		return cmp.Or(one("/notifications?open=", "notificationId"), "/notifications")
	case "rules":
		return cmp.Or(one("/rules/", "ruleId"), "/crons?tab=rules")
	default:
		return ""
	}
}
