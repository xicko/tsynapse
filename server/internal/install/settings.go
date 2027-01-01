package install

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/succession"
	"github.com/xicko/tsynapse/server/internal/release"
	"github.com/xicko/tsynapse/server/internal/wording"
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

	pathSeparator = ":"
	writableByAll = 0o002

	agentCapability = "agent"
	filesCapability = "files"

	firstCapabilities   = "battery,wake,adb,power"
	unnamedCapabilities = "battery,wake,adb"
	everyHubMay         = "battery"
)

func (c Computer) settings(options Options) (values map[string]string, notes []wording.Text, err error) {
	values, err = config.ReadFile(c.settingsFile())
	if errors.Is(err, fs.ErrNotExist) {
		values, err = map[string]string{capabilitiesSetting: firstCapabilities}, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if options.ReleaseKey != "" {
		if _, err := release.ReadKeys(options.ReleaseKey); err != nil {
			return nil, nil, fmt.Errorf("--release-key: %w", err)
		}
	}
	if options.Hub != "" {
		notes = c.moveTo(values, options)
	}
	if values[hubSetting] == "" {
		return nil, nil, errors.New("name the hub: tsyn install --hub http://hub.example.ts.net:7420")
	}
	if err := allow(values, options); err != nil {
		return nil, nil, err
	}
	if options.ReleaseKey != "" {
		notes = append(notes, trust(values, options.ReleaseKey)...)
	}
	if err := c.checkFolders(values); err != nil {
		return nil, nil, err
	}
	if c.system != "windows" {
		assign(values, pathSetting, joined(values[pathSetting], c.searchPath))
	}
	if values[logSetting] == "" {
		values[logSetting] = c.logFile()
	}
	return values, notes, nil
}

func joined(known, current string) string {
	before, now := foldersIn(known), foldersIn(current)
	isNamed := func(folder string) bool { return slices.Contains(now, folder) }
	before = slices.DeleteFunc(before, func(folder string) bool { return !isNamed(folder) && !mayStay(folder) })
	isNew := func(folder string) bool { return !slices.Contains(before, folder) }
	if slices.ContainsFunc(now, isNew) {
		return strings.Join(append(now, slices.DeleteFunc(before, isNamed)...), pathSeparator)
	}
	next := 0
	for index, folder := range before {
		if isNamed(folder) {
			before[index] = now[next]
			next++
		}
	}
	return strings.Join(before, pathSeparator)
}

func foldersIn(path string) (folders []string) {
	for folder := range strings.SplitSeq(path, pathSeparator) {
		if folder != "" && !slices.Contains(folders, folder) {
			folders = append(folders, folder)
		}
	}
	return folders
}

func mayStay(folder string) bool {
	found, err := os.Stat(folder)
	return filepath.IsAbs(folder) && err == nil && found.IsDir() && found.Mode().Perm()&writableByAll == 0
}

func (c Computer) moveTo(values map[string]string, options Options) (notes []wording.Text) {
	if c.isAnotherHub(values, options) {
		assign(values, keySetting, "")
		withdrawn := withdraw(values)
		if options.Capabilities == "" && len(withdrawn) > 0 {
			notes = append(notes, wording.Say("this is another hub than before, so these are off now: %s. To allow them again, name everything it may use with --capabilities", strings.Join(withdrawn, ", ")))
		}
	}
	if options.HubDevice != "" || values[hubSetting] != options.Hub {
		assign(values, deviceSetting, options.HubDevice)
	}
	values[hubSetting] = options.Hub
	return notes
}

func allow(values map[string]string, options Options) error {
	if options.Capabilities != "" {
		capabilities, err := readCapabilities(options.Capabilities)
		if err != nil {
			return err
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
		return err
	}
	if err := choose(values, backupsSetting, "--keep-backups", options.KeepBackups); err != nil {
		return err
	}
	return choose(values, updateSetting, "--update", options.Update)
}

func trust(values map[string]string, keys string) (notes []wording.Text) {
	if known := values[keySetting]; known != "" && known != keys {
		notes = append(notes, wording.Say("the hub names other keys for its releases than at the last installation. This computer trusts only those from now on"))
	}
	values[keySetting] = keys
	return notes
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
	var withdrawn []string
	for capability := range strings.SplitSeq(cmp.Or(values[capabilitiesSetting], unnamedCapabilities), ",") {
		if capability = strings.TrimSpace(capability); capability != everyHubMay {
			withdrawn = append(withdrawn, capability)
		}
	}
	values[capabilitiesSetting] = everyHubMay
	assign(values, rootsSetting, "")
	assign(values, receiveSetting, "")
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
