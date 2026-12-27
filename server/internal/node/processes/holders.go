package processes

import (
	"cmp"
	"os"
	"slices"
)

type Holder struct {
	Port    uint16
	Program string
}

type Holders struct {
	seen map[string]Holder
}

func inOrder(held []Holder) []Holder {
	slices.SortFunc(held, func(a, b Holder) int { return cmp.Or(cmp.Compare(a.Port, b.Port), cmp.Compare(a.Program, b.Program)) })
	return slices.CompactFunc(held, func(a, b Holder) bool { return a.Port == b.Port })
}

func isForeign(running map[int]running, id int) bool {
	self := os.Getpid()
	if !running[id].isOwn {
		return false
	}
	for range len(running) {
		process, isKnown := running[id]
		if id == self {
			return false
		}
		if !isKnown || process.parent == id {
			return true
		}
		id = process.parent
	}
	return true
}
