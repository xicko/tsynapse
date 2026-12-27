package terminal

import (
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/comeback"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestWhatDidNotComeBackIsAskedForOnlyWhereItIsNoted(t *testing.T) {
	t.Parallel()
	executor := New(config.Node{}, slog.New(slog.DiscardHandler))
	ask := func(method, body string) (any, error) {
		return executor.Handlers(nil)[method](t.Context(), json.RawMessage(body), nil)
	}
	if _, err := ask(nodelink.MethodNotBackList, `{}`); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("without notes the list gives %v", err)
	}
	executor.FollowRestarts(comeback.New(t.TempDir(), slog.New(slog.DiscardHandler)))
	if told, err := ask(nodelink.MethodNotBackList, `{}`); err != nil || len(told.(nodelink.NotBackList).Items) != 0 {
		t.Errorf("when nothing is missing the list is %+v, %v", told, err)
	}
	for body, code := range map[string]nodelink.Code{`{}`: nodelink.CodeInvalid, `{"id":"service:web"}`: nodelink.CodeNotFound} {
		if _, err := ask(nodelink.MethodStartAgain, body); !nodelink.HasCode(err, code) {
			t.Errorf("starting %s gives %v, want %s", body, err, code)
		}
	}
}
