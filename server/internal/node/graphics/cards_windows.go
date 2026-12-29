package graphics

import (
	"context"

	"golang.org/x/sys/windows/registry"

	"github.com/xicko/tsynapse/server/internal/node/management"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	knownAdapters = `SOFTWARE\Microsoft\DirectX`

	askForEngines = "SELECT Name, UtilizationPercentage FROM Win32_PerfFormattedData_GPUPerformanceCounters_GPUEngine"
	askForMemory  = "SELECT Name, DedicatedUsage FROM Win32_PerfFormattedData_GPUPerformanceCounters_GPUAdapterMemory"
)

func lookAtCards() func(ctx context.Context) []nodelink.GraphicsVitals {
	windows := &management.Service{}
	return func(context.Context) []nodelink.GraphicsVitals {
		var engines []engineLoad
		var memories []memoryInUse
		if windows.Ask(askForMemory, &memories) != nil || windows.Ask(askForEngines, &engines) != nil {
			return nil
		}
		return cardsOf(readAdapters(), engines, memories)
	}
}

func readAdapters() []adapter {
	all, err := registry.OpenKey(registry.LOCAL_MACHINE, knownAdapters, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer all.Close()
	names, err := all.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}
	var adapters []adapter
	for _, name := range names {
		if one, isKnown := readAdapter(name); isKnown {
			adapters = append(adapters, one)
		}
	}
	return adapters
}

func readAdapter(key string) (adapter, bool) {
	opened, err := registry.OpenKey(registry.LOCAL_MACHINE, knownAdapters+`\`+key, registry.QUERY_VALUE)
	if err != nil {
		return adapter{}, false
	}
	defer opened.Close()
	place, _, placeProblem := opened.GetIntegerValue("AdapterLuid")
	name, _, nameProblem := opened.GetStringValue("Description")
	if placeProblem != nil || nameProblem != nil {
		return adapter{}, false
	}
	vendor, _, _ := opened.GetIntegerValue("VendorId")
	memory, _, _ := opened.GetIntegerValue("DedicatedVideoMemory")
	return adapter{place: placeOf(place), name: name, vendor: vendor, memory: memory}, true
}
