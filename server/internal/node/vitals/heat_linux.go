package vitals

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
)

const (
	systemClasses = "/sys/class"

	thousandthsInOne = 1000
)

func thermometer() func(ctx context.Context) ([]stat, error) {
	return func(context.Context) ([]stat, error) { return sensorsBelow(os.DirFS(systemClasses)) }
}

func sensorsBelow(classes fs.FS) ([]stat, error) {
	inputs, inputProblem := fs.Glob(classes, "hwmon/hwmon*/temp*_input")
	places, placeProblem := fs.Glob(classes, "thermal/thermal_zone*")
	if err := errors.Join(inputProblem, placeProblem); err != nil {
		return nil, fmt.Errorf("list the sensors of Linux: %w", err)
	}
	var found []stat
	for _, input := range inputs {
		name := wordsIn(classes, path.Join(path.Dir(input), "name"))
		if !isNamed(name) {
			continue
		}
		if celsius, isKnown := degreesIn(classes, input); isKnown {
			found = append(found, sensorAt(classes, strings.TrimSuffix(input, "_input"), name, celsius))
		}
	}
	if slices.ContainsFunc(found, func(one stat) bool { return startsWithAny(one.SensorKey, processorSensors) }) {
		return found, nil
	}
	for _, place := range places {
		name := wordsIn(classes, path.Join(place, "type"))
		if !isNamed(name) {
			continue
		}
		if celsius, isKnown := degreesIn(classes, path.Join(place, "temp")); isKnown {
			found = append(found, stat{SensorKey: name + "_" + path.Base(place), Temperature: celsius})
		}
	}
	return found, nil
}

func sensorAt(classes fs.FS, sensor, chip string, celsius float64) stat {
	label := wordsIn(classes, sensor+"_label")
	if label == "" {
		label = path.Base(sensor)
	}
	critical, _ := degreesIn(classes, sensor+"_crit")
	return stat{SensorKey: chip + "_" + label, Temperature: celsius, Critical: critical}
}

func isNamed(name string) bool {
	return startsWithAny(name, processorSensors) || startsWithAny(name, zones)
}

func wordsIn(classes fs.FS, name string) string {
	content, err := fs.ReadFile(classes, name)
	if err != nil {
		return ""
	}
	return strings.Join(strings.Fields(strings.ToLower(string(content))), "_")
}

func degreesIn(classes fs.FS, name string) (celsius float64, isKnown bool) {
	thousandths, err := strconv.ParseFloat(wordsIn(classes, name), 64)
	return thousandths / thousandthsInOne, err == nil
}
