package graphics

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const newEntry = "+-o "

var (
	macModel = regexp.MustCompile(`"model" = "([^"]+)"`)
	macBusy  = regexp.MustCompile(`"Device Utilization %"=(\d+)`)
	macMaker = regexp.MustCompile(`^(AMD|Intel|NV)`)
)

func readMacRegistry(told string) []nodelink.GraphicsVitals {
	var cards []nodelink.GraphicsVitals
	entries := strings.Split(told, newEntry)
	for _, entry := range entries[1:] {
		card := nodelink.GraphicsVitals{Name: macName(entry)}
		if card.Name == "" {
			continue
		}
		if found := macBusy.FindStringSubmatch(entry); found != nil {
			if busy, err := strconv.ParseFloat(found[1], 64); err == nil {
				card.BusyPercent = &busy
			}
		}
		cards = append(cards, card)
	}
	return cards
}

func macName(entry string) string {
	if model := macModel.FindStringSubmatch(entry); model != nil {
		return model[1]
	}
	maker := macMaker.FindString(entry)
	if maker == "NV" {
		return "NVIDIA"
	}
	return maker
}
