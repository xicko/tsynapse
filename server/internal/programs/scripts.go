package programs

import (
	"context"
	_ "embed"
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

type installScript struct {
	operation string
	path      string
	summary   string
	mediaType string
	assign    string
	source    string
	apps      func(manifest) string
}

var (
	//go:embed install.sh
	shellSource string

	//go:embed install.ps1
	powerShellSource string

	scripts = []installScript{
		{
			operation: "get-install-script",
			path:      "/install.sh",
			summary:   "Get the script that makes a Linux or macOS computer a node of this hub",
			mediaType: "text/x-shellscript",
			assign:    "%s='%s'\n",
			source:    shellSource,
			apps:      manifest.macApps,
		},
		{
			operation: "get-windows-install-script",
			path:      "/install.ps1",
			summary:   "Get the script that makes a Windows computer a node of this hub",
			mediaType: "text/plain",
			assign:    "$%s = '%s'\n",
			source:    powerShellSource,
			apps:      manifest.windowsApps,
		},
	}

	hostPattern   = regexp.MustCompile(`^[0-9A-Za-z.:-]{1,255}$`)
	devicePattern = regexp.MustCompile(`^[0-9A-Za-z]{1,100}$`)
)

type ScriptOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Options      string `header:"X-Content-Type-Options"`
	Body         []byte
}

func (s *Service) script(script installScript) func(context.Context, *ScriptInput) (*ScriptOutput, error) {
	return func(ctx context.Context, input *ScriptInput) (*ScriptOutput, error) {
		described, err := s.manifest()
		if err != nil {
			return nil, problem(err)
		}
		address, isLocal, err := hubAddress(input.host)
		if err != nil {
			return nil, err
		}
		device := ""
		if !isLocal {
			if device, err = s.ownDevice(ctx); err != nil {
				return nil, err
			}
		}
		return &ScriptOutput{
			ContentType:  script.mediaType + "; charset=utf-8",
			CacheControl: "no-store",
			Options:      "nosniff",
			Body:         []byte(script.fill(address, device, described)),
		}, nil
	}
}

func (i installScript) fill(address, device string, described manifest) string {
	var values strings.Builder
	for _, value := range [][2]string{
		{"hub_url", address},
		{"hub_device", device},
		{"release_key", described.PublicKey},
		{"version", described.Version},
		{"programs", described.lines()},
		{"apps", i.apps(described)},
	} {
		fmt.Fprintf(&values, i.assign, value[0], value[1])
	}
	first, rest, _ := strings.Cut(i.source, "\n")
	return first + "\n" + values.String() + rest
}

func (m manifest) lines() string {
	var lines strings.Builder
	for _, program := range m.Programs {
		fmt.Fprintf(&lines, "%s %s %s %s %s\n", program.Name, program.OS, program.Arch, majorOf(program.MinimumSystem), program.SHA256)
	}
	return strings.TrimSuffix(lines.String(), "\n")
}

func (m manifest) macApps() string {
	var lines strings.Builder
	for _, app := range m.Apps {
		if app.OS == "darwin" && app.Bundle == "app" {
			fmt.Fprintf(&lines, "%s %s %s %s\n", app.Name, app.Arch, majorOf(app.MinimumSystem), app.SHA256)
		}
	}
	return strings.TrimSuffix(lines.String(), "\n")
}

func (m manifest) windowsApps() string {
	var lines strings.Builder
	for _, app := range m.Apps {
		if app.OS == "windows" && app.Bundle == "nsis" {
			fmt.Fprintf(&lines, "%s %s %s\n", app.Name, app.Arch, app.SHA256)
		}
	}
	return strings.TrimSuffix(lines.String(), "\n")
}

func majorOf(version string) string {
	major, _, _ := strings.Cut(version, ".")
	if major == "" {
		return "0"
	}
	return major
}

func hubAddress(host string) (address string, isLocal bool, err error) {
	name, port, err := net.SplitHostPort(host)
	if err != nil {
		name, port = strings.Trim(host, "[]"), "80"
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 || !hostPattern.MatchString(name) {
		return "", false, huma.Error400BadRequest("the Host header is not valid")
	}
	parsed, err := netip.ParseAddr(name)
	isLocal = name == "localhost" || err == nil && parsed.IsLoopback()
	return "http://" + net.JoinHostPort(name, strconv.FormatUint(number, 10)), isLocal, nil
}

func (s *Service) ownDevice(ctx context.Context) (string, error) {
	status, err := s.dependencies.Tailnet.Status(ctx)
	if err != nil {
		return "", huma.Error503ServiceUnavailable("Tailscale does not answer", err)
	}
	if status.Self == nil || !devicePattern.MatchString(string(status.Self.ID)) {
		return "", huma.Error503ServiceUnavailable("Tailscale does not know this computer yet")
	}
	return string(status.Self.ID), nil
}

var _ core.Module = (*Service)(nil)
