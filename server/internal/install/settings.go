package install

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/config"
)

const (
	hubSetting          = "TSYN_HUB_URL"
	deviceSetting       = "TSYN_HUB_DEVICE"
	capabilitiesSetting = "TSYN_NODE_CAPABILITIES"
	rootsSetting        = "TSYN_AGENT_ROOTS"
	pathSetting         = "TSYN_NODE_PATH"
	logSetting          = "TSYN_LOG_FILE"

	agentCapability = "agent"
)

var granted = []string{"terminal", agentCapability}

func (c Computer) settings(options Options) (map[string]string, []string, error) {
	values, err := config.ReadFile(c.settingsFile())
	if errors.Is(err, fs.ErrNotExist) {
		values, err = map[string]string{}, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var notes []string
	if options.Hub != "" {
		if c.isAnotherHub(values, options) && options.Capabilities == "" && withdraw(values) {
			notes = append(notes, "this is another hub than before, so terminal and agent are off. Name them again with --capabilities to allow them for this one")
		}
		values[hubSetting] = options.Hub
		assign(values, deviceSetting, options.HubDevice)
	}
	if values[hubSetting] == "" {
		return nil, nil, errors.New("name the hub: tsyn install --hub http://hub.example.ts.net:7420")
	}
	if options.Capabilities != "" {
		capabilities, err := readCapabilities(options.Capabilities)
		if err != nil {
			return nil, nil, err
		}
		values[capabilitiesSetting] = strings.Join(capabilities, ",")
	}
	if options.AgentRoots != "" {
		values[rootsSetting] = options.AgentRoots
	}
	if err := checkRoots(values); err != nil {
		return nil, nil, err
	}
	if c.system != "windows" {
		assign(values, pathSetting, c.searchPath)
	}
	if values[logSetting] == "" {
		values[logSetting] = c.logFile()
	}
	return values, notes, nil
}

func assign(values map[string]string, name, value string) {
	if value == "" {
		delete(values, name)
		return
	}
	values[name] = value
}

func (c Computer) isAnotherHub(values map[string]string, options Options) bool {
	if values[hubSetting] == "" {
		return false
	}
	if values[deviceSetting] != "" && options.HubDevice != "" {
		return values[deviceSetting] != options.HubDevice
	}
	return values[hubSetting] != options.Hub
}

func withdraw(values map[string]string) bool {
	present := strings.Split(values[capabilitiesSetting], ",")
	kept := slices.DeleteFunc(slices.Clone(present), func(capability string) bool {
		return slices.Contains(granted, strings.TrimSpace(capability))
	})
	if len(kept) == len(present) {
		return false
	}
	assign(values, capabilitiesSetting, strings.Join(kept, ","))
	return true
}

func readCapabilities(list string) ([]string, error) {
	var capabilities []string
	for name := range strings.SplitSeq(list, ",") {
		name = strings.ToLower(strings.TrimSpace(name))
		if !slices.Contains(config.Capabilities(), name) {
			return nil, fmt.Errorf("%q is not a capability. Choose from %s", name, strings.Join(config.Capabilities(), ", "))
		}
		if !slices.Contains(capabilities, name) {
			capabilities = append(capabilities, name)
		}
	}
	return capabilities, nil
}

func checkRoots(values map[string]string) error {
	if !slices.Contains(strings.Split(values[capabilitiesSetting], ","), agentCapability) {
		return nil
	}
	if values[rootsSetting] == "" {
		return errors.New("agent needs the folders where agents may work: --agent-roots /path/to/code")
	}
	for root := range strings.SplitSeq(values[rootsSetting], ",") {
		if !filepath.IsAbs(root) && !strings.HasPrefix(root, "~/") {
			return fmt.Errorf("%q is not a full path", root)
		}
	}
	return nil
}
