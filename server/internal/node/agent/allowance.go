package agent

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	usageInterval = 5 * time.Minute
	mostLimits    = 8
	hoursInDay    = 24
	shortWindow   = 5 * 60
	longWindow    = 7 * hoursInDay * 60
)

type limitBoard struct {
	mutex sync.Mutex
	told  map[string][]nodelink.AgentLimit
	asked map[string]time.Time
	news  chan struct{}
}

func newLimitBoard() *limitBoard {
	return &limitBoard{told: map[string][]nodelink.AgentLimit{}, asked: map[string]time.Time{}, news: make(chan struct{}, 1)}
}

func (b *limitBoard) tell(provider string, told []nodelink.AgentLimit) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	earlier := b.told[provider]
	known := slices.Clone(earlier)
	for _, limit := range told {
		limit = tidyLimit(limit)
		place := slices.IndexFunc(known, func(earlier nodelink.AgentLimit) bool { return earlier.Name == limit.Name })
		switch {
		case limit.Name == "":
		case place >= 0:
			known[place] = limit
		case len(known) < mostLimits:
			known = append(known, limit)
		}
	}
	b.told[provider] = known
	if !slices.EqualFunc(earlier, known, isSameLimit) {
		poke.Send(b.news)
	}
}

func (b *limitBoard) replace(provider string, told []nodelink.AgentLimit) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.told[provider] = slices.Clone(told[:min(len(told), mostLimits)])
}

func tidyLimit(limit nodelink.AgentLimit) nodelink.AgentLimit {
	limit.Name = shorten.Bytes(visible(limit.Name), nameLimit)
	limit.Used = min(max(limit.Used, 0), 100)
	return limit
}

func isSameLimit(left, right nodelink.AgentLimit) bool {
	if left.Name != right.Name || math.Round(left.Used) != math.Round(right.Used) || (left.ResetsAt == nil) != (right.ResetsAt == nil) {
		return false
	}
	return left.ResetsAt == nil || left.ResetsAt.Sub(*right.ResetsAt).Abs() < sameReset
}

func (b *limitBoard) of(provider string) []nodelink.AgentLimit {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	now := time.Now()
	return slices.DeleteFunc(slices.Clone(b.told[provider]), func(limit nodelink.AgentLimit) bool {
		return limit.ResetsAt != nil && limit.ResetsAt.Before(now)
	})
}

func (b *limitBoard) isDue(provider string) bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	now := time.Now()
	if now.Sub(b.asked[provider]) < usageInterval {
		return false
	}
	b.asked[provider] = now
	return true
}

func resetOf(seconds int64) *time.Time {
	if reset, known := resetAt(seconds); known {
		return &reset
	}
	return nil
}

var claudeWindows = []struct {
	key, name string
	minutes   int64
}{
	{"five_hour", "5 hours", shortWindow},
	{"seven_day", "7 days", longWindow},
	{"seven_day_opus", "7 days, Opus", longWindow},
	{"seven_day_sonnet", "7 days, Sonnet", longWindow},
}

func (l claudeLimit) window() (limit nodelink.AgentLimit, isKnown bool) {
	if l.Info.Used == nil {
		return nodelink.AgentLimit{}, false
	}
	for _, window := range claudeWindows {
		if window.key == l.Info.Type {
			return nodelink.AgentLimit{Name: window.name, Used: *l.Info.Used * 100, ResetsAt: resetOf(l.Info.ResetsAt), WindowMinutes: window.minutes}, true
		}
	}
	return nodelink.AgentLimit{}, false
}

type claudeWindow struct {
	Name     string     `json:"display_name"`
	Used     *float64   `json:"utilization"`
	ResetsAt *time.Time `json:"resets_at"`
}

func (w claudeWindow) limit(name string, minutes int64) nodelink.AgentLimit {
	return nodelink.AgentLimit{Name: name, Used: *w.Used, ResetsAt: w.ResetsAt, WindowMinutes: minutes}
}

type claudeAllowance struct {
	Limits map[string]json.RawMessage `json:"rate_limits"`
}

func claudeLimits(answer json.RawMessage) []nodelink.AgentLimit {
	var usage claudeAllowance
	if json.Unmarshal(answer, &usage) != nil {
		return nil
	}
	return usage.known()
}

func (u claudeAllowance) known() []nodelink.AgentLimit {
	var limits []nodelink.AgentLimit
	for _, known := range claudeWindows {
		limits = addWindow(limits, known.name, known.minutes, claudeWindowIn(u.Limits[known.key]))
	}
	var scoped []claudeWindow
	if json.Unmarshal(u.Limits["model_scoped"], &scoped) == nil {
		for _, window := range scoped {
			if window.Name != "" {
				limits = addWindow(limits, weeklyOf(window.Name), longWindow, &window)
			}
		}
	}
	return limits
}

func (u claudeAllowance) beside() []nodelink.AgentLimit {
	known := u.known()
	limits := slices.Clone(known)
	for _, key := range slices.Sorted(maps.Keys(u.Limits)) {
		if span, isWeekly := strings.CutPrefix(key, "seven_day_"); isWeekly {
			limits = addWindow(limits, weeklyOf(strings.ReplaceAll(span, "_", " ")), longWindow, claudeWindowIn(u.Limits[key]))
		}
	}
	return limits[len(known):]
}

func weeklyOf(name string) string {
	return "7 days, " + name
}

func addWindow(limits []nodelink.AgentLimit, name string, minutes int64, window *claudeWindow) []nodelink.AgentLimit {
	isKnown := slices.ContainsFunc(limits, func(limit nodelink.AgentLimit) bool { return strings.EqualFold(limit.Name, name) })
	if window == nil || window.Used == nil || isKnown {
		return limits
	}
	return append(limits, window.limit(name, minutes))
}

func claudeWindowIn(told json.RawMessage) *claudeWindow {
	var window *claudeWindow
	if json.Unmarshal(told, &window) != nil {
		return nil
	}
	return window
}

func (c *claudeConversation) askUsage() {
	if c.run.limits == nil || !c.run.limits.isDue(claudeName) {
		return
	}
	_ = c.ask(map[string]any{"subtype": "get_usage", "skip_behaviors": true}, func(answer json.RawMessage, failure error) {
		if failure == nil {
			c.run.limits.tell(claudeName, claudeLimits(answer))
		}
	})
}

func (l codexLimit) windows() []nodelink.AgentLimit {
	var limits []nodelink.AgentLimit
	for _, window := range []*codexWindow{l.Primary, l.Secondary} {
		if window == nil || window.Minutes <= 0 {
			continue
		}
		name := spanOf(time.Duration(window.Minutes) * time.Minute)
		if l.Name != "" {
			name += ", " + l.Name
		}
		limits = append(limits, nodelink.AgentLimit{Name: name, Used: window.Used, ResetsAt: resetOf(window.ResetsAt), WindowMinutes: window.Minutes})
	}
	return limits
}

func spanOf(span time.Duration) string {
	hours := max(1, int(span.Round(time.Hour)/time.Hour))
	count, unit := hours, "hour"
	if hours > hoursInDay && hours%hoursInDay == 0 {
		count, unit = hours/hoursInDay, "day"
	}
	if count > 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", count, unit)
}

func (c *codexConversation) allows(params json.RawMessage) {
	var told struct {
		Limit codexLimit `json:"rateLimits"`
	}
	if c.run.limits != nil && json.Unmarshal(params, &told) == nil {
		c.run.limits.tell(codexName, told.Limit.windows())
	}
}
