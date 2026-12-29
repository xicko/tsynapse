package core

import (
	"slices"

	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	PolicyReadOnly = "read_only"
	PolicyAsk      = "ask"
	PolicyEdit     = "edit"
	PolicyAuto     = "auto"
)

var PoliciesByReach = []string{PolicyReadOnly, PolicyAsk, PolicyEdit, PolicyAuto}

func ReachOf(policy string) int {
	return max(slices.Index(PoliciesByReach, policy), 0)
}

func WhatItDoes(policy string) wording.Text {
	switch policy {
	case PolicyAuto:
		return wording.Say("it works without asking")
	case PolicyEdit:
		return wording.Say("it changes files without asking")
	case PolicyReadOnly:
		return wording.Say("it only reads")
	default:
		return wording.Say("it asks before each change")
	}
}
