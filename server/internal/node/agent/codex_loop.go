package agent

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	loopMessage = "/loop"
	loopUsage   = "write what to repeat, for example /loop 10m look at the build"

	usualPause = 10 * time.Minute
)

var (
	pauseFirst = regexp.MustCompile(`(?is)^(\d{1,5})\s*(s|m|h|d)\s+(.+)$`)
	pauseLast  = regexp.MustCompile(`(?is)^(.+?)[\s,]+every\s+(?:(\d{1,5})\s*)?(s|m|h|d|seconds?|minutes?|hours?|days?|min|sec)$`)

	pauseUnits = map[string]time.Duration{"s": time.Second, "m": time.Minute, "h": time.Hour, "d": 24 * time.Hour}
)

func (p prompt) loop() (loop nodelink.AgentLoop, isLoop bool) {
	rest, isLoop := strings.CutPrefix(strings.TrimSpace(p.text), loopMessage)
	if !isLoop || rest != "" && !unicode.IsSpace([]rune(rest)[0]) {
		return loop, false
	}
	rest = strings.TrimSpace(rest)
	pause := usualPause
	if found := pauseFirst.FindStringSubmatch(rest); found != nil {
		pause, rest = pauseOf(found[1], found[2]), found[3]
	} else if found := pauseLast.FindStringSubmatch(rest); found != nil {
		pause, rest = pauseOf(found[2], found[3]), found[1]
	}
	return nodelink.AgentLoop{Prompt: strings.TrimSpace(rest), EverySeconds: int64(pause / time.Second)}, true
}

func pauseOf(count, unit string) time.Duration {
	number, err := strconv.Atoi(count)
	if err != nil {
		number = 1
	}
	pause := time.Duration(number) * pauseUnits[strings.ToLower(unit[:1])]
	return min(max((pause+time.Minute-1).Truncate(time.Minute), nodelink.ShortestLoopPause), nodelink.LongestLoopPause)
}

func (p prompt) asksForNoLoop() bool {
	loop, isLoop := p.loop()
	return isLoop && loop.Prompt == ""
}

func setsLoop(talk conversation, said prompt) *nodelink.AgentLoop {
	loop, isLoop := said.loop()
	if _, isCodex := talk.(*codexConversation); !isCodex || !isLoop || loop.Prompt == "" {
		return nil
	}
	return &loop
}
