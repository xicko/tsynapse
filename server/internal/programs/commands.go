package programs

import (
	"context"
	"net"
	"net/netip"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	unixCommand    = `PATH="$PATH:/Applications/Tailscale.app/Contents/MacOS"; tailscale status >/dev/null && tailscale whois --json {address} | grep -q '"StableID": *"{device}"' && curl -fsS --noproxy '*' {hub}/api/v1/install.sh | sh`
	windowsCommand = "tailscale status > $null; if ($? -and (tailscale whois --json {address} | Select-String '\"StableID\": *\"{device}\"' -Quiet)) { $web = New-Object Net.WebClient; $web.Proxy = $null; & ([scriptblock]::Create($web.DownloadString('{hub}/api/v1/install.ps1'))) }"
)

type Commands struct {
	Unix    string `json:"unix" doc:"For a shell on Linux or macOS. Options follow after ' -s -- '"`
	Windows string `json:"windows" doc:"For a PowerShell that was opened as administrator. Options go before the last brace"`
}

func (s *Service) commands(ctx context.Context, input *ScriptInput) (*core.Output[Commands], error) {
	if _, err := s.manifest(); err != nil {
		return nil, problem(err)
	}
	address, isLocal, err := hubAddress(input.host)
	if err != nil {
		return nil, err
	}
	if isLocal {
		return nil, huma.Error409Conflict("this hub was opened at an address that only works on its own computer")
	}
	status, err := s.dependencies.Tailnet.Status(ctx)
	if err != nil {
		return nil, huma.Error503ServiceUnavailable("Tailscale does not answer", err)
	}
	if status.Self == nil || !devicePattern.MatchString(string(status.Self.ID)) || len(status.Self.TailscaleIPs) == 0 {
		return nil, huma.Error503ServiceUnavailable("Tailscale does not know this computer yet")
	}
	_, port, err := net.SplitHostPort(strings.TrimPrefix(address, "http://"))
	if err != nil {
		return nil, err
	}
	own := firstIPv4(status.Self.TailscaleIPs)
	values := strings.NewReplacer("{address}", own.String(), "{device}", string(status.Self.ID), "{hub}", "http://"+net.JoinHostPort(own.String(), port))
	return &core.Output[Commands]{Body: Commands{Unix: values.Replace(unixCommand), Windows: values.Replace(windowsCommand)}}, nil
}

func firstIPv4(addresses []netip.Addr) netip.Addr {
	for _, address := range addresses {
		if address.Is4() {
			return address
		}
	}
	return addresses[0]
}
