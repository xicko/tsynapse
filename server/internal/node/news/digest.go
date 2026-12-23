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
	urgent bool
	source string
	noun   string
	count  int
}

type bundle struct {
	source string
	pieces []piece
}

func digest(pieces []piece) []Message {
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

func oneByOne(pieces []piece) []Message {
	var messages []Message
	var left []piece
	for _, one := range pieces {
		if one.urgent || len(messages) < mostAlone {
			messages = append(messages, one.Message)
		} else {
			left = append(left, one)
		}
	}
	if len(left) > 0 {
		messages = append(messages, Message{Title: ownTitle, Body: fmt.Sprintf(manyMessages, len(left)), About: commonPage(left)})
	}
	return messages
}

func bySource(pieces []piece) []Message {
	if len(pieces) <= mostSingly {
		return each(pieces, func(one piece) Message { return one.Message })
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
		messages = append(messages, Message{Title: ownTitle, Body: fmt.Sprintf(manyMessages, len(others)), About: commonPage(others)})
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

func (b bundle) message() Message {
	if len(b.pieces) == 1 {
		return b.pieces[0].Message
	}
	total := 0
	for _, one := range b.pieces {
		total += max(1, one.count)
	}
	return Message{Title: b.source, Body: fmt.Sprintf("%d new %s", total, b.pieces[0].noun), About: commonPage(b.pieces)}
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
