package agents

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestTheOwnerReadsWhyAWorkerDidNotStart(t *testing.T) {
	t.Parallel()
	for reason, want := range map[string]string{
		unwantedOn + "attic." + doNotAskAgain:                                    toldUnwanted,
		unwantedOn + "attic. The reason: it is for calls. Only." + doNotAskAgain: "you do not allow workers of this project there: it is for calls. Only",
		noAnswerAbout + "attic, and that is a no." + doNotAskAgain:               toldSilence,
		errRuleGone.Error():                        toldTakenBack,
		errManagerEnded.Error():                    toldStopped,
		errOtherProject.Error():                    toldMoved,
		closedUnanswered + sessionEnded + ".":      toldClosed,
		errCrewFull.Error():                        toldFull,
		errCrewStarts.Error():                      toldFull,
		noRoomFor([]crewComputer{{name: "attic"}}): toldNoRoom,
		"The hub could not start it.":              toldElse,
	} {
		news := newsIn(newsWith(unstarted(`"fix \"it\""`, "attic", reason)))
		if len(news) != 1 || news[0] != (AgentWorkerNews{Kind: noteUnstarted, Worker: `fix "it"`, Computer: "attic", Reason: want}) {
			t.Errorf("%q is read as %+v, want the reason %q", reason, news, want)
			continue
		}
		told := wording.Known(want).In(wording.Mongolian)
		if strings.Contains(told, "you ") || told == want {
			t.Errorf("a reader of Mongolian gets %q", told)
		}
	}
}

func TestANotificationNamesTheStartInTheLanguageOfTheReader(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	b.asksFor("attic", "fix")
	pushed := b.fixture.Push.Sent()
	if len(pushed) != 1 || !strings.HasSuffix(pushed[0].Body.In(wording.Mongolian), "Өөр компьютер дээр ажилтан эхлүүлэх") {
		t.Fatalf("the owner gets %+v", pushed)
	}
	coretest.WantStatus(t, b.phone.Post("/agents/stop").Code, http.StatusOK)
	if closed := b.approvals("")[0]; closed.ToldIn(wording.Mongolian).(AgentApproval).Reason != "бүх агентыг зогсоосон" {
		t.Fatalf("the closed request says %+v", closed)
	}
}
