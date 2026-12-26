package vitals

import (
	"context"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	coldest = 0
	hottest = 130

	lowestLimit  = 60
	highestLimit = 125

	patience = 2 * time.Second
)

var (
	trueSensors      = []string{"k10temp_tdie", "zenpower_tdie"}
	processorSensors = []string{
		"coretemp", "k10temp", "zenpower", "x86_pkg_temp", "cpu", "soc",
		"PMU tdie", "PMU2 tdie", "pACC", "eACC", "SOC MTR", "TC0",
	}
	zones = []string{"acpitz", `\_TZ`, `ACPI\ThermalZone`}
)

type heat struct {
	ask     func(ctx context.Context) ([]stat, error)
	asking  singleflight.Group
	resting map[string]float64
	moving  map[string]bool
}

func (h *heat) read(ctx context.Context) *nodelink.TemperatureVitals {
	answers := h.asking.DoChan("", func() (any, error) { return h.ask(context.WithoutCancel(ctx)) })
	select {
	case <-ctx.Done():
		return nil
	case <-time.After(patience):
		return nil
	case answer := <-answers:
		found, _ := answer.Val.([]stat)
		return h.ofProcessor(found)
	}
}

func (h *heat) ofProcessor(found []stat) *nodelink.TemperatureVitals {
	h.watch(found)
	for _, names := range [][]string{trueSensors, processorSensors, zones} {
		if warmest, isKnown := h.warmest(found, names); isKnown {
			read := &nodelink.TemperatureVitals{Celsius: warmest.Temperature}
			if warmest.Critical >= lowestLimit && warmest.Critical <= highestLimit {
				read.LimitCelsius = warmest.Critical
			}
			return read
		}
	}
	return nil
}

func (h *heat) watch(found []stat) {
	if h.resting == nil {
		h.resting, h.moving = map[string]float64{}, map[string]bool{}
	}
	for _, one := range found {
		if before, isKnown := h.resting[one.SensorKey]; !isKnown {
			h.resting[one.SensorKey] = one.Temperature
		} else if before != one.Temperature {
			h.moving[one.SensorKey] = true
		}
	}
}

func (h *heat) warmest(found []stat, names []string) (warmest stat, isKnown bool) {
	for _, one := range found {
		if one.Temperature <= coldest || one.Temperature > hottest || !startsWithAny(one.SensorKey, names) {
			continue
		}
		if startsWithAny(one.SensorKey, zones) && !h.moving[one.SensorKey] {
			continue
		}
		if !isKnown || one.Temperature > warmest.Temperature {
			warmest, isKnown = one, true
		}
	}
	return warmest, isKnown
}

func startsWithAny(name string, beginnings []string) bool {
	for _, beginning := range beginnings {
		if strings.HasPrefix(name, beginning) {
			return true
		}
	}
	return false
}
