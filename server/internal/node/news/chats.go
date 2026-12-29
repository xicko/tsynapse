package news

import (
	"slices"
	"strings"
)

const (
	mostChatLines  = 3
	mostKeptLines  = 100
	longestEarlier = 40
)

type chatLine struct {
	mark
	sender string
	text   string
}

type chat struct {
	name    string
	shown   []chatLine
	arrived []chatLine
}

func (c *chat) alone(message Message) told {
	lines := slices.Concat(c.shown, c.arrived)
	lines = lines[max(0, len(lines)-mostKeptLines):]
	if len(lines) > 1 {
		message.Body = lastOf(lines)
	}
	message.Name = c.name
	return told{Message: message, marks: each(lines, markOf), lines: lines}
}

func markOf(line chatLine) mark { return line.mark }

func lastOf(lines []chatLine) string {
	lines = lines[max(0, len(lines)-mostChatLines):]
	parts := make([]string, 0, len(lines))
	for index, line := range lines {
		text := line.text
		if index < len(lines)-1 {
			text = quote(text, longestEarlier)
		}
		if index == 0 || line.sender != lines[index-1].sender {
			text = join(": ", line.sender, text)
		}
		parts = append(parts, text)
	}
	return shorten(strings.Join(parts, " · "), longestBody)
}

func (b *board) joinChats(pieces []piece) []piece {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	joined := make([]piece, 0, len(pieces))
	places := map[string]int{}
	for _, one := range pieces {
		if one.chat == nil {
			joined = append(joined, one)
			continue
		}
		whole := *one.chat
		if place, isKnown := places[whole.name]; isKnown {
			whole.shown, whole.arrived = joined[place].chat.shown, slices.Concat(whole.arrived, joined[place].chat.arrived)
			joined[place].chat = &whole
			continue
		}
		whole.shown = b.unreadLines(whole.name)
		one.chat = &whole
		places[whole.name] = len(joined)
		joined = append(joined, one)
	}
	return joined
}

func (b *board) unreadLines(name string) []chatLine {
	place := slices.IndexFunc(b.shown, func(one shownMessage) bool { return one.name == name })
	if place < 0 {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(b.shown[place].lines), func(line chatLine) bool { return b.isGone(line.mark) })
}
