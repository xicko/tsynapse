package node

import (
	"context"
	"slices"
)

type Work struct {
	What  string `json:"what"`
	Own   bool   `json:"own,omitempty"`
	Brief bool   `json:"brief,omitempty"`
}

type Asker struct {
	Agent      string `json:"agent,omitempty"`
	InTerminal bool   `json:"inTerminal,omitempty"`
}

type working interface {
	Work(by Asker) []Work
}

func (n *Node) Work(by Asker) []Work {
	var all []Work
	for _, offer := range n.current() {
		if executor, canWork := offer.executor.(working); canWork && offer.isPrepared() {
			all = append(all, executor.Work(by)...)
		}
	}
	return all
}

func (n *Node) RestWhile(connected context.Context, by Asker) []Work {
	var work []Work
	obstacle, isNew := n.door.shut(func() string {
		work = n.Work(by)
		if index := slices.IndexFunc(work, func(one Work) bool { return !one.Own }); index >= 0 {
			return work[index].What
		}
		return ""
	})
	switch {
	case obstacle == "":
		if isNew {
			context.AfterFunc(connected, n.door.open)
		}
		return nil
	case !slices.ContainsFunc(work, func(one Work) bool { return !one.Own }):
		return append(work, Work{What: obstacle, Brief: true})
	default:
		return work
	}
}
