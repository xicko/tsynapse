package agents

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	noteUnstarted = "unstarted"

	unstartedOpens = "The worker "
	unstartedOn    = " did not start on "
	reasonOfNo     = " The reason: "

	toldUnwanted  = "you do not allow workers of this project there"
	toldRefusal   = "you do not allow workers of this project there: %s"
	toldSilence   = "you did not answer in time, and that is a no"
	toldTakenBack = "you took the permission back before it started"
	toldStopped   = "you stopped the manager before it started"
	toldClosed    = "the request was closed before you answered"
	toldMoved     = "the agent that asked for it belongs to another project now"
	toldFull      = "the project has as many workers as it may have now"
	toldNoRoom    = "no computer has room for another worker now"
	toldElse      = "it was not possible, and the manager knows why"
)

var (
	unstartedLine = regexp.MustCompile(`^` + unstartedOpens + `("(?:[^"\\]|\\.)*")` + unstartedOn + `(.+?)\. (.+)$`)
	inOwnersWords = []struct{ begins, told string }{
		{noAnswerAbout, toldSilence},
		{unwantedOn, toldUnwanted},
		{string(errRuleGone), toldTakenBack},
		{string(errManagerEnded), toldStopped},
		{string(errOtherProject), toldMoved},
		{closedUnanswered, toldClosed},
		{string(errCrewFull), toldFull},
		{string(errCrewStarts), toldFull},
		{noRoomAnywhere, toldNoRoom},
	}
)

func unstarted(quotedName, computer, reason string) string {
	return unstartedOpens + quotedName + unstartedOn + computer + ". " + reason
}

func newsOfUnstarted(line string) (AgentWorkerNews, bool) {
	found := unstartedLine.FindStringSubmatch(line)
	if found == nil {
		return AgentWorkerNews{}, false
	}
	name, err := strconv.Unquote(found[1])
	if err != nil {
		return AgentWorkerNews{}, false
	}
	return AgentWorkerNews{Kind: noteUnstarted, Worker: name, Computer: found[2], Reason: toldToOwner(found[3])}, true
}

func toldToOwner(reason string) string {
	for _, known := range inOwnersWords {
		if !strings.HasPrefix(reason, known.begins) {
			continue
		}
		_, own, isExplained := strings.Cut(strings.TrimSuffix(reason, doNotAskAgain), reasonOfNo)
		if known.told == toldUnwanted && isExplained {
			return fmt.Sprintf(toldRefusal, strings.TrimSuffix(own, "."))
		}
		return known.told
	}
	return toldElse
}
