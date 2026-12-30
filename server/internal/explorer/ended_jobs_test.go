package explorer

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func (b *bench) hears(ended nodelink.ExplorerJobEnded) error {
	b.Helper()
	body, err := json.Marshal(nodelink.ExplorerJobChanged{ExplorerJobID: nodelink.ExplorerJobID{ID: "j1"}, Ended: &ended})
	if err != nil {
		b.Fatal(err)
	}
	_, err = b.service.LinkHandlers(desk)[nodelink.MethodExplorerJobChanged](b.Context(), body, nil)
	return err
}

type fullPush struct{ core.Push }

func (fullPush) Send(context.Context, core.Message) error {
	return errors.New("too many messages wait")
}

func TestALongJobThatEndedGivesOneMessage(t *testing.T) {
	t.Parallel()
	away := nodelink.ExplorerProblem{Path: "Films/movie.mkv", Code: nodelink.CodeExplorerUnreachable, Reason: "the server does not answer"}
	nowhere := nodelink.ExplorerProblem{Code: nodelink.CodeExplorerUnreachable, Reason: "the server does not answer"}
	for name, test := range map[string]struct {
		ended                  nodelink.ExplorerJobEnded
		title, body, mongolian string
	}{
		"whole":    {nodelink.ExplorerJobEnded{Kind: "copy", Names: []string{"a", "b", "c"}, ItemCount: 5, DoneFiles: 9}, "Copied", "a, b, c and 2 more · " + desk, "Хууллаа"},
		"one file": {nodelink.ExplorerJobEnded{Kind: "copy", HasFailed: true, Names: []string{"movie.mkv"}, ItemCount: 1, ProblemCount: 1, Problem: &away}, "Nothing was copied", desk + "\nmovie.mkv: the server does not answer.", "Юу ч хуулагдсангүй"},
		"no file":  {nodelink.ExplorerJobEnded{Kind: "copy", HasFailed: true, Names: []string{"Films"}, ItemCount: 1, ProblemCount: 1, Problem: &nowhere}, "Nothing was copied", "Films · " + desk + "\nthe server does not answer.", "Юу ч хуулагдсангүй"},
		"cut off":  {nodelink.ExplorerJobEnded{Kind: "move", HasFailed: true, Names: []string{"Films"}, ItemCount: 1, DoneFiles: 3, ProblemCount: 1, Problem: &away}, "Not everything was moved", "Films · " + desk + "\nmovie.mkv: the server does not answer.", "Бүгдийг нь зөөж чадсангүй"},
		"left out": {nodelink.ExplorerJobEnded{Kind: "zip", Names: []string{"Films"}, ItemCount: 1, DoneFiles: 3, ProblemCount: 1, Problem: &away}, "Not everything is in the zip", "Films · " + desk + "\nmovie.mkv: the server does not answer.", "Бүгд zip-д ороогүй"},
		"undone":   {nodelink.ExplorerJobEnded{Kind: nodelink.ExplorerUndo, Names: []string{"a"}, ItemCount: 1, DoneFiles: 1}, "Undone", "a · " + desk, "Буцаалаа"},
	} {
		b := newBench(t, nil)
		test.ended.EndedAt = b.fixture.Dependencies.Now().Add(-time.Hour)
		test.ended.At = &nodelink.ExplorerSpot{PlaceID: "home", Path: "Old films/2026"}
		if err := b.hears(test.ended); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		sent := b.fixture.Push.Sent()
		if len(sent) != 1 {
			t.Fatalf("%s: %d messages", name, len(sent))
		}
		one := sent[0]
		if one.Title.String() != test.title || one.Body.String() != test.body || one.Title.In(wording.Mongolian) != test.mongolian {
			t.Errorf("%s: it says %q %q, in Mongolian %q", name, one.Title, one.Body, one.Title.In(wording.Mongolian))
		}
		if test.ended.Problem != nil && strings.Contains(one.Body.In(wording.Mongolian), "answer") {
			t.Errorf("%s: the reason stays English in %q", name, one.Body.In(wording.Mongolian))
		}
		want := map[string]string{"folder": "on=" + desk + "&place=home&path=Old+films%2F2026"}
		if one.Category != core.CategoryFiles || !one.OnlyPushed || one.Urgent || !reflect.DeepEqual(one.Data, want) {
			t.Errorf("%s: the message is %+v", name, one)
		}
		told := []any{events.ExplorerJobData{DeviceID: desk, JobID: "j1", IsNews: true}}
		if got := b.fixture.Events.Data(); !reflect.DeepEqual(got, told) {
			t.Errorf("%s: the app hears %+v", name, got)
		}
	}
}

func TestTheEndOfAJobIsCheckedAndNeverLost(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	right := nodelink.ExplorerJobEnded{Kind: "copy", Names: []string{"a"}, ItemCount: 1, DoneFiles: 1, EndedAt: b.fixture.Dependencies.Now()}
	for name, change := range map[string]func(ended *nodelink.ExplorerJobEnded){
		"an unknown kind": func(ended *nodelink.ExplorerJobEnded) { ended.Kind = "measure" },
		"no name":         func(ended *nodelink.ExplorerJobEnded) { ended.Names = nil },
		"a path as name":  func(ended *nodelink.ExplorerJobEnded) { ended.Names = []string{"a/b"} },
		"a way out": func(ended *nodelink.ExplorerJobEnded) {
			ended.At = &nodelink.ExplorerSpot{PlaceID: "home", Path: "../x"}
		},
		"a long reason": func(ended *nodelink.ExplorerJobEnded) {
			ended.Problem = &nodelink.ExplorerProblem{Path: "a", Reason: strings.Repeat("a", longestReason+1)}
		},
	} {
		wrong := right
		change(&wrong)
		if err := b.hears(wrong); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s gives %v", name, err)
		}
	}
	old := right
	old.EndedAt = old.EndedAt.Add(-endedUseful)
	if err := b.hears(old); err != nil || len(b.fixture.Push.Sent()) != 0 {
		t.Errorf("a day later it is still told, %v", err)
	}
	full := b.fixture.Dependencies
	full.Push = fullPush{full.Push}
	b.service = New(full)
	if err := b.hears(right); err == nil {
		t.Error("the computer would never tell it again")
	}
}

func TestALongFolderLeadsToItsPlace(t *testing.T) {
	t.Parallel()
	at := &nodelink.ExplorerSpot{PlaceID: "home", Path: strings.Repeat("a", longestFolder)}
	if got := pageOf(desk, at)["folder"]; got != "on="+desk+"&place=home" {
		t.Errorf("it leads to %q", got)
	}
}

func TestAJobThatFailedIsTriedAgain(t *testing.T) {
	t.Parallel()
	again := nodelink.ExplorerJob{ID: "j1", Kind: "copy", State: "running", IsAway: true}
	b := newBench(t, map[string]any{nodelink.MethodExplorerRetry: again, nodelink.MethodExplorerJobs: nodelink.ExplorerJobs{Items: []nodelink.ExplorerJob{{ID: "j2", State: "failed", CanRetry: true, Undoes: "j1"}}}})
	api := coretest.Serve(t, b.service, coretest.Caller)
	response := api.Post("/explorer/jobs/j1/retry?deviceId=" + desk)
	coretest.WantStatus(t, response.Code, http.StatusAccepted)
	if job := coretest.Decode[ExplorerJob](t, response.Body.Bytes()); job.ID != "j1" || !job.IsAway || job.CanRetry {
		t.Errorf("the job is %+v", job)
	}
	if last := b.asked[len(b.asked)-1]; last != (asked{desk, nodelink.MethodExplorerRetry, nodelink.ExplorerJobID{ID: "j1"}}) {
		t.Errorf("the device was asked %+v", last)
	}
	listed := coretest.Decode[ExplorerJobList](t, api.Get("/explorer/jobs?deviceId="+desk).Body.Bytes())
	if len(listed.Items) != 1 || !listed.Items[0].CanRetry || listed.Items[0].Undoes != "j1" {
		t.Errorf("the jobs are %+v", listed)
	}
}
