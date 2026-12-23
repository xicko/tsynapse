package release

import (
	"fmt"
	"strconv"
	"strings"
)

type System struct {
	OS    string
	Arch  string
	MacOS int
}

func (r Release) ProgramFor(system System) (Program, error) {
	var chosen *Program
	oldest := 0
	for index := range r.Programs {
		program := &r.Programs[index]
		if program.OS != system.OS || program.Arch != system.Arch {
			continue
		}
		minimum := majorOf(program.MinimumSystem)
		if minimum > system.MacOS {
			if oldest == 0 || minimum < oldest {
				oldest = minimum
			}
			continue
		}
		if chosen == nil || minimum > majorOf(chosen.MinimumSystem) {
			chosen = program
		}
	}
	switch {
	case chosen != nil:
		return *chosen, nil
	case oldest > 0:
		return Program{}, fmt.Errorf("%s needs macOS %d or newer, this computer has macOS %d", r.Version, oldest, system.MacOS)
	default:
		return Program{}, fmt.Errorf("%s has no tsyn for %s on %s", r.Version, system.OS, system.Arch)
	}
}

func majorOf(version string) int {
	major, _, _ := strings.Cut(version, ".")
	number, err := strconv.Atoi(major)
	if err != nil {
		return 0
	}
	return number
}
