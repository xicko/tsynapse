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
	case core.CategoryAgents:
		return cmp.Or(pageOfAgent(about.Data, one), "/agents")
	case core.CategoryComputers:
		if about.Data["deviceId"] == "" {
			return "/devices"
		}
		return one("/devices/", "deviceId") + "?tab=settings"
	case core.CategoryDevices:
		if about.Data["shows"] == core.ShowsSecurity {
			return "/settings/security"
		}
		return cmp.Or(one("/devices/", "deviceId"), "/devices")
	case core.CategoryFiles:
		if folder := about.Data["folder"]; folder != "" {
			return "/storage/browse?" + folder
		}
		return cmp.Or(one("/storage?open=group-", "groupId"), one("/storage?open=", "fileId"), "/storage")
	case core.CategoryHubBack, core.CategoryProblems:
		return "/hub"
	case core.CategoryJobs:
		return cmp.Or(one("/jobs/", "jobId"), "/crons")
	case core.CategoryMorning:
		return "/agents/away"
	case core.CategoryNote:
		return cmp.Or(one("/message?show=", "chatWith"), "/message")
	case core.CategoryNotification:
		return cmp.Or(one("/notifications?open=", "notificationId"), "/notifications")
	case core.CategoryConsents:
		return cmp.Or(one("/consents/", "approvalId"), "/settings/security")
	case core.CategoryRules:
		return cmp.Or(one("/rules/", "ruleId"), "/crons?tab=rules")
	case core.CategoryTest:
		return "/services"
	case core.CategoryAgentsAtWork, core.CategoryBeforeUnlock, core.CategoryBroadcast, core.CategoryCommands, core.CategoryNudge, core.CategoryPage, core.CategoryRing, core.CategoryWithdrawal:
		return ""
	}
	return ""
}

func pageOfAgent(about map[string]string, one func(page, key string) string) string {
	if approval := one("/agents/approvals/", "approvalId"); approval != "" {
		return approval
	}
	if session := one("/agents/", "sessionId"); session != "" {
		if about["shows"] == core.ShowsArtifacts {
			return session + "?view=artifacts"
		}
		return session
	}
	if project, number := one("/agents/pulls/", "projectId"), one("/", "pullRequest"); project != "" && number != "" {
		return project + number
	}
	if about["shows"] == core.ShowsReview {
		return "/agents?tab=artifacts"
	}
	session, window, isInTmux := strings.Cut(about["tmux"], "/")
	if about["deviceId"] == "" || !isInTmux {
		return ""
	}
	place := url.Values{"nodeId": {about["deviceId"]}, "sessionId": {session}}
	if window != "" {
		place.Set("windowId", window)
	}
	return "/agents/in-tmux?" + place.Encode()
}
