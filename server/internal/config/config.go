package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"time"

	"github.com/caarlos0/env/v11"

	"github.com/xicko/tsynapse/server/internal/backuplink"
)

type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
)

var developmentOrigins = []string{"http://localhost:8081", "http://localhost:1420"}

type Hub struct {
	Environment           Environment   `env:"ENV" envDefault:"production"`
	Listen                string        `env:"LISTEN" envDefault:"127.0.0.1:7420"`
	DatabaseURL           string        `env:"DATABASE_URL,required,unset"`
	LogLevel              slog.Level    `env:"LOG_LEVEL" envDefault:"info"`
	TailscaleSocket       string        `env:"TAILSCALE_SOCKET"`
	AllowedLogins         []string      `env:"ALLOWED_LOGINS"`
	AllowedTags           []string      `env:"ALLOWED_TAGS"`
	AllowedOrigins        []string      `env:"ALLOWED_ORIGINS" envDefault:"tauri://localhost,http://tauri.localhost"`
	AllowedHosts          []string      `env:"ALLOWED_HOSTS"`
	WebDir                string        `env:"WEB_DIR"`
	ProgramsDir           string        `env:"PROGRAMS_DIR"`
	MacAppsDir            string        `env:"MAC_APPS_DIR"`
	FilesDir              string        `env:"FILES_DIR" envDefault:"/var/lib/tsynapse/files"`
	NotificationRetention time.Duration `env:"NOTIFICATION_RETENTION" envDefault:"720h"`
	AppAliases            AppAliases    `env:"APP_ALIASES"`
	TrustedNodes          TrustedNodes  `env:"TRUSTED_NODES"`
	TrustFrom             TrustFrom     `env:"TRUST_FROM"`
	NtfyURL               string        `env:"NTFY_URL"`
	NtfyTopic             string        `env:"NTFY_TOPIC"`
	NtfyToken             string        `env:"NTFY_TOKEN,unset"`
	NtfyMirrored          string        `env:"NTFY_MIRRORED" envDefault:"some"`
	FCMCredentialsFile    string        `env:"FCM_CREDENTIALS_FILE"`
	MapPlacesURL          string        `env:"MAP_PLACES_URL" envDefault:"https://nominatim.openstreetmap.org"`
	MapRoutesURL          string        `env:"MAP_ROUTES_URL" envDefault:"https://routing.openstreetmap.de"`
	CredentialsDir        string        `env:"CREDENTIALS_DIR"`
}

func (h Hub) Origins() []string {
	if h.Environment == Development {
		return slices.Concat(h.AllowedOrigins, developmentOrigins)
	}
	return h.AllowedOrigins
}

type Node struct {
	HubURL          string     `env:"HUB_URL,required"`
	HubDevice       string     `env:"HUB_DEVICE"`
	LogLevel        slog.Level `env:"LOG_LEVEL" envDefault:"info"`
	TailscaleSocket string     `env:"TAILSCALE_SOCKET"`
	Capabilities    []string   `env:"NODE_CAPABILITIES" envDefault:"battery,wake,adb"`
	StopWithInput   bool       `env:"NODE_STOP_WITH_INPUT"`
	ADBPath         string     `env:"ADB_PATH" envDefault:"adb"`
	Shell           string     `env:"NODE_SHELL"`
	AgentRoots      []string   `env:"AGENT_ROOTS"`
	ClaudePath      string     `env:"CLAUDE_PATH"`
	CodexPath       string     `env:"CODEX_PATH"`
	LogFile         string     `env:"LOG_FILE"`
	SearchPath      string     `env:"NODE_PATH"`
	ReceiveDir      string     `env:"RECEIVE_DIR"`
	ReceivePort     uint16     `env:"RECEIVE_PORT"`
	StayAwake       bool       `env:"NODE_STAY_AWAKE" envDefault:"true"`
	LimitAgents     bool       `env:"NODE_LIMIT_AGENTS" envDefault:"true"`
	HeavyPlaces     uint8      `env:"NODE_HEAVY_PLACES" envDefault:"1"`
	KeepBackups     bool       `env:"NODE_KEEP_BACKUPS" envDefault:"true"`
	Update          bool       `env:"NODE_UPDATE" envDefault:"true"`
	ReleaseKey      string     `env:"RELEASE_KEY"`
	NewsSilent      bool       `env:"NEWS_SILENT"`
	NewsClipboard   bool       `env:"NEWS_CLIPBOARD"`

	NotificationReader string `env:"NOTIFICATION_READER"`

	StateDir string
	Release  string
}

const (
	prefix = "TSYN_"

	NtfySomeMirrored = "some"
	NtfyAllMirrored  = "all"
	NtfyNoMirrored   = "none"

	NoMapServer = "none"

	OwnTailnetAddress = "tailscale"
)

func LoadHub() (Hub, error) {
	hub, err := env.ParseAsWithOptions[Hub](env.Options{Prefix: prefix})
	if err != nil {
		return Hub{}, fmt.Errorf("read hub settings: %w", named[Hub](err))
	}
	if err := hub.validate(); err != nil {
		return Hub{}, fmt.Errorf("check hub settings: %w", err)
	}
	return hub, nil
}

func (n Node) Allows(capability string) bool {
	if capability == string(backuplink.Capability) {
		return n.KeepBackups
	}
	return slices.Contains(n.Capabilities, capability)
}

func LoadNode() (Node, error) {
	return parseNode(env.Options{Prefix: prefix})
}

func LoadNodeFrom(values map[string]string) (Node, error) {
	return parseNode(env.Options{Prefix: prefix, Environment: values})
}

func parseNode(options env.Options) (Node, error) {
	node, err := env.ParseAsWithOptions[Node](options)
	if err != nil {
		return Node{}, fmt.Errorf("read node settings: %w", named[Node](err))
	}
	node.Capabilities = namesIn(node.Capabilities)
	return node, nil
}

func (h Hub) validate() error {
	if h.Environment != Development && h.Environment != Production {
		return fmt.Errorf("TSYN_ENV must be %q or %q", Development, Production)
	}
	if err := h.validateListen(); err != nil {
		return err
	}
	if h.Environment == Production && len(h.AllowedLogins) == 0 && len(h.AllowedTags) == 0 {
		return errors.New("set TSYN_ALLOWED_LOGINS or TSYN_ALLOWED_TAGS")
	}
	if !slices.Contains([]string{NtfySomeMirrored, NtfyAllMirrored, NtfyNoMirrored}, h.NtfyMirrored) {
		return fmt.Errorf("TSYN_NTFY_MIRRORED must be %q, %q or %q", NtfySomeMirrored, NtfyAllMirrored, NtfyNoMirrored)
	}
	for name, address := range map[string]string{"TSYN_MAP_PLACES_URL": h.MapPlacesURL, "TSYN_MAP_ROUTES_URL": h.MapRoutesURL} {
		if parsed, err := url.Parse(address); address != NoMapServer && (err != nil || parsed.Host == "" || parsed.Scheme != "https" && parsed.Scheme != "http") {
			return fmt.Errorf("%s must be a web address or %q", name, NoMapServer)
		}
	}
	return nil
}

func (h Hub) validateListen() error {
	host, _, err := net.SplitHostPort(h.Listen)
	if err != nil {
		return fmt.Errorf("TSYN_LISTEN: %w", err)
	}
	if host == OwnTailnetAddress && h.Environment == Production {
		return nil
	}
	address, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("TSYN_LISTEN must use an IP address or, outside development mode, the word %q: %w", OwnTailnetAddress, err)
	}
	if address.IsUnspecified() {
		return errors.New("TSYN_LISTEN must be one address, not every interface")
	}
	if h.Environment == Development && !address.IsLoopback() {
		return errors.New("TSYN_LISTEN must be a loopback address in development mode")
	}
	return nil
}
