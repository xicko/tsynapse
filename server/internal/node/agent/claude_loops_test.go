package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func stopWith(t *testing.T, opened *desk, body string) {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, deskPath, strings.NewReader(body))
	response := httptest.NewRecorder()
	opened.serve(response, request)
	if response.Code != http.StatusOK || response.Body.Len() != 0 {
		t.Fatalf("the end of a turn is answered with %d %q", response.Code, response.Body)
	}
}

func TestTheLoopsOfClaudeAreHeardAtTheEndOfATurn(t *testing.T) {
	t.Parallel()
	report := &notedReport{}
	loops := &claudeLoops{report: report}
	opened, err := openDesk(run{loops: loops, requests: newClaudeRequests(time.Hour, func(context.Context, asking) nodelink.AgentDecision { return nodelink.AgentDecision{} })})
	if err != nil {
		t.Fatal(err)
	}
	defer opened.close()
	long := strings.Repeat("look at the build ", 100)
	input, err := json.Marshal(map[string]string{"cron": "5 * * * *", "prompt": long})
	if err != nil {
		t.Fatal(err)
	}
	loops.hears(claudeBlock{Name: "CronCreate", Input: input})
	stopWith(t, opened, `{"hook_event_name":"Stop","session_crons":[
		{"id":"a","schedule":"5 * * * *","recurring":true,"prompt":"`+strings.TrimSpace(long[:1000])+` … [+800 chars]","next_fire_at":1798762050866.9688},
		{"id":"b","schedule":"15 5 * * *","recurring":false,"prompt":"/loop look","loop":true,"next_fire_at":1798780500000},
		{"id":"c","schedule":"never","recurring":true,"prompt":"broken"}]}`)
	stopWith(t, opened, `{"hook_event_name":"Stop","session_crons":[]}`)
	stopWith(t, opened, `{"hook_event_name":"Stop"}`)
	want := [][]nodelink.AgentLoop{{
		{ID: "a", Prompt: long, Schedule: "5 * * * *", EverySeconds: 3600, NextAt: time.UnixMilli(1798762050866).UTC()},
		{ID: "b", Prompt: "/loop look", PacesItself: true, NextAt: time.UnixMilli(1798780500000).UTC()},
	}, {}}
	if !reflect.DeepEqual(report.rounds, want) {
		t.Fatalf("heard %+v, want %+v", report.rounds, want)
	}
}

func TestARoundWithoutATimeIsExpectedAtItsLatest(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, time.March, 4, 9, 10, 0, 0, time.Local)
	for schedule, want := range map[string]time.Duration{"*/10 * * * *": 15 * time.Minute, "0 * * * *": 80 * time.Minute} {
		loop, isTimed := claudeCron{ID: "a", Schedule: schedule, Recurring: true}.loop(now)
		if got := loop.NextAt.Sub(now); !isTimed || got != want {
			t.Errorf("%s comes after %s, want %s", schedule, got, want)
		}
	}
}

func TestARoundThatClaudeBeginsIsToldApartFromAMessage(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	for _, line := range []string{
		`{"type":"command_lifecycle","state":"started"}`,
		`{"type":"command_lifecycle","state":"started","wakeup_source":"loop_wakeup"}`,
		`{"type":"command_lifecycle","state":"completed","wakeup_source":"loop_wakeup"}`,
		`{"type":"command_lifecycle","state":"started","wakeup_source":"schedule_wakeup"}`,
	} {
		talk.receive([]byte(line))
	}
	wantNoted(t, report, "round", "round")
}

func TestALoopStoppedDuringItsRoundDoesNotSetTheNext(t *testing.T) {
	t.Parallel()
	report := &notedReport{}
	loops := &claudeLoops{report: report}
	next := func(id string) bool {
		loops.tell(&[]claudeCron{{ID: id, Schedule: "15 5 * * *", Prompt: "/loop look", PacesItself: true}}, time.Now())
		return report.rounds[len(report.rounds)-1][0].Stopped
	}
	loops.stop([]nodelink.AgentLoop{{ID: "first", Prompt: "/loop look", PacesItself: true}}, true)
	if !next("second") {
		t.Fatal("the round set the next one, although its loop was stopped")
	}
	if !loops.refuses("/loop look", "") || !loops.wasRefused() || loops.wasRefused() {
		t.Fatal("the next round begins")
	}
	if next("third") {
		t.Fatal("a loop that the owner sets again is stopped as well")
	}
	if told := loops.farewell(); !strings.Contains(told, "first (/loop look), second (/loop look)") || loops.farewell() != "" {
		t.Fatalf("the agent hears %q", told)
	}
}

func TestTheRoundOfAStoppedLoopSetsNoOtherOneInItsPlace(t *testing.T) {
	t.Parallel()
	report := &notedReport{}
	loops := &claudeLoops{report: report}
	tell := func(crons ...claudeCron) (stopped []bool) {
		loops.tell(&crons, time.Now())
		for _, loop := range report.rounds[len(report.rounds)-1] {
			stopped = append(stopped, loop.Stopped)
		}
		return stopped
	}
	hourly := claudeCron{ID: "hourly", Schedule: "0 * * * *", Prompt: "build", Recurring: true}
	next := func(id, prompt string) claudeCron {
		return claudeCron{ID: id, Schedule: "15 5 * * *", Prompt: prompt, PacesItself: true}
	}
	tell(hourly)
	loops.stop([]nodelink.AgentLoop{{ID: "first", Prompt: "/loop look", PacesItself: true, Runs: true}}, true)
	if stopped := tell(hourly, next("second", "/loop look, round 2")); !reflect.DeepEqual(stopped, []bool{false, true}) {
		t.Fatalf("stopped are %v", stopped)
	}
	if !loops.refuses("Look around and go on.", ownPaceSource) {
		t.Fatal("a round begins, because its text is another one than the loop has")
	}
	if loops.refuses("build", "schedule_wakeup") {
		t.Fatal("another loop was stopped, too")
	}
	if stopped := tell(hourly, next("third", "/loop read")); !reflect.DeepEqual(stopped, []bool{false, false}) {
		t.Fatalf("a loop that was set later is stopped: %v", stopped)
	}
	if loops.refuses("Read.", ownPaceSource) {
		t.Fatal("the round of a loop that was set later is refused")
	}
}
