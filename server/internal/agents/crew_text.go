package agents

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	managerPrompt = "manager"
	crewPrompt    = "crew"

	taskOpening    = "The manager of this project, another agent, gives you this task:"
	messageOpening = "The manager of this project, another agent, writes:"
	newsOpening    = "News of the workers of this project, put together by tsynapse. The owner did not write this."
	newsShortened  = " Where " + shorten.LeftOut + " stands, the middle of a long message is left out. Read the whole message with read_worker when you need it."

	crewTextLimit  = 50_000
	crewSaidLimit  = 8_000
	crewTotalLimit = 40_000
	leastSaid      = 1_000

	keptSigns = "\n\t\u200c\u200d"
)

var lineEnds = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\v", "\n", "\f", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")

func crewSender(prompt string) string {
	switch {
	case strings.HasPrefix(prompt, taskOpening), strings.HasPrefix(prompt, messageOpening):
		return managerPrompt
	case strings.HasPrefix(prompt, newsOpening):
		return crewPrompt
	case strings.HasPrefix(prompt, repairOpening):
		return repairPrompt
	default:
		return ""
	}
}

func quoted(text string) string {
	printable := strings.Map(func(character rune) rune {
		if unicode.IsGraphic(character) || strings.ContainsRune(keptSigns, character) {
			return character
		}
		return -1
	}, lineEnds.Replace(storable(text)))
	var written strings.Builder
	for index, line := range strings.Split(strings.Trim(printable, "\n"), "\n") {
		if index > 0 {
			written.WriteByte('\n')
		}
		written.WriteString("> ")
		written.WriteString(withoutMentions(line))
	}
	return written.String()
}

func withoutMentions(line string) string {
	var written strings.Builder
	before := ' '
	for _, character := range line {
		if character == '@' && unicode.IsSpace(before) {
			written.WriteByte('\\')
		}
		written.WriteRune(character)
		before = character
	}
	return written.String()
}

func fromManager(opening, text string) string {
	return opening + "\n\n" + quoted(text)
}

func crewText(text, what string) (string, error) {
	switch {
	case strings.TrimSpace(text) == "":
		return "", crewRefusalError("Say " + what + ".")
	case utf8.RuneCountInString(text) > crewTextLimit:
		return "", crewRefusalError(fmt.Sprintf("This is too long. Write at most %d characters, and put the rest into a file.", crewTextLimit))
	default:
		return storable(text), nil
	}
}

func sentence(text string) string {
	first, size := utf8.DecodeRuneInString(text)
	if size == 0 {
		return text
	}
	return string(unicode.ToUpper(first)) + text[size:] + "."
}

func (s *Service) named(worker store.AgentSession, computer string) string {
	return fmt.Sprintf("%s (%s) on %s", calledIn(worker), handleOf(worker), computer)
}

func (s *Service) doing(worker store.AgentSession, ending string) string {
	since := roughly(s.now().Sub(worker.UpdatedAt)).String()
	switch {
	case isUnlaunched(worker):
		return "waits until its computer is ready"
	case worker.Continues == continuesLimit && worker.ContinueAt != nil:
		return fmt.Sprintf("waits for its usage limit, and continues by itself in about %s", roughly(worker.ContinueAt.Sub(s.now())))
	case worker.Continues == continuesRestart:
		return "was interrupted by a restart of its computer, and continues by itself"
	case isBusyWorker(worker) && !s.isLinked(worker.NodeID):
		return s.awaySays(worker.NodeID)
	case worker.State == stateStarting:
		return "starts"
	case worker.State == stateWorking && worker.LastTool != "":
		return fmt.Sprintf("works, and used %s last", worker.LastTool)
	case worker.State == stateWorking:
		return "works"
	case worker.State == stateWaiting:
		return "waits for an answer of the owner"
	case worker.State == stateIdle && worker.Unanswered != "":
		return fmt.Sprintf("stopped its turn %s ago, because the owner did not answer a request", since)
	case worker.State == stateIdle:
		return fmt.Sprintf("ended its turn %s ago", since)
	case worker.State == stateFailed:
		return fmt.Sprintf("failed %s ago: %s", since, shorten.Line(worker.Failure, detailLimit))
	case ending == noteEnded:
		return "was stopped by you " + since + " ago"
	case ending == noteAllowance:
		return "was stopped " + since + " ago, because the allowance that the owner gave it is used up"
	default:
		return fmt.Sprintf("was stopped by the owner %s ago", since)
	}
}

func (s *Service) workerLine(worker store.AgentSession, computer, ending string) string {
	parts := []string{s.named(worker, computer) + ", " + nameOf(worker.Provider) + ": " + s.doing(worker, ending)}
	switch {
	case worker.WorktreeRemoved:
		parts = append(parts, "its worktree was removed, so it cannot go on")
	case worker.WorktreeBranch != "":
		parts = append(parts, "branch "+worker.WorktreeBranch)
	}
	parts = append(parts, policyWords[mostOf(worker)])
	return strings.Join(parts, "; ")
}
