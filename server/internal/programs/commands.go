package programs

import (
	"context"
	"net"
	"net/netip"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	unixCommand = `PATH="$PATH:/Applications/Tailscale.app/Contents/MacOS"; ` +
		`if ! tailscale status >/dev/null; then echo 'tsynapse: {offline}' >&2; ` +
		`elif ! tailscale whois --json {address} | grep -q '"StableID": *"{device}"'; then echo 'tsynapse: {stranger}' >&2; ` +
		`elif command -v curl >/dev/null; then curl -fsS --noproxy '*' {hub}/api/v1/install.sh; else http_proxy='' wget -qO- {hub}/api/v1/install.sh; fi | sh`
	windowsCommand = `tailscale status > $null; if (-not $?) { Write-Host 'tsynapse: {offline}' } ` +
		`elseif (-not (tailscale whois --json {address} | Select-String '"StableID": *"{device}"' -Quiet)) { Write-Host 'tsynapse: {stranger}' } ` +
		`else { $web = New-Object Net.WebClient; $web.Proxy = $null; & ([scriptblock]::Create($web.DownloadString('{hub}/api/v1/install.ps1'))) }`
)

var (
	offline  = wording.Say("Tailscale is not connected here. Log in to it and try again")
	stranger = wording.Say("Tailscale here is not logged in to the account of your hub")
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
	reader := wording.OfReader(ctx)
	values := strings.NewReplacer("{address}", own.String(), "{device}", string(status.Self.ID), "{hub}", "http://"+net.JoinHostPort(own.String(), port),
		"{offline}", offline.In(reader), "{stranger}", stranger.In(reader))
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
