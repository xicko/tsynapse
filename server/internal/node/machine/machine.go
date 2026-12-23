package machine

import (
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	readTimeout = 5 * time.Second
	lenovo      = "Lenovo"
)

var (
	placeholders = []string{
		"to be filled by o.e.m.", "system product name", "system manufacturer", "system version", "default string",
		"not specified", "not applicable", "none", "n/a", "unknown", "o.e.m.", "oem", "empty", "invalid", "0", "standard",
	}
	companyEndings = []string{", inc.", " inc.", " inc", ", ltd.", " ltd.", " co.", " corporation", " corp.", " computer"}
	usualMakers    = map[string]string{
		"asustek": "ASUS", "gigabyte technology": "Gigabyte", "hewlett-packard": "HP",
		"lenovo": lenovo, "micro-star international": "MSI",
	}
)

func modelOf(maker, product string) string {
	maker, product = shortMaker(meaningful(maker)), meaningful(product)
	switch {
	case product == "":
		return maker
	case maker == "" || strings.HasPrefix(strings.ToLower(product), strings.ToLower(maker)):
		return product
	default:
		return maker + " " + product
	}
}

func meaningful(text string) string {
	text = strings.TrimSpace(strings.Trim(text, "\x00"))
	if slices.Contains(placeholders, strings.ToLower(text)) {
		return ""
	}
	return text
}

func shortMaker(name string) string {
	for shortened := true; shortened; {
		shortened = false
		for _, ending := range companyEndings {
			if len(name) > len(ending) && strings.EqualFold(name[len(name)-len(ending):], ending) {
				name, shortened = strings.TrimRight(name[:len(name)-len(ending)], " ,"), true
			}
		}
	}
	if usual, found := usualMakers[strings.ToLower(name)]; found {
		return usual
	}
	return name
}

func kindOfChassis(chassis string) nodelink.MachineKind {
	switch strings.TrimSpace(chassis) {
	case "3", "4", "5", "6", "7", "13", "15", "16", "24", "34", "35", "36":
		return nodelink.KindDesktop
	case "8", "9", "10", "14", "31", "32":
		return nodelink.KindLaptop
	case "11":
		return nodelink.KindPhone
	case "30":
		return nodelink.KindTablet
	case "1", "17", "23", "25", "28", "29":
		return nodelink.KindServer
	default:
		return nodelink.KindUnknown
	}
}
