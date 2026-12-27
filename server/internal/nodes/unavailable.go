package nodes

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const longestReason = 300

type UnavailableCapability struct {
	Capability string `json:"capability" enum:"battery,wake,power,adb,terminal,agent,files,folders,notifications,backup"`
	Reason     string `json:"reason" doc:"What the node said about it" translate:"yes"`
}

func lacking(offered nodelink.Offer) []UnavailableCapability {
	lacks := []UnavailableCapability{}
	for _, capability := range knownCapabilities {
		index := slices.IndexFunc(offered.Unavailable, func(lack nodelink.Unavailable) bool { return lack.Capability == capability })
		if index < 0 || slices.Contains(offered.Capabilities, capability) {
			continue
		}
		lacks = append(lacks, UnavailableCapability{Capability: string(capability), Reason: readable(offered.Unavailable[index].Reason)})
	}
	return lacks
}

func readable(reason string) string {
	plain := []rune(strings.Map(func(character rune) rune {
		if unicode.IsPrint(character) {
			return character
		}
		return ' '
	}, reason))
	if len(plain) > longestReason {
		return string(plain[:longestReason-1]) + "…"
	}
	return string(plain)
}

func storedLacks(encoded []byte) ([]UnavailableCapability, error) {
	var lacks []UnavailableCapability
	return lacks, json.Unmarshal(encoded, &lacks)
}
