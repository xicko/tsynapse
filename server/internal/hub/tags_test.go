package hub

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/jobs"
	"github.com/xicko/tsynapse/server/internal/tags"
)

func TestATagKnowsTheJobsOfTheHub(t *testing.T) {
	t.Parallel()
	running := New(config.Hub{Environment: config.Development, FilesDir: t.TempDir()}, databasetest.New(t), slog.New(slog.DiscardHandler))
	handler, _, err := running.Handler(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ask := func(method, path, body string, status int) []byte {
		t.Helper()
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, requestTo(t, method, path, body))
		if recorder.Code != status {
			t.Fatalf("%s %s gave %d %s", method, path, recorder.Code, recorder.Body)
		}
		return recorder.Body.Bytes()
	}

	job := coretest.Decode[jobs.Job](t, ask(http.MethodPost, "/jobs",
		`{"name":"Water","kind":"reminder","schedule":"0 8 * * *","parameters":{"message":"plants"}}`, http.StatusCreated))
	made := coretest.Decode[tags.NewTag](t, ask(http.MethodPost, "/tags",
		`{"name":"Plants","action":{"kind":"run-job","jobId":"`+job.ID+`"}}`, http.StatusCreated))
	if made.Tag.TargetName != "Water" {
		t.Fatalf("made %+v", made.Tag)
	}
	ask(http.MethodDelete, "/jobs/"+job.ID, "", http.StatusNoContent)
	ask(http.MethodPost, "/tag-taps", `{"code":"`+made.Code+`"}`, http.StatusConflict)
}
