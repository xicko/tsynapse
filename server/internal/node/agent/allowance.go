package agent

import (
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	usageInterval = 5 * time.Minute
	mostLimits    = 8
	hoursInDay    = 24
)

type limitBoard struct {
	mutex sync.Mutex
	told  map[string][]nodelink.AgentLimit
	asked map[string]time.Time
}

func newLimitBoard() *limitBoard {
	return &limitBoard{told: map[string][]nodelink.AgentLimit{}, asked: map[string]time.Time{}}
}

func (b *limitBoard) tell(provider string, told []nodelink.AgentLimit) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	known := slices.Clone(b.told[provider])
	for _, limit := range told {
		limit.Name = cut(visible(limit.Name), nameLimit)
		limit.Used = min(max(limit.Used, 0), 100)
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

var claudeWindows = []struct{ key, name string }{
	{"five_hour", "5 hours"},
	{"seven_day", "7 days"},
	{"seven_day_opus", "7 days, Opus"},
	{"seven_day_sonnet", "7 days, Sonnet"},
}

func (l claudeLimit) window() (limit nodelink.AgentLimit, isKnown bool) {
	if l.Info.Used == nil {
		return nodelink.AgentLimit{}, false
	}
	for _, window := range claudeWindows {
		if window.key == l.Info.Type {
			return nodelink.AgentLimit{Name: window.name, Used: *l.Info.Used * 100, ResetsAt: resetOf(l.Info.ResetsAt)}, true
		}
	}
	return nodelink.AgentLimit{}, false
}

type claudeWindow struct {
	Name     string     `json:"display_name"`
	Used     *float64   `json:"utilization"`
	ResetsAt *time.Time `json:"resets_at"`
}

func (w claudeWindow) limit(name string) nodelink.AgentLimit {
	return nodelink.AgentLimit{Name: name, Used: *w.Used, ResetsAt: w.ResetsAt}
}

func claudeLimits(answer json.RawMessage) []nodelink.AgentLimit {
	var usage struct {
		Limits map[string]json.RawMessage `json:"rate_limits"`
	}
	if json.Unmarshal(answer, &usage) != nil {
		return nil
	}
	var limits []nodelink.AgentLimit
	for _, known := range claudeWindows {
		var window *claudeWindow
		if json.Unmarshal(usage.Limits[known.key], &window) == nil && window != nil && window.Used != nil {
			limits = append(limits, window.limit(known.name))
		}
	}
	var scoped []claudeWindow
	if json.Unmarshal(usage.Limits["model_scoped"], &scoped) == nil {
		for _, window := range scoped {
			if window.Used != nil && window.Name != "" {
				limits = append(limits, window.limit("7 days, "+window.Name))
			}
		}
	}
	return limits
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
		limits = append(limits, nodelink.AgentLimit{Name: name, Used: window.Used, ResetsAt: resetOf(window.ResetsAt)})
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
