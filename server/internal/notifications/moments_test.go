package notifications

import (
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

func TestAFreshMessageIsToldOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.alias(t, chatCopies)
	var told []string
	h.service.TellMoments(func(moment core.Moment) {
		if moment.Kind != core.MomentMessage || moment.DeviceID != phone.DeviceID {
			t.Errorf("told %+v", moment)
		}
		told = append(told, moment.AppID+": "+moment.Texts[1])
	})
	api := h.serve(t, phone)
	block(t, api, "text", "advert", "")
	late := h.clock.now().Add(-tooLateToRing - time.Second).Format(time.RFC3339)
	fresh := h.clock.now().Add(-tooLateToRing + time.Second).Format(time.RFC3339)
	h.mirrorBatch(t, api, phone, h.batch(nil,
		item(1, map[string]any{"body": "from a copy of the app", "appId": "org.sample.torch"}),
		item(2, map[string]any{"body": "without a sound", "silent": true}),
		item(3, map[string]any{"body": "removed already", "dismissed": true}),
		item(4, map[string]any{"body": "only changed", "update": true}),
		item(5, map[string]any{"body": "an advert"}),
		item(6, map[string]any{"body": "too late", "postedAt": late}),
		item(7, map[string]any{"body": "just in time", "postedAt": fresh}),
	))
	h.mirrorBatch(t, h.serve(t, tablet), tablet, h.batch(nil, item(1, map[string]any{"body": "without a sound"})))
	if want := []string{"com.example.chat: from a copy of the app", "com.example.chat: without a sound", "com.example.chat: just in time"}; !slices.Equal(told, want) {
		t.Fatalf("told %q, want %q", told, want)
	}
}
