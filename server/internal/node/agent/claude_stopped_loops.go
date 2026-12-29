package agent

import (
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	refusedRound = "The owner stopped this loop."

	loopsPreface = "The owner stopped these scheduled prompts of this conversation, and they do not run any more: %s. " +
		"Remove those that CronList still shows with CronDelete, and do not schedule them again unless the owner asks for it."

	namedPromptLimit = 80
)

type stoppedLoop struct {
	nodelink.AgentLoop

	mayComeBack bool
	isTold      bool
}

type claudeRefusal struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
	Output   struct {
		Event     string `json:"hookEventName"`
		HidesText bool   `json:"suppressOriginalPrompt"`
	} `json:"hookSpecificOutput"`
}

func refusedByOwner() claudeRefusal {
	refused := claudeRefusal{Decision: "block", Reason: refusedRound}
	refused.Output.Event, refused.Output.HidesText = promptEvent, true
	return refused
}

func (l *claudeLoops) stop(loops []nodelink.AgentLoop, isWorking bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for _, loop := range loops {
		if slices.ContainsFunc(l.stopped, func(known stoppedLoop) bool { return known.ID == loop.ID }) {
			continue
		}
		l.remember(stoppedLoop{AgentLoop: loop, mayComeBack: isWorking && loop.PacesItself})
	}
}

func (l *claudeLoops) remember(loop stoppedLoop) {
	l.stopped = append(l.stopped[max(0, len(l.stopped)-nodelink.MostAgentLoops+1):], loop)
}

func (l *claudeLoops) marks(loops []nodelink.AgentLoop) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	before := l.told
	for index, loop := range loops {
		isNew := !slices.ContainsFunc(before, func(known nodelink.AgentLoop) bool { return known.ID == loop.ID })
		found := slices.IndexFunc(l.stopped, func(known stoppedLoop) bool {
			return known.ID == loop.ID || known.mayComeBack && loop.PacesItself && (isPrompt(known.Prompt, loop.Prompt) || known.Runs && isNew)
		})
		if found < 0 {
			continue
		}
		loops[index].Stopped = true
		if known := l.stopped[found]; known.ID != loop.ID {
			l.remember(stoppedLoop{AgentLoop: loop, isTold: known.isTold})
		}
	}
	for index := range l.stopped {
		l.stopped[index].mayComeBack = false
	}
	l.told = loops
}

func (l *claudeLoops) hasStopped() bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return len(l.stopped) > 0
}

func (l *claudeLoops) expects(content any) {
	text, isText := content.(string)
	if !isText {
		return
	}
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.sent = append(l.sent[max(0, len(l.sent)-nodelink.MostAgentLoops+1):], text)
}

func (l *claudeLoops) refuses(prompt, source string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if index := slices.Index(l.sent, prompt); index >= 0 {
		l.sent = slices.Delete(l.sent, index, index+1)
		return false
	}
	l.refused = slices.ContainsFunc(l.stopped, func(loop stoppedLoop) bool { return isPrompt(loop.Prompt, prompt) }) || source == ownPaceSource && l.hasOnlyStopped()
	return l.refused
}

func (l *claudeLoops) hasOnlyStopped() bool {
	isStopped := func(loop nodelink.AgentLoop) bool {
		return slices.ContainsFunc(l.stopped, func(known stoppedLoop) bool { return known.ID == loop.ID })
	}
	hasStopped := false
	for _, loop := range l.told {
		if loop.PacesItself && !isStopped(loop) {
			return false
		}
		hasStopped = hasStopped || loop.PacesItself
	}
	return hasStopped
}

func (l *claudeLoops) wasRefused() bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	refused := l.refused
	l.refused = false
	return refused
}

func (l *claudeLoops) farewell() string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	var names []string
	for index, loop := range l.stopped {
		if !loop.isTold {
			l.stopped[index].isTold = true
			names = append(names, fmt.Sprintf("%s (%s)", loop.ID, shorten.Line(loop.Prompt, namedPromptLimit)))
		}
	}
	if len(names) == 0 {
		return ""
	}
	return fmt.Sprintf(loopsPreface, strings.Join(names, ", "))
}

func isPrompt(kept, whole string) bool {
	clipped, _, isClipped := strings.Cut(kept, nodelink.LoopClipMark)
	return kept == whole || isClipped && strings.HasPrefix(strings.TrimSpace(whole), strings.TrimSpace(clipped))
}
