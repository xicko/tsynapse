package machine

import (
	"io/fs"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const board = "sys/class/dmi/id/"

func readLinux(system fs.FS) nodelink.Machine {
	text := func(name string) string {
		content, err := fs.ReadFile(system, name)
		if err != nil {
			return ""
		}
		return string(content)
	}
	found := nodelink.Machine{
		Kind:       kindOfChassis(text(board + "chassis_type")),
		Model:      modelOf(text(board+"sys_vendor"), text(board+"product_name")),
		System:     setting(text("etc/os-release"), "PRETTY_NAME"),
		ChosenName: setting(text("etc/machine-info"), "PRETTY_HOSTNAME"),
	}
	if version := meaningful(text(board + "product_version")); strings.HasPrefix(found.Model, lenovo) && version != "" {
		found.Model = modelOf(lenovo, version)
	}
	if found.Model == "" {
		found.Model = meaningful(text("proc/device-tree/model"))
	}
	if found.System == "" {
		found.System = "Linux"
	}
	return found
}

func setting(file, name string) string {
	for line := range strings.Lines(file) {
		key, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if !found || key != name {
			continue
		}
		if plain, err := strconv.Unquote(value); err == nil {
			return plain
		}
		return strings.Trim(value, "'")
	}
	return ""
}
