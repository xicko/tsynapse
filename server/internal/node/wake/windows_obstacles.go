package wake

import "github.com/xicko/tsynapse/server/internal/nodelink"

const (
	localMachine = `HKLM\`

	turnedOn  = "1"
	turnedOff = "0"
)

func windowsObstacles(system windowsSettings, wired card) []Obstacle {
	repairs := map[nodelink.WakeCheckName][]string{
		nodelink.WakeCheckMayWake: {"powercfg", "/deviceenablewake", wired.model},
	}
	if key, name, isKnown := packetSetting(system, system.PowerCapabilities(), wired.id); isKnown {
		repairs[nodelink.WakeCheckMagicPacket] = writeSetting(key, name, "REG_SZ", turnedOn)
	}
	if _, isRule := system.Number(startupPolicyKey, fastStartupValue); !isRule {
		repairs[nodelink.WakeCheckFastStartup] = writeSetting(fastStartupKey, fastStartupValue, "REG_DWORD", turnedOff)
	}
	var obstacles []Obstacle
	for _, check := range windowsChecks(system, &wired) {
		if repair := repairs[check.Name]; check.State == nodelink.WakeCheckMissing && repair != nil {
			obstacles = append(obstacles, Obstacle{Check: check.Name, Repair: repair})
		}
	}
	return obstacles
}

func writeSetting(key, name, kind, value string) []string {
	return []string{"reg", "add", localMachine + key, "/v", name, "/t", kind, "/d", value, "/f"}
}
