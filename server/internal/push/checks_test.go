package push

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (h *harness) looked(t *testing.T) map[string]core.Finding {
	t.Helper()
	findings, err := h.Checks()[0].Look(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]core.Finding{}
	for _, finding := range findings {
		found[finding.Subject] = finding
	}
	return found
}

func TestWhatAnAnswerSaysAboutTheWay(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		err  error
		want meaning
	}{
		"accepted":          {nil, saysItWorks},
		"an old token":      {&failure{provider: providerFCM, status: http.StatusNotFound, code: fcmUnregistered}, saysItWorks},
		"a refused key":     {&failure{provider: providerGoogle, status: http.StatusBadRequest, code: "invalid_grant"}, saysItIsRefused},
		"another project":   {&failure{provider: providerFCM, status: http.StatusForbidden, code: fcmOtherProject}, saysNothing},
		"a refused project": {&failure{provider: providerFCM, status: http.StatusForbidden}, saysItIsRefused},
		"no internet":       {&failure{provider: providerFCM, cause: errors.New("no route")}, saysItFails},
		"too many":          {&failure{provider: providerNtfy, status: http.StatusTooManyRequests}, saysItFails},
		"a broken message":  {&failure{provider: providerFCM, status: http.StatusBadRequest}, saysNothing},
		"the database":      {&failure{provider: providerStore, cause: errors.New("away")}, saysNothing},
		"no token":          {errNoToken, saysNothing},
		"a stopping hub":    {&failure{provider: providerFCM, cause: context.Canceled}, saysNothing},
	} {
		if _, got := saidAboutTheWay(test.err); got != test.want {
			t.Errorf("%s means %d, want %d", name, got, test.want)
		}
	}
}

func TestAWayThatFailsForLongIsFound(t *testing.T) {
	t.Parallel()
	start := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	unreachable := &failure{provider: providerNtfy, cause: errors.New("no route")}
	known := &outcomes{}
	if finding := aboutWay(providerNtfy, "ntfy", known.of(providerNtfy), start); finding.Level != 0 || finding.Keeps != 1 {
		t.Errorf("before the first message it is %+v", finding)
	}
	for minute := range 7 {
		at := start.Add(time.Duration(minute) * 5 * time.Minute)
		known.note(providerNtfy, unreachable, at)
		want := int32(0)
		if minute == 6 {
			want = 1
		}
		if finding := aboutWay(providerNtfy, "ntfy", known.of(providerNtfy), at); finding.Level != want {
			t.Errorf("after %s the level is %d, want %d", at.Sub(start), finding.Level, want)
		}
	}
	known.note(providerNtfy, nil, start.Add(time.Hour))
	if finding := aboutWay(providerNtfy, "ntfy", known.of(providerNtfy), start.Add(time.Hour)); finding.Level != 0 || finding.Keeps != 0 {
		t.Errorf("after a message got through it is %+v", finding)
	}
}

func TestAWorkingSignInIsFoundWithoutAMessage(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.start(t)
	until.True(t, "the start", func() bool { return h.Service.fcm.Load() != nil })
	if finding := h.looked(t)[providerFCM]; finding.Level != 0 || finding.Keeps != 0 {
		t.Fatalf("found %+v", finding)
	}
	if sent := h.fcm.sent(); len(sent) != 0 {
		t.Errorf("%d messages were sent", len(sent))
	}
	h.finish(t)
}

func TestARefusedMessageIsNotHiddenByASignInThatWorks(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.start(t)
	until.True(t, "the start", func() bool { return h.Service.fcm.Load() != nil })
	h.outcomes.note(providerFCM, &failure{provider: providerFCM, status: http.StatusForbidden}, time.Now().Add(-time.Hour))
	finding := h.looked(t)[providerFCM]
	if finding.Level != 1 || finding.Action != newKeyAction {
		t.Fatalf("found %+v", finding)
	}
	h.finish(t)
}

func TestSeveralKeysAreAProblem(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.dependencies.Config.FCMCredentialsFile = ""
	h.keysProblem = errors.New("two keys")
	if finding := h.looked(t)[providerFCM]; finding.Level != 1 || !finding.Sure {
		t.Fatalf("found %+v", finding)
	}
}

func TestAHubWithoutPushHasNoProblem(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.dependencies.Config.FCMCredentialsFile = ""
	if found := h.looked(t); len(found) != 0 {
		t.Fatalf("found %v", found)
	}
}
