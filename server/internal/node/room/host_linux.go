package room

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

const usualDrive = "C:"

var (
	driveFileSystems = []string{"9p", "drvfs", "virtiofs"}
	driveFolder      = regexp.MustCompile(`^[a-z]$`)
	registryValue    = regexp.MustCompile(`^\s+(\S+)\s+REG_SZ\s+(.*?)\s*$`)
	driveInPath      = regexp.MustCompile(`^(?:\\\\\?\\)?([A-Za-z]:)\\`)
)

func windowsDrives(mounts string) map[string]string {
	drives := map[string]string{}
	for line := range strings.Lines(mounts) {
		fields := strings.Fields(line)
		if len(fields) < 3 || !slices.Contains(driveFileSystems, fields[2]) {
			continue
		}
		if letter := path.Base(fields[1]); driveFolder.MatchString(letter) {
			drives[strings.ToUpper(letter)+":"] = fields[1]
		}
	}
	return drives
}

type linux struct {
	id, name, drive string
}

func driveOfLinux(registry, ownName string) string {
	standard, installed := linuxesIn(registry)
	index := slices.IndexFunc(installed, func(one linux) bool { return ownName != "" && one.name == ownName })
	if index < 0 {
		index = slices.IndexFunc(installed, func(one linux) bool { return one.id == standard })
	}
	if index < 0 || installed[index].drive == "" {
		return usualDrive
	}
	return installed[index].drive
}

func linuxesIn(registry string) (standard string, installed []linux) {
	for line := range strings.Lines(registry) {
		if strings.HasPrefix(line, "HKEY_") {
			key := strings.TrimSpace(line)
			installed = append(installed, linux{id: key[strings.LastIndex(key, `\`)+1:]})
			continue
		}
		parts := registryValue.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		if parts == nil || len(installed) == 0 {
			continue
		}
		current := &installed[len(installed)-1]
		switch parts[1] {
		case "DefaultDistribution":
			standard = parts[2]
		case "DistributionName":
			current.name = parts[2]
		case "BasePath":
			if drive := driveInPath.FindStringSubmatch(parts[2]); drive != nil {
				current.drive = strings.ToUpper(drive[1])
			}
		}
	}
	return standard, installed
}
