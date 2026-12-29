package notifications

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostLines         = 6
	mostShown         = 100
	mostConversations = 500
)

type shownPlace struct {
	deviceID string
	shownAs  string
}

type chatLine struct {
	title string
	body  string
}

type conversation struct {
	key    string
	shows  []uuid.UUID
	lines  []chatLine
	usedAt time.Time
}

type conversations struct {
	now func() time.Time

	mutex sync.Mutex
	open  map[shownPlace]*conversation
}

func newConversations(now func() time.Time) *conversations {
	return &conversations{now: now, open: map[shownPlace]*conversation{}}
}

func (c *conversations) add(deviceID string, item arrival) (key, text string, shows []string) {
	line := chatLine{title: item.content.Title, body: item.content.Body}
	if item.shownAs == "" {
		return pushKey(item.id), textOf([]chatLine{line}), nil
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	found := c.openAt(shownPlace{deviceID: deviceID, shownAs: item.shownAs})
	found.key = cmp.Or(found.key, pushKey(item.id))
	if !item.distinct {
		found.lines = nil
	}
	found.lines = append(found.lines, line)
	found.lines = found.lines[max(0, len(found.lines)-mostLines):]
	found.show(item.id)
	found.usedAt = c.now()
	return found.key, textOf(found.lines), pushKeys(found.shows)
}

func (c *conversations) addCode(deviceID string, item arrival) {
	if item.shownAs == "" {
		return
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	found := c.openAt(shownPlace{deviceID: deviceID, shownAs: item.shownAs})
	found.show(item.id)
	found.usedAt = c.now()
}

func (c *conversations) end(deviceID, shownAs string, dismissed []uuid.UUID) (shown []string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	place := shownPlace{deviceID: deviceID, shownAs: shownAs}
	found, isOpen := c.open[place]
	if !isOpen || !slices.Contains(dismissed, found.shows[len(found.shows)-1]) {
		return nil
	}
	delete(c.open, place)
	return pushKeys(found.shows)
}

func (c *conversations) openAt(place shownPlace) *conversation {
	found, isOpen := c.open[place]
	if !isOpen || c.now().Sub(found.usedAt) > copyUsefulFor {
		c.makeRoom()
		found = &conversation{}
		c.open[place] = found
	}
	return found
}

func (c *conversation) show(id uuid.UUID) {
	c.shows = append(c.shows, id)
	c.shows = c.shows[max(0, len(c.shows)-mostShown):]
}

func (c *conversations) makeRoom() {
	if len(c.open) < mostConversations {
		return
	}
	var oldest shownPlace
	for place, one := range c.open {
		if other, found := c.open[oldest]; !found || one.usedAt.Before(other.usedAt) {
			oldest = place
		}
	}
	delete(c.open, oldest)
}

func textOf(lines []chatLine) string {
	for {
		text := joinedLines(lines)
		if len(lines) == 1 || len([]rune(text)) <= pushTextLimit {
			return shorten.To(text, pushTextLimit)
		}
		lines = lines[1:]
	}
}

func joinedLines(lines []chatLine) string {
	var parts []string
	for index, line := range lines {
		if index == 0 || line.title != lines[index-1].title {
			parts = append(parts, line.title)
		}
		parts = append(parts, line.body)
	}
	return strings.TrimSpace(strings.Join(parts, "\n"))
}
