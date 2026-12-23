package battery

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
)

var withPower = []string{"Charging", "Full", "Not charging"}

type supply struct {
	directory string
	capacity  int
	charging  bool
}

func parsePowerSupplies(files fs.FS) (reading, error) {
	entries, err := fs.ReadDir(files, ".")
	if errors.Is(err, fs.ErrNotExist) {
		return reading{}, errNoBattery
	}
	if err != nil {
		return reading{}, fmt.Errorf("list the power supplies: %w", err)
	}
	var supplies []supply
	var failures []error
	for _, entry := range entries {
		if !isSystemBattery(files, entry.Name()) {
			continue
		}
		capacity, err := readNumber(files, entry.Name(), "capacity")
		if err != nil {
			failures = append(failures, err)
			continue
		}
		supplies = append(supplies, supply{
			directory: entry.Name(),
			capacity:  min(max(capacity, 0), 100),
			charging:  slices.Contains(withPower, readText(files, entry.Name(), "status")),
		})
	}
	if len(supplies) == 0 {
		return reading{}, errors.Join(append(failures, errNoBattery)...)
	}
	return combine(files, supplies), nil
}

func isSystemBattery(files fs.FS, directory string) bool {
	return readText(files, directory, "type") == "Battery" &&
		readText(files, directory, "scope") != "Device" &&
		readText(files, directory, "present") != "0"
}

func combine(files fs.FS, supplies []supply) reading {
	weights := weigh(files, supplies)
	total, filled := 0.0, 0.0
	charging := false
	for index, supply := range supplies {
		total += weights[index]
		filled += weights[index] * float64(supply.capacity)
		charging = charging || supply.charging
	}
	return reading{Level: int(math.Round(filled / total)), Charging: charging}
}

func weigh(files fs.FS, supplies []supply) []float64 {
	for _, attribute := range []string{"energy_full", "charge_full"} {
		weights := make([]float64, 0, len(supplies))
		for _, supply := range supplies {
			if full, err := readNumber(files, supply.directory, attribute); err == nil && full > 0 {
				weights = append(weights, float64(full))
			}
		}
		if len(weights) == len(supplies) {
			return weights
		}
	}
	weights := make([]float64, len(supplies))
	for index := range weights {
		weights[index] = 1
	}
	return weights
}

func readNumber(files fs.FS, directory, attribute string) (int, error) {
	content, err := fs.ReadFile(files, path.Join(directory, attribute))
	if err != nil {
		return 0, fmt.Errorf("read a power supply: %w", err)
	}
	number, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil {
		return 0, fmt.Errorf("read a power supply: %w", err)
	}
	return number, nil
}

func readText(files fs.FS, directory, attribute string) string {
	content, err := fs.ReadFile(files, path.Join(directory, attribute))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}
