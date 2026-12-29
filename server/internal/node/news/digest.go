package news

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	mostAlone    = 10
	mostSingly   = 3
	mostSources  = 3
	mostQuoted   = 5
	longestQuote = 60
	ownTitle     = "tsynapse"
	bundlePrefix = "with "
)

func moreAbout(category string, count int) wording.Text {
	switch category {
	case "note":
		return wording.Say("%d more messages in Chat", count)
	case "jobs":
		return wording.Say("%d more messages from your jobs", count)
	case "agents":
		return wording.Say("%d more messages from your agents", count)
	case "devices":
		return wording.Say("%d more messages about your devices", count)
	default:
		return wording.Say("%d more messages", count)
	}
}

type piece struct {
	Message
	mark
	urgent bool
	source string
	isFile bool
	count  int
	chat   *chat

	missedBy string
}

type told struct {
	Message
	marks []mark
	lines []chatLine
}

type bundle struct {
	source string
	pieces []piece
}

func digest(ctx context.Context, pieces []piece) []told {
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
	return slices.Concat(oneByOne(ctx, alone), inOne(ctx, missed), bySource(ctx, joined))
}

func inOne(ctx context.Context, missed []piece) []told {
	if len(missed) <= mostSingly {
		return each(missed, piece.alone)
	}
	return []told{together(missed, Message{Title: missed[0].missedBy, Body: quoted(ctx, missed)})}
}

func (p piece) alone() told {
	if p.chat != nil {
		return p.chat.alone(p.Message)
	}
	p.Name = p.name
	return told{Message: p.Message, marks: []mark{p.mark}}
}

func together(pieces []piece, message Message) told {
	if first := pieces[0].name; first != "" {
		message.Name = bundlePrefix + first
	}
	message.About = commonPage(pieces)
	return told{Message: message, marks: slices.Concat(each(pieces, piece.marks)...)}
}

func (p piece) marks() []mark {
	if p.chat == nil {
		return []mark{p.mark}
	}
	return each(p.chat.arrived, markOf)
}

func (p piece) size() int {
	if p.chat == nil {
		return max(1, p.count)
	}
	return len(p.chat.arrived)
}

func oneByOne(ctx context.Context, pieces []piece) []told {
	var messages []told
	var left []piece
	for _, one := range pieces {
		if one.urgent || len(messages) < mostAlone {
			messages = append(messages, one.alone())
		} else {
			left = append(left, one)
		}
	}
	return append(messages, byPage(ctx, left)...)
}

func byPage(ctx context.Context, pieces []piece) []told {
	var messages []told
	for _, page := range grouped(pieces, func(one piece) string { return join(" ", one.About.Category, one.About.ChatWith) }) {
		if len(page.pieces) == 1 {
			messages = append(messages, page.pieces[0].alone())
			continue
		}
		title := say(ctx, moreAbout(page.pieces[0].About.Category, len(page.pieces)))
		messages = append(messages, together(page.pieces, Message{Title: title, Body: quoted(ctx, page.pieces)}))
	}
	return messages
}

func quoted(ctx context.Context, pieces []piece) string {
	named := each(pieces[:min(len(pieces), mostQuoted)], func(one piece) string {
		return quote(join(": ", one.Title, one.Body), longestQuote)
	})
	text := strings.Join(named, " · ")
	if more := len(pieces) - len(named); more > 0 {
		text = say(ctx, wording.Say("%s and %d more", text, more))
	}
	return text
}

func quote(text string, longest int) string {
	cut := shorten(text, longest)
	if cut != text {
		cut += "…"
	}
	return cut
}

func bySource(ctx context.Context, pieces []piece) []told {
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
	messages := each(bundles, func(one bundle) told { return one.message(ctx) })
	if len(others) > 0 {
		messages = append(messages, together(others, Message{Title: ownTitle, Body: say(ctx, wording.Say("%d more messages from your devices", len(others)))}))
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

func (b bundle) message(ctx context.Context) told {
	if len(b.pieces) == 1 {
		return b.pieces[0].alone()
	}
	total := 0
	for _, one := range b.pieces {
		total += one.size()
	}
	body := wording.Say("%d new messages", total)
	if b.pieces[0].isFile {
		body = wording.Say("%d new files", total)
	}
	return together(b.pieces, Message{Title: b.source, Body: say(ctx, body)})
}

func uncounted(ctx context.Context, pieces []piece) []piece {
	alone := slices.DeleteFunc(slices.Clone(pieces), func(one piece) bool { return one.source != "" })
	joined := len(pieces) - len(alone)
	if joined == 0 {
		return alone
	}
	example := pieces[slices.IndexFunc(pieces, func(one piece) bool { return one.source != "" })]
	body := wording.Say("More than %d new messages from your devices", joined)
	if example.isFile {
		body = wording.Say("More than %d new files from your devices", joined)
	}
	return append(alone, piece{Message: Message{
		Title: ownTitle,
		Body:  say(ctx, body),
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
