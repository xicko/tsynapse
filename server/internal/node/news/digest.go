package news

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

const (
	mostAlone    = 10
	mostSingly   = 3
	mostSources  = 3
	mostQuoted   = 5
	longestQuote = 60
	ownTitle     = "tsynapse"
	manyMessages = "%d more messages from your devices"
	bundlePrefix = "with "
)

var nouns = map[string]string{
	"note":    "messages in Chat",
	"jobs":    "messages from your jobs",
	"agents":  "messages from your agents",
	"devices": "messages about your devices",
}

type piece struct {
	Message
	mark
	urgent bool
	source string
	noun   string
	count  int

	missedBy string
}

type told struct {
	Message
	marks []mark
}

type bundle struct {
	source string
	pieces []piece
}

func digest(pieces []piece) []told {
	var alone, missed, joined []piece
	for _, one := range pieces {
		switch {
		case one.missedBy != "":
			missed = append(missed, one)
		case one.source == "":
			alone = append(alone, one)
		default:
			joined = append(joined, one)
		}
	}
	return slices.Concat(oneByOne(alone), inOne(missed), bySource(joined))
}

func inOne(missed []piece) []told {
	if len(missed) <= mostSingly {
		return each(missed, piece.alone)
	}
	return []told{together(missed, Message{Title: missed[0].missedBy, Body: quoted(missed)})}
}

func (p piece) alone() told {
	p.Name = p.name
	return told{Message: p.Message, marks: []mark{p.mark}}
}

func together(pieces []piece, message Message) told {
	if first := pieces[0].name; first != "" {
		message.Name = bundlePrefix + first
	}
	message.About = commonPage(pieces)
	return told{Message: message, marks: each(pieces, func(one piece) mark { return one.mark })}
}

func oneByOne(pieces []piece) []told {
	var messages []told
	var left []piece
	for _, one := range pieces {
		if one.urgent || len(messages) < mostAlone {
			messages = append(messages, one.alone())
		} else {
			left = append(left, one)
		}
	}
	return append(messages, byPage(left)...)
}

func byPage(pieces []piece) []told {
	var messages []told
	for _, page := range grouped(pieces, func(one piece) string { return join(" ", one.About.Category, one.About.ChatWith) }) {
		if len(page.pieces) == 1 {
			messages = append(messages, page.pieces[0].alone())
			continue
		}
		noun := cmp.Or(nouns[page.pieces[0].About.Category], "messages")
		messages = append(messages, together(page.pieces, Message{Title: fmt.Sprintf("%d more %s", len(page.pieces), noun), Body: quoted(page.pieces)}))
	}
	return messages
}

func quoted(pieces []piece) string {
	named := each(pieces[:min(len(pieces), mostQuoted)], func(one piece) string {
		quote := shorten(join(": ", one.Title, one.Body), longestQuote)
		if quote != join(": ", one.Title, one.Body) {
			quote += "…"
		}
		return quote
	})
	text := strings.Join(named, " · ")
	if more := len(pieces) - len(named); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

func bySource(pieces []piece) []told {
	if len(pieces) <= mostSingly {
		return each(pieces, piece.alone)
	}
	bundles := grouped(pieces, func(one piece) string { return one.source })
	var others []piece
	if len(bundles) > mostSources {
		slices.SortStableFunc(bundles, func(one, other bundle) int { return cmp.Compare(len(other.pieces), len(one.pieces)) })
		for _, small := range bundles[mostSources-1:] {
			others = append(others, small.pieces...)
		}
		bundles = bundles[:mostSources-1]
	}
	messages := each(bundles, bundle.message)
	if len(others) > 0 {
		messages = append(messages, together(others, Message{Title: ownTitle, Body: fmt.Sprintf(manyMessages, len(others))}))
	}
	return messages
}

func grouped(pieces []piece, sourceOf func(piece) string) []bundle {
	var bundles []bundle
	for _, one := range pieces {
		source := sourceOf(one)
		at := slices.IndexFunc(bundles, func(known bundle) bool { return known.source == source })
		if at < 0 {
			bundles = append(bundles, bundle{source: source})
			at = len(bundles) - 1
		}
		bundles[at].pieces = append(bundles[at].pieces, one)
	}
	return bundles
}

func (b bundle) message() told {
	if len(b.pieces) == 1 {
		return b.pieces[0].alone()
	}
	total := 0
	for _, one := range b.pieces {
		total += max(1, one.count)
	}
	return together(b.pieces, Message{Title: b.source, Body: fmt.Sprintf("%d new %s", total, b.pieces[0].noun)})
}

func uncounted(pieces []piece) []piece {
	alone := slices.DeleteFunc(slices.Clone(pieces), func(one piece) bool { return one.source != "" })
	joined := len(pieces) - len(alone)
	if joined == 0 {
		return alone
	}
	example := pieces[slices.IndexFunc(pieces, func(one piece) bool { return one.source != "" })]
	return append(alone, piece{Message: Message{
		Title: ownTitle,
		Body:  fmt.Sprintf("More than %d new %s from your devices", joined, example.noun),
		About: About{Category: example.About.Category},
	}})
}

func commonPage(pieces []piece) About {
	page := About{Category: pieces[0].About.Category, ChatWith: pieces[0].About.ChatWith}
	if slices.ContainsFunc(pieces, func(one piece) bool {
		return one.About.Category != page.Category || one.About.ChatWith != page.ChatWith
	}) {
		return About{}
	}
	return page
}
