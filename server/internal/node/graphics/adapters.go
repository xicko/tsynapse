package graphics

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	microsoftVendor = 0x1414
	wholePercent    = 100
)

var counterName = regexp.MustCompile(`(?i)(?:^|_)luid_0x([0-9a-f]{8})_0x([0-9a-f]{8})_phys_(\d+)(?:_eng_(\d+))?`)

type adapter struct {
	place  string
	name   string
	vendor uint64
	memory uint64
}

type engineLoad struct {
	Name                  string
	UtilizationPercentage uint64
}

type memoryInUse struct {
	Name           string
	DedicatedUsage uint64
}

func placeOf(locallyUnique uint64) string {
	return fmt.Sprintf("%016x", locallyUnique)
}

func cardsOf(adapters []adapter, engines []engineLoad, memories []memoryInUse) []nodelink.GraphicsVitals {
	busy := busiestEngines(engines)
	used := map[string]uint64{}
	for _, memory := range memories {
		if place, _, isKnown := readCounter(memory.Name); isKnown {
			used[place] += memory.DedicatedUsage
		}
	}
	var cards []nodelink.GraphicsVitals
	for _, one := range adapters {
		inUse, isHere := used[one.place]
		if !isHere || one.vendor == microsoftVendor {
			continue
		}
		card := nodelink.GraphicsVitals{Name: one.name}
		if percent, isKnown := busy[one.place]; isKnown {
			card.BusyPercent = &percent
		}
		if one.memory > 0 {
			card.Memory = &nodelink.MemoryVitals{UsedBytes: min(bounded(inUse), bounded(one.memory)), TotalBytes: bounded(one.memory)}
		}
		cards = append(cards, card)
	}
	return cards
}

func busiestEngines(engines []engineLoad) map[string]float64 {
	loads := map[[2]string]uint64{}
	for _, engine := range engines {
		if place, part, isKnown := readCounter(engine.Name); isKnown {
			loads[[2]string{place, part}] += engine.UtilizationPercentage
		}
	}
	busiest := map[string]float64{}
	for of, load := range loads {
		busiest[of[0]] = max(busiest[of[0]], float64(min(load, wholePercent)))
	}
	return busiest
}

func readCounter(name string) (place, part string, isKnown bool) {
	found := counterName.FindStringSubmatch(name)
	if found == nil {
		return "", "", false
	}
	return strings.ToLower(found[1] + found[2]), found[3] + "/" + found[4], true
}

func bounded(bytes uint64) int64 {
	return int64(min(bytes, math.MaxInt64))
}
