package audit

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestListPagesAcrossEqualTimestamps(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for _, target := range []string{"1", "2", "3", "4", "5", "6"} {
		h.record(t, target)
	}

	first := h.list(t, "?limit=2")
	h.record(t, "7")
	second := h.list(t, "?limit=2&cursor="+first.NextCursor)
	last := h.list(t, "?limit=2&cursor="+second.NextCursor)
	if got := targets(first) + "|" + targets(second) + "|" + targets(last); got != "6,5|4,3|2,1" || last.NextCursor != "" {
		t.Fatalf("paged %s, then cursor %q", got, last.NextCursor)
	}
	for _, item := range append(first.Items, last.Items...) {
		if !item.At.Equal(h.clock.now()) {
			t.Fatalf("the entries have different times, %s and %s", item.At, h.clock.now())
		}
	}
	if got := h.targets(t); got != "7,6,5,4,3,2,1" {
		t.Fatalf("listed %s", got)
	}
}

func TestListOfNothingIsEmpty(t *testing.T) {
	t.Parallel()
	response := coretest.Serve(t, newHarness(t).service, coretest.Caller).Get("/audit-entries")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if body := response.Body.String(); !strings.Contains(body, `"items":[]`) || strings.Contains(body, "nextCursor") {
		t.Fatalf("answered %s", body)
	}
}

func TestListRefusesBadInput(t *testing.T) {
	t.Parallel()
	api := coretest.Serve(t, newHarness(t).service, coretest.Caller)
	for query, want := range map[string]int{
		"cursor=broken!": http.StatusBadRequest,
		"cursor=YWJj":    http.StatusBadRequest,
		"limit=0":        http.StatusUnprocessableEntity,
		"limit=101":      http.StatusUnprocessableEntity,
		"limit=many":     http.StatusUnprocessableEntity,
		"actor=system":   http.StatusUnprocessableEntity,
	} {
		if code := api.Get("/audit-entries?" + query).Code; code != want {
			t.Errorf("%q answered %d, want %d", query, code, want)
		}
	}
}
