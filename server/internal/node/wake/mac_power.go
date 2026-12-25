package wake

import (
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	onAdapter  = "AC Power"
	onBattery  = "Battery Power"
	forNetwork = "womp"
)

func macChecks(settings string) []nodelink.WakeCheck {
	sources := parsePowerSources(settings)
	access := nodelink.WakeCheck{Name: nodelink.WakeCheckNetworkAccess, State: stateOfSwitch(sources[onAdapter][forNetwork])}
	battery, isPortable := sources[onBattery]
	if !isPortable {
		return []nodelink.WakeCheck{access}
	}
	limit := nodelink.WakeCheck{Name: nodelink.WakeCheckBattery, State: nodelink.WakeCheckLimited}
	if battery[forNetwork] == "1" {
		limit.State = nodelink.WakeCheckOK
	}
	return []nodelink.WakeCheck{access, limit}
}

func parsePowerSources(settings string) map[string]map[string]string {
	sources := map[string]map[string]string{}
	var current map[string]string
	for line := range strings.Lines(settings) {
		line = strings.TrimRight(line, "\r\n")
		if source, isHeading := strings.CutSuffix(line, ":"); isHeading && !strings.HasPrefix(line, " ") {
			current = map[string]string{}
			sources[source] = current
			continue
		}
		if fields := strings.Fields(line); len(fields) >= 2 && current != nil {
			current[fields[0]] = fields[1]
		}
	}
	return sources
}
