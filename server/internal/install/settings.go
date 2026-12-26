package install

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/succession"
	"github.com/xicko/tsynapse/server/internal/release"
)

const (
	hubSetting          = "TSYN_HUB_URL"
	deviceSetting       = "TSYN_HUB_DEVICE"
	capabilitiesSetting = "TSYN_NODE_CAPABILITIES"
	rootsSetting        = "TSYN_AGENT_ROOTS"
	receiveSetting      = "TSYN_RECEIVE_DIR"
	awakeSetting        = "TSYN_NODE_STAY_AWAKE"
	backupsSetting      = "TSYN_NODE_KEEP_BACKUPS"
	updateSetting       = "TSYN_NODE_UPDATE"
	keySetting          = "TSYN_RELEASE_KEY"
	pathSetting         = "TSYN_NODE_PATH"
	logSetting          = "TSYN_LOG_FILE"

	agentCapability   = "agent"
	filesCapability   = "files"
	foldersCapability = "folders"

	firstCapabilities = "battery,wake,adb,power"
)

var personal = []string{"terminal", agentCapability, "notifications", filesCapability, foldersCapability}

func (c Computer) settings(options Options) (map[string]string, []string, error) {
	values, err := config.ReadFile(c.settingsFile())
	if errors.Is(err, fs.ErrNotExist) {
		values, err = map[string]string{capabilitiesSetting: firstCapabilities}, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var notes []string
	if options.ReleaseKey != "" {
		if _, err := release.ReadKeys(options.ReleaseKey); err != nil {
			return nil, nil, fmt.Errorf("--release-key: %w", err)
		}
	}
	if options.Hub != "" {
		if c.isAnotherHub(values, options) {
			assign(values, keySetting, "")
			if options.Capabilities == "" {
				if withdrawn := withdraw(values); len(withdrawn) > 0 {
					notes = append(notes, "this is another hub than before, so it may not use "+strings.Join(withdrawn, ", ")+" here. To allow that, name everything it may use with --capabilities")
				}
			}
		}
		if options.HubDevice != "" || values[hubSetting] != options.Hub {
			assign(values, deviceSetting, options.HubDevice)
		}
		values[hubSetting] = options.Hub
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
	if options.ReceiveDir != "" {
		values[receiveSetting] = options.ReceiveDir
	}
	if err := choose(values, awakeSetting, "--stay-awake", options.StayAwake); err != nil {
		return nil, nil, err
	}
	if err := choose(values, backupsSetting, "--keep-backups", options.KeepBackups); err != nil {
		return nil, nil, err
	}
	if err := choose(values, updateSetting, "--update", options.Update); err != nil {
		return nil, nil, err
	}
	if options.ReleaseKey != "" {
		if known := values[keySetting]; known != "" && known != options.ReleaseKey {
			notes = append(notes, "the hub names other keys for its releases than at the last installation. This computer trusts only those from now on")
		}
		values[keySetting] = options.ReleaseKey
	}
	if err := c.checkFolders(values); err != nil {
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

func choose(values map[string]string, name, option, answer string) error {
	switch answer {
	case "":
		return nil
	case "true", "false":
		values[name] = answer
		return nil
	default:
		return fmt.Errorf("%s is either true or false", option)
	}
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
		return !succession.Read(c.folder(), values[deviceSetting]).IsAt(options.HubDevice)
	}
	return values[hubSetting] != options.Hub
}

func withdraw(values map[string]string) []string {
	var kept, withdrawn []string
	for capability := range strings.SplitSeq(values[capabilitiesSetting], ",") {
		if slices.Contains(personal, strings.TrimSpace(capability)) {
			withdrawn = append(withdrawn, strings.TrimSpace(capability))
		} else {
			kept = append(kept, capability)
		}
	}
	if len(kept) == 0 {
		kept = []string{"battery"}
	}
	assign(values, capabilitiesSetting, strings.Join(kept, ","))
	return withdrawn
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

func (c Computer) checkFolders(values map[string]string) error {
	named := strings.Split(values[capabilitiesSetting], ",")
	var folders []string
	if slices.Contains(named, agentCapability) {
		if values[rootsSetting] == "" {
			return c.missingRoots()
		}
		folders = strings.Split(values[rootsSetting], ",")
	}
	if slices.Contains(named, filesCapability) {
		if values[receiveSetting] == "" {
			return errors.New("files needs the folder for received files: --receive-dir /path/to/folder")
		}
		folders = append(folders, values[receiveSetting])
	}
	for _, folder := range folders {
		if !filepath.IsAbs(folder) && !strings.HasPrefix(folder, "~/") {
			return fmt.Errorf("%q is not a full path", folder)
		}
	}
	return nil
}
