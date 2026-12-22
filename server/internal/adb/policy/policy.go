package policy

import (
	"errors"
	"fmt"
	"strings"
)

const maxArgumentBytes = 64 << 10

type verdict int

const (
	runsOnDevice verdict = iota + 1
	actsOnNode
	usesNodeFiles
)

var subcommands = map[string]verdict{
	"shell":          runsOnDevice,
	"exec-out":       runsOnDevice,
	"logcat":         runsOnDevice,
	"uninstall":      runsOnDevice,
	"reboot":         runsOnDevice,
	"root":           runsOnDevice,
	"unroot":         runsOnDevice,
	"remount":        runsOnDevice,
	"enable-verity":  runsOnDevice,
	"disable-verity": runsOnDevice,
	"get-state":      runsOnDevice,
	"get-serialno":   runsOnDevice,
	"get-devpath":    runsOnDevice,
	"features":       runsOnDevice,

	"kill-server":     actsOnNode,
	"start-server":    actsOnNode,
	"server":          actsOnNode,
	"nodaemon":        actsOnNode,
	"fork-server":     actsOnNode,
	"connect":         actsOnNode,
	"disconnect":      actsOnNode,
	"reconnect":       actsOnNode,
	"pair":            actsOnNode,
	"tcpip":           actsOnNode,
	"usb":             actsOnNode,
	"attach":          actsOnNode,
	"detach":          actsOnNode,
	"forward":         actsOnNode,
	"reverse":         actsOnNode,
	"ppp":             actsOnNode,
	"emu":             actsOnNode,
	"mdns":            actsOnNode,
	"devices":         actsOnNode,
	"track-devices":   actsOnNode,
	"wait-for-device": actsOnNode,

	"push":                  usesNodeFiles,
	"pull":                  usesNodeFiles,
	"sync":                  usesNodeFiles,
	"install":               usesNodeFiles,
	"install-multiple":      usesNodeFiles,
	"install-multi-package": usesNodeFiles,
	"sideload":              usesNodeFiles,
	"backup":                usesNodeFiles,
	"restore":               usesNodeFiles,
	"bugreport":             usesNodeFiles,
	"keygen":                usesNodeFiles,
}

func Check(arguments []string) (string, error) {
	if len(arguments) == 0 {
		return "", errors.New("name an adb command to run")
	}
	name := arguments[0]
	switch subcommands[name] {
	case runsOnDevice:
		return name, checkSize(arguments)
	case actsOnNode:
		return name, fmt.Errorf("adb %s acts on the computer that runs the node, not on the device", name)
	case usesNodeFiles:
		return name, fmt.Errorf("adb %s uses files on the computer that runs the node", name)
	}
	if strings.HasPrefix(name, "-") {
		return "", errors.New("adb options are set by the hub, start with a command such as shell")
	}
	return "", errors.New("this adb command is not allowed")
}

func checkSize(arguments []string) error {
	size := 0
	for _, argument := range arguments {
		if strings.ContainsRune(argument, 0) {
			return errors.New("an argument contains a zero byte")
		}
		size += len(argument)
	}
	if size > maxArgumentBytes {
		return fmt.Errorf("the arguments are longer than %d bytes", maxArgumentBytes)
	}
	return nil
}
