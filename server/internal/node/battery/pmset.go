package battery

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var internalBattery = regexp.MustCompile(`(?m)^\s*-InternalBattery-\d+[^\t\n]*\t(\d{1,3})%;([^;\n]*)(.*)$`)

func parsePmset(output string) (reading, error) {
	if !strings.HasPrefix(output, "Now drawing from") {
		return reading{}, errors.New("pmset answered in an unknown format")
	}
	for _, match := range internalBattery.FindAllStringSubmatch(output, -1) {
		if strings.Contains(match[3], "present: false") {
			continue
		}
		level, err := strconv.Atoi(match[1])
		if err != nil {
			return reading{}, err
		}
		state := strings.TrimSpace(match[2])
		return reading{Level: min(level, 100), Charging: state == "charging" || state == "finishing charge"}, nil
	}
	return reading{}, errNoBattery
}
