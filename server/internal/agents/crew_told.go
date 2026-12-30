package agents

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	newsWrote      = " writes to you:"
	newsFailed     = " failed: "
	newsStopped    = " was stopped by the owner."
	newsAllowance  = " was stopped, because the allowance that the owner gave it is used up."
	newsMissed     = " did not get your message: "
	newsPaused     = "The owner stopped the turn of "
	newsRests      = ". It rests."
	newsLimit      = " reached its usage limit and "
	newsUnanswered = " stopped its turn, because the owner did not answer its request."
	newsEnded      = " ended its turn."
	newsBegun      = " began, because the owner allows workers of this project there."
	newsBranch     = " Its branch is "
	newsLeft       = " Open entries that it left for the owner: "
	newsSaid       = " Its last message:"
)

type AgentWorkerNews struct {
	Kind     string `json:"kind" enum:"message,failed,stopped,paused,limit,unanswered,ended,allowance,undelivered,begun,unstarted" doc:"What happened to the worker. Message means that it wrote to the manager, and undelivered that a message of the manager waited for room and did not reach it. Begun means that it waited for a yes of the owner, and unstarted that it waited and did not start. A new kind can come, show the text of the event"`
	Worker   string `json:"worker" doc:"What the worker is called"`
	Handle   string `json:"handle" doc:"The last characters of the id of its session. Empty for a worker that did not start"`
	Computer string `json:"computer"`
	Reason   string `json:"reason,omitempty" translate:"yes" doc:"Why it failed, did not start or did not get the message, or what it does after it reached its usage limit"`
	Branch   string `json:"branch,omitempty"`
	Left     int    `json:"left,omitempty" doc:"How many entries for the owner were open"`
	Said     string `json:"said,omitempty" doc:"The message, or the last answer of the worker"`
}

const whichWorker = `(.+?) \(([0-9a-f]{6})\) on (.+?)`

var (
	newsKinds = map[string]string{
		newsWrote:      noteMessage,
		newsFailed:     noteFailed,
		newsStopped:    noteStopped,
		newsAllowance:  noteAllowance,
		newsMissed:     noteUndelivered,
		newsLimit:      noteLimit,
		newsUnanswered: noteUnanswered,
		newsEnded:      noteEnded,
		newsBegun:      noteBegun,
	}
	newsHead    = regexp.MustCompile(`^` + whichWorker + `(` + anyOf(slices.Sorted(maps.Keys(newsKinds))) + `)(.*)$`)
	newsRest    = regexp.MustCompile(`^(?:(.*?)\.)??(?:` + newsBranch + `(\S+)\.)?(?:` + newsLeft + `(\d+)\.)?(?:` + newsSaid + `)?$`)
	newsPause   = regexp.MustCompile(`^` + newsPaused + whichWorker + regexp.QuoteMeta(newsRests) + `$`)
	heldMention = regexp.MustCompile(`(^|\s)\\@`)
)

func anyOf(texts []string) string {
	written := make([]string, 0, len(texts))
	for _, text := range texts {
		written = append(written, regexp.QuoteMeta(text))
	}
	return strings.Join(written, "|")
}

func newsIn(prompt string) []AgentWorkerNews {
	var news []AgentWorkerNews
	parts := strings.Split(prompt, "\n\n")
	for _, part := range parts[1:] {
		said, isQuoted := unquoted(part)
		if !isQuoted {
			told, isKnown := newsOfWorker(part)
			if !isKnown {
				return nil
			}
			news = append(news, told)
			continue
		}
		if len(news) == 0 || news[len(news)-1].Said != "" {
			return nil
		}
		news[len(news)-1].Said = said
	}
	return news
}

func newsOfWorker(line string) (AgentWorkerNews, bool) {
	if paused := newsPause.FindStringSubmatch(line); paused != nil {
		return AgentWorkerNews{Kind: notePaused, Worker: paused[1], Handle: paused[2], Computer: paused[3]}, true
	}
	head := newsHead.FindStringSubmatch(line)
	if head == nil {
		return newsOfUnstarted(line)
	}
	rest := newsRest.FindStringSubmatch(head[5])
	if rest == nil {
		return AgentWorkerNews{}, false
	}
	kind := newsKinds[head[4]]
	left, _ := strconv.Atoi(rest[3])
	told := AgentWorkerNews{Kind: kind, Worker: head[1], Handle: head[2], Computer: head[3], Reason: rest[1], Branch: rest[2], Left: left}
	return told, told.Reason == "" || kind == noteFailed || kind == noteLimit || kind == noteUndelivered
}

func unquoted(text string) (string, bool) {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		said, isQuoted := strings.CutPrefix(line, ">")
		if !isQuoted {
			return "", false
		}
		lines[index] = heldMention.ReplaceAllString(strings.TrimPrefix(said, " "), "$1@")
	}
	return strings.TrimSpace(strings.Join(lines, "\n")), true
}
