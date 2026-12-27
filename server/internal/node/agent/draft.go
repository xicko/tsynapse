package agent

import (
	"strings"

	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

type liveText interface {
	opens(kind, tool string) string
	writes(block, text string)
	drops(block string)
	lands(block string, report func())
}

type draft struct {
	key   string
	kind  string
	tool  string
	block string
	text  strings.Builder
}

func (d *draft) write(live liveText, text string) {
	if text == "" {
		return
	}
	if d.block == "" || d.kind == livetext.Message {
		d.text.WriteString(shorten.Bytes(text, max(0, messageLimit-d.text.Len())))
	}
	if d.block == "" {
		if strings.TrimSpace(d.text.String()) == "" {
			return
		}
		d.block, text = live.opens(d.kind, d.tool), d.text.String()
	}
	live.writes(d.block, text)
}

func (d *draft) drop(live liveText) {
	if d.block != "" {
		live.drops(d.block)
	}
}

func (r run) lands(landing *draft, report func()) {
	if landing == nil || landing.block == "" {
		report()
		return
	}
	r.live.lands(landing.block, report)
}

func (r run) keeps(left []*draft) {
	for _, unfinished := range left {
		if unfinished.kind != livetext.Message || unfinished.block == "" {
			unfinished.drop(r.live)
			continue
		}
		r.lands(unfinished, func() { r.report.message(unfinished.text.String()) })
	}
}
