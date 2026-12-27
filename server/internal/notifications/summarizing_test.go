package notifications

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const secretAnswer = "Zelda waits for an answer about dinner."

type asideHarness struct {
	*harness
	asked   []nodelink.AgentAside
	places  []string
	failing map[string]bool
	ids     []uuid.UUID
}

func newAsideHarness(t *testing.T) *asideHarness {
	t.Helper()
	h := &asideHarness{harness: newHarness(t), failing: map[string]bool{}}
	h.Settings.Values.SumUpNotifications = true
	h.Accounts.Room = []core.AgentPlace{{NodeID: "node1", Provider: "claude"}}
	h.Nodes.Handlers[nodelink.MethodAgentAside] = func(nodeID string, parameters any) (any, error) {
		h.asked = append(h.asked, parameters.(nodelink.AgentAside))
		h.places = append(h.places, nodeID)
		if h.failing[nodeID] {
			return nil, errors.New("no answer")
		}
		return nodelink.AgentAsideAnswer{Text: secretAnswer}, nil
	}
	h.know(t, "com.example.chat", "COMMUNICATION")
	return h
}

func (h *asideHarness) know(t *testing.T, appID, category string) {
	t.Helper()
	h.knowFrom(t, "Sample Studio", appID, category)
}

func (h *asideHarness) knowFrom(t *testing.T, publisher, appID, category string) {
	t.Helper()
	h.store.answer(appDetails{Name: "Known", Category: category, Publisher: publisher}, nil)
	if err := h.service.apps.lookUp(t.Context(), appID); err != nil {
		t.Fatal(err)
	}
}

func (h *asideHarness) show(t *testing.T, appID, title, body string) {
	t.Helper()
	made := mirror(t, h.serve(t, phone), phone, map[string]any{"appId": appID, "title": title, "body": body, "conversation": ""})
	id, err := uuid.Parse(made.NotificationID)
	if err != nil {
		t.Fatalf("mirrored %+v", made)
	}
	h.ids = append(h.ids, id)
}

func (h *asideHarness) showOften(t *testing.T, count int) {
	t.Helper()
	for number := range count {
		h.show(t, "com.example.chat", "Ann", "Dinner"+strings.Repeat("!", number))
	}
}

func (h *asideHarness) sumUp(t *testing.T) (summed, error) {
	t.Helper()
	return h.service.announcer.summaries.sumUp(t.Context(), h.ids)
}

func TestOnlyWhatMayBeSentReachesAnAgent(t *testing.T) {
	h := newAsideHarness(t)
	h.know(t, "com.example.safe", "FINANCE")
	h.know(t, "com.example.diary", "LIFESTYLE")
	h.know(t, "com.example.hobby", "SOCIAL")
	h.know(t, "com.example.unlisted", "")
	h.showOften(t, 10)
	h.show(t, "com.example.chat", "Sample", "Your code is 482913")
	h.show(t, "com.example.safe", "Hidden safe", "Hello")
	h.show(t, "com.example.unlisted", "Hidden unlisted", "Hello")
	h.show(t, "com.example.unknown", "Hidden unknown", "Hello")
	h.show(t, "com.example.diary", "Hidden diary", "Hello")
	h.show(t, "com.example.hobby", "Shown hobby", "Hello 55501234")
	api := h.serve(t, phone)
	choice := map[string]any{"platform": "android", "appId": "Com.Example.Diary", "sent": false}
	coretest.WantStatus(t, api.Patch("/notification-summary-apps", choice).Code, http.StatusNoContent)

	made, err := h.sumUp(t)
	if err != nil || made != (summed{text: secretAnswer, agent: "Claude Code", texts: 11}) {
		t.Fatalf("summed up as %+v, %v", made, err)
	}
	sent := h.asked[0].Text
	if strings.Contains(sent, "Hidden") || strings.Contains(sent, "482913") || !strings.Contains(sent, `"Shown hobby","text":"Hello [number]"`) || strings.Count(sent, "\n") != 11 {
		t.Fatalf("sent\n%s", sent)
	}
	if entries := h.Audit.Entries(); !slices.Contains(entries, coretest.AuditEntry{Action: summaryAction, Target: "11 texts to claude on node1", Outcome: core.Succeeded}) {
		t.Errorf("the audit log has %+v", entries)
	}
	if logs := h.logs.String(); strings.Contains(logs, "Dinner") || strings.Contains(logs, "dinner") {
		t.Errorf("the logs hold a text: %s", logs)
	}
}

func TestNothingIsSentUntilTheOwnerTurnsItOn(t *testing.T) {
	h := newAsideHarness(t)
	h.Settings.Values.SumUpNotifications = false
	h.showOften(t, 20)
	if _, err := h.sumUp(t); !errors.Is(err, errNoSummaryWanted) || len(h.asked) > 0 {
		t.Fatalf("%d agents were asked, %v", len(h.asked), err)
	}
}

func TestWhatWasReadOnTheDeviceIsNotSent(t *testing.T) {
	h := newAsideHarness(t)
	h.showOften(t, 10)
	if _, err := h.database.Exec(t.Context(), "UPDATE notifications SET dismissed_at = now() WHERE id = $1", h.ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := h.sumUp(t); !errors.Is(err, errNoSummaryWanted) || len(h.asked) > 0 {
		t.Fatalf("nine texts were enough: %v", err)
	}
}

func TestAnAgentSumsUpAFewTimesADay(t *testing.T) {
	h := newAsideHarness(t)
	h.showOften(t, 10)
	for range mostSummaries {
		if _, err := h.sumUp(t); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.sumUp(t); !errors.Is(err, errNoSummaryWanted) || len(h.asked) != mostSummaries {
		t.Fatalf("one more summary was made: %v", err)
	}
	h.clock.advance(summariesPer)
	if _, err := h.sumUp(t); err != nil {
		t.Fatalf("a day later: %v", err)
	}
}

func TestAnotherAgentIsAskedWhenOneFails(t *testing.T) {
	h := newAsideHarness(t)
	h.showOften(t, 10)
	h.Accounts.Room = nil
	if _, err := h.sumUp(t); !errors.Is(err, errNoAgentAnswered) {
		t.Fatalf("without an agent: %v", err)
	}
	h.Accounts.Room = []core.AgentPlace{{NodeID: "node1", Provider: "claude"}, {NodeID: "node2", Provider: "codex"}}
	h.failing["node1"] = true
	made, err := h.sumUp(t)
	if err != nil || made.agent != "Codex" || fmt.Sprint(h.places) != "[node1 node2]" {
		t.Fatalf("summed up as %+v, %v after %v", made, err, h.places)
	}
}

func (h *asideHarness) choices(t *testing.T) string {
	t.Helper()
	response := h.serve(t, phone).Get("/notification-summary-apps")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	var lines []string
	for _, item := range coretest.Decode[SummaryAppList](t, response.Body.Bytes()).Items {
		lines = append(lines, fmt.Sprintf("%s %t %s", strings.TrimPrefix(item.AppID, "com.example."), item.Sent, item.LeftOutFor))
	}
	return strings.Join(lines, ", ")
}

func TestAnAppThatTurnsOutToBeABankIsTurnedOff(t *testing.T) {
	h := newAsideHarness(t)
	h.show(t, "com.example.safe", "Hidden", "Hello")
	h.show(t, "com.example.chat", "Ann", "Hello")
	choice := map[string]any{"platform": "android", "appId": "com.example.safe", "sent": true}
	coretest.WantStatus(t, h.serve(t, phone).Patch("/notification-summary-apps", choice).Code, http.StatusNoContent)
	h.know(t, "com.example.safe", "BUSINESS")
	if got := h.choices(t); got != "chat true , safe true " {
		t.Fatalf("listed %q while it was an app like others", got)
	}
	if titles, _ := h.read(t, core.NotificationSearch{}); len(titles) != 2 {
		t.Fatalf("read %v while it was an app like others", titles)
	}

	h.clock.advance(appRecheckAfter + time.Hour)
	h.knowFrom(t, "Sample and Example Bank", "com.example.safe", "BUSINESS")
	h.showAt(t, 1, "com.example.safe", "Hidden", "Hello again")
	h.showAt(t, 1, "com.example.chat", "Ann", "Hello again")
	if got := h.choices(t); got != "chat true , safe false money" {
		t.Fatalf("listed %q after the look at its publisher", got)
	}
	if titles, read := h.read(t, core.NotificationSearch{}); !slices.Equal(titles, []string{"Ann"}) || read.LeftOut != 1 {
		t.Fatalf("an agent read %v, %d left out", titles, read.LeftOut)
	}
	coretest.WantStatus(t, h.serve(t, phone).Patch("/notification-summary-apps", choice).Code, http.StatusUnprocessableEntity)
}

func TestANewAppIsHeldBackUntilItWasLookedUp(t *testing.T) {
	h := newAsideHarness(t)
	h.showAt(t, 1, "com.example.fresh", "Fresh", "Hello")
	if titles, read := h.read(t, core.NotificationSearch{}); len(titles) > 0 || read.LeftOut != 1 || h.choices(t) != "fresh false unchecked" {
		t.Fatalf("read %v of an app nobody looked up, listed %q", titles, h.choices(t))
	}
	h.store.answer(appDetails{}, errors.New("no network"))
	if err := h.service.apps.lookUp(t.Context(), "com.example.fresh"); err == nil {
		t.Fatal("the look did not fail")
	}
	if titles, _ := h.read(t, core.NotificationSearch{}); len(titles) > 0 || h.choices(t) != "fresh false unchecked" {
		t.Fatalf("read %v after a look that failed, listed %q", titles, h.choices(t))
	}
	h.clock.advance(appRetryAfter + time.Second)
	h.know(t, "com.example.fresh", "SOCIAL")
	if titles, _ := h.read(t, core.NotificationSearch{}); !slices.Equal(titles, []string{"Fresh"}) || h.choices(t) != "fresh true " {
		t.Fatalf("read %v after the look, listed %q", titles, h.choices(t))
	}
}

func TestTheOwnerChoosesTheAppsButNeverABank(t *testing.T) {
	h := newAsideHarness(t)
	h.know(t, "com.example.safe", "FINANCE")
	h.know(t, "com.example.unlisted", "")
	for _, app := range []string{"com.example.chat", "com.example.safe", "com.example.unlisted"} {
		h.show(t, app, "Ann", "Hello")
	}
	api := h.serve(t, phone)
	if got := h.choices(t); got != "chat true , safe false money, unlisted false unlisted" {
		t.Fatalf("listed %q", got)
	}
	for app, want := range map[string]int{"com.example.safe": http.StatusUnprocessableEntity, "com.example.unlisted": http.StatusNoContent} {
		response := api.Patch("/notification-summary-apps", map[string]any{"platform": "android", "appId": app, "sent": true})
		coretest.WantStatus(t, response.Code, want)
	}
	if got := h.choices(t); got != "chat true , safe false money, unlisted true unlisted" {
		t.Fatalf("listed %q after the choice", got)
	}
}

func TestTheCategoryOfAnAppStaysWhenTheStoreFails(t *testing.T) {
	h := newAsideHarness(t)
	h.know(t, "com.example.safe", "FINANCE")
	h.show(t, "com.example.safe", "Ann", "Hello")
	for _, answer := range []error{errors.New("no network"), errAppNotFound} {
		h.clock.advance(appRecheckAfter + time.Hour)
		h.store.answer(appDetails{}, answer)
		_ = h.service.apps.lookUp(t.Context(), "com.example.safe")
	}
	response := h.serve(t, phone).Get("/notification-summary-apps")
	if items := coretest.Decode[SummaryAppList](t, response.Body.Bytes()).Items; len(items) != 1 || items[0].LeftOutFor != "money" {
		t.Fatalf("listed %+v", items)
	}
}
