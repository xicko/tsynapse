package news

import (
	"cmp"
	"fmt"
	"slices"
)

const (
	mostAlone    = 10
	mostSingly   = 3
	mostSources  = 3
	ownTitle     = "tsynapse"
	manyMessages = "%d more messages from your devices"
)

type piece struct {
	Message
	mark
	urgent bool
	source string
	noun   string
	count  int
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
	var alone, joined []piece
	for _, one := range pieces {
		if one.source == "" {
			alone = append(alone, one)
		} else {
			joined = append(joined, one)
		}
	}
	return append(oneByOne(alone), bySource(joined)...)
}

func (p piece) alone() told {
	p.Name = p.mark.name
	return told{Message: p.Message, marks: []mark{p.mark}}
}

func together(pieces []piece, message Message) told {
	if first := pieces[0].mark.name; first != "" {
		message.Name = "with " + first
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
	if len(left) > 0 {
		messages = append(messages, together(left, Message{Title: ownTitle, Body: fmt.Sprintf(manyMessages, len(left))}))
	}
	return messages
}

func bySource(pieces []piece) []told {
	if len(pieces) <= mostSingly {
		return each(pieces, piece.alone)
	}
	bundles := bundled(pieces)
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

func bundled(pieces []piece) []bundle {
	var bundles []bundle
	for _, one := range pieces {
		at := slices.IndexFunc(bundles, func(known bundle) bool { return known.source == one.source })
		if at < 0 {
			bundles = append(bundles, bundle{source: one.source})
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
	category := pieces[0].About.Category
	if slices.ContainsFunc(pieces, func(one piece) bool { return one.About.Category != category }) {
		return About{}
	}
	return About{Category: category}
}
