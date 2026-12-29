package wake

import (
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	networkCardsKey  = `SYSTEM\CurrentControlSet\Control\Class\{4d36e972-e325-11ce-bfc1-08002be10318}`
	fastStartupKey   = `SYSTEM\CurrentControlSet\Control\Session Manager\Power`
	startupPolicyKey = `SOFTWARE\Policies\Microsoft\Windows\System`
	fastStartupValue = "HiberbootEnabled"

	wakesFromSleep   = "*WakeOnMagicPacket"
	wakesFromStandby = "*ModernStandbyWoLMagicPacket"

	hibernationFile = 8
	modernStandby   = 20
)

type windowsSettings interface {
	Subkeys(path string) []string
	Text(path, name string) (string, bool)
	Number(path, name string) (uint64, bool)
	PowerCapabilities() []byte
	DevicesThatWake(allowed bool) []string
}

func windowsChecks(system windowsSettings, wired *card) []nodelink.WakeCheck {
	capabilities := system.PowerCapabilities()
	startup := nodelink.WakeCheck{Name: nodelink.WakeCheckFastStartup, State: fastStartup(system, capabilities)}
	if wired == nil {
		return []nodelink.WakeCheck{startup}
	}
	return []nodelink.WakeCheck{
		{Name: nodelink.WakeCheckMagicPacket, State: listensForPacket(system, capabilities, wired.id), Card: wired.name},
		{Name: nodelink.WakeCheckMayWake, State: mayWake(system, wired.model), Card: wired.name},
		startup,
	}
}

func listensForPacket(system windowsSettings, capabilities []byte, id string) nodelink.WakeCheckState {
	key, setting, isKnown := packetSetting(system, capabilities, id)
	if !isKnown {
		return nodelink.WakeCheckUnknown
	}
	value, _ := system.Text(key, setting)
	return stateOfSwitch(value)
}

func packetSetting(system windowsSettings, capabilities []byte, id string) (key, setting string, isKnown bool) {
	if len(capabilities) <= modernStandby || id == "" {
		return "", "", false
	}
	setting = wakesFromSleep
	if capabilities[modernStandby] != 0 {
		setting = wakesFromStandby
	}
	for _, name := range system.Subkeys(networkCardsKey) {
		key := networkCardsKey + `\` + name
		if found, isThere := system.Text(key, "NetCfgInstanceId"); isThere && strings.EqualFold(found, id) {
			return key, setting, true
		}
	}
	return "", "", false
}

func stateOfSwitch(value string) nodelink.WakeCheckState {
	switch value {
	case "1":
		return nodelink.WakeCheckOK
	case "0":
		return nodelink.WakeCheckMissing
	default:
		return nodelink.WakeCheckUnknown
	}
}

func mayWake(system windowsSettings, model string) nodelink.WakeCheckState {
	able := system.DevicesThatWake(false)
	hasTwin := slices.ContainsFunc(able, func(name string) bool { return strings.HasPrefix(name, model+" (") })
	if model == "" || hasTwin || !slices.Contains(able, model) {
		return nodelink.WakeCheckUnknown
	}
	return stateOf(slices.Contains(system.DevicesThatWake(true), model))
}

func fastStartup(system windowsSettings, capabilities []byte) nodelink.WakeCheckState {
	if len(capabilities) <= hibernationFile {
		return nodelink.WakeCheckUnknown
	}
	if capabilities[hibernationFile] == 0 {
		return nodelink.WakeCheckOK
	}
	for _, key := range []string{startupPolicyKey, fastStartupKey} {
		if value, isKnown := system.Number(key, fastStartupValue); isKnown {
			return stateOf(value == 0)
		}
	}
	return nodelink.WakeCheckUnknown
}
