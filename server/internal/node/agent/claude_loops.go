package agent

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/jobs/cron"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudeClips     = 1000
	longestLateness = 30 * time.Minute
	ownPaceSource   = "loop_wakeup"
)

var claudeTimers = []string{"CronCreate", "ScheduleWakeup"}

type claudeCron struct {
	ID          string  `json:"id"`
	Schedule    string  `json:"schedule"`
	Recurring   bool    `json:"recurring"`
	Prompt      string  `json:"prompt"`
	PacesItself bool    `json:"loop"`
	NextAt      float64 `json:"next_fire_at"`
}

type claudeLoops struct {
	report reporter

	mutex   sync.Mutex
	long    []string
	stopped []stoppedLoop
	told    []nodelink.AgentLoop
	sent    []string
	refused bool
}

func (l *claudeLoops) hears(block claudeBlock) {
	var timer struct {
		Prompt string `json:"prompt"`
	}
	if !slices.Contains(claudeTimers, block.Name) || json.Unmarshal(block.Input, &timer) != nil || len(timer.Prompt) <= claudeClips {
		return
	}
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if !slices.Contains(l.long, timer.Prompt) {
		l.long = append(l.long[max(0, len(l.long)-nodelink.MostAgentLoops+1):], timer.Prompt)
	}
}

func (l *claudeLoops) tell(crons *[]claudeCron, now time.Time) {
	if crons == nil {
		return
	}
	loops := []nodelink.AgentLoop{}
	for _, told := range (*crons)[:min(len(*crons), nodelink.MostAgentLoops)] {
		if loop, isTimed := told.loop(now); isTimed {
			loop.Prompt = l.whole(loop.Prompt)
			loops = append(loops, loop)
		}
	}
	l.marks(loops)
	l.report.loops(loops)
}

func (l *claudeLoops) whole(prompt string) string {
	clipped, _, isClipped := strings.Cut(prompt, nodelink.LoopClipMark)
	if !isClipped {
		return prompt
	}
	l.mutex.Lock()
	defer l.mutex.Unlock()
	clipped = strings.TrimSpace(clipped)
	index := slices.IndexFunc(l.long, func(known string) bool { return strings.HasPrefix(strings.TrimSpace(known), clipped) })
	if index < 0 {
		return prompt
	}
	return l.long[index]
}

func (c claudeCron) loop(now time.Time) (loop nodelink.AgentLoop, isTimed bool) {
	schedule, err := cron.Parse(c.Schedule)
	if err != nil {
		return loop, false
	}
	next := schedule.Next(now, time.Local)
	gap := schedule.Next(next, time.Local).Sub(next)
	loop = nodelink.AgentLoop{ID: c.ID, Prompt: c.Prompt, NextAt: next, PacesItself: c.PacesItself}
	if c.Recurring {
		loop.Schedule, loop.EverySeconds = c.Schedule, int64(gap/time.Second)
		loop.NextAt = next.Add(min(gap/2, longestLateness))
	}
	if c.NextAt > 0 {
		loop.NextAt = time.UnixMilli(int64(c.NextAt))
	}
	loop.NextAt = loop.NextAt.UTC()
	return loop, true
}

func (c *claudeConversation) wakes(line []byte) {
	var told struct {
		State  string `json:"state"`
		Source string `json:"wakeup_source"`
	}
	if json.Unmarshal(line, &told) == nil && told.State == "started" && (told.Source == ownPaceSource || told.Source == "schedule_wakeup") {
		c.report.beginsRound(time.Now())
	}
}
