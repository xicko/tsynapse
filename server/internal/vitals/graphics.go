package vitals

import (
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostCards       = 8
	longestCardName = 100
)

func graphicsOf(told []nodelink.GraphicsVitals) []GraphicsVitals {
	var cards []GraphicsVitals
	for _, one := range told[:min(len(told), mostCards)] {
		card := GraphicsVitals{Name: shorten.Line(one.Name, longestCardName), Asleep: one.Asleep}
		if one.BusyPercent != nil {
			busy := tenths(min(max(*one.BusyPercent, 0), wholeComputer))
			card.Percent = &busy
		}
		if one.Memory != nil {
			card.Memory = &MemoryVitals{UsedBytes: one.Memory.UsedBytes, TotalBytes: one.Memory.TotalBytes}
		}
		cards = append(cards, card)
	}
	return cards
}
