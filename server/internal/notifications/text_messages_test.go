package notifications

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

var iPhone = identity.Caller{Login: "me@example.com", DeviceID: "iphone1", DeviceName: "iphone.example.ts.net"}

func TestAnIPhonePassesOnOnlyCodes(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, iPhone)
	send := func(text string) TextMessageResult {
		response := api.Post("/text-messages", map[string]any{"text": text})
		coretest.WantStatus(t, response.Code, http.StatusOK)
		return coretest.Decode[TextMessageResult](t, response.Body.Bytes())
	}
	if result := send("Dinner at 1830?"); result.Outcome != outcomeNoCode || h.count(t) != 0 {
		t.Fatalf("a message without a code gave %+v and %d are stored", result, h.count(t))
	}
	result := send("Sample Bank: your code is 482913")
	found := list(t, api, url.Values{"platform": {"ios"}}).Items
	if result.Outcome != outcomeStored || len(found) != 1 || found[0].ID != result.NotificationID || found[0].Code != "482913" {
		t.Fatalf("the code gave %+v, and the list has %+v", result, found)
	}
	sent := h.Push.Sent()
	if len(sent) != 1 || sent[0].Title.String() != "482 913 · Messages" || !sent[0].RingsAnyway || sent[0].ExcludeDeviceID != iPhone.DeviceID {
		t.Fatalf("pushed %+v", sent)
	}
	if log := h.logs.String(); strings.Contains(log, "482913") || strings.Contains(log, "Dinner") {
		t.Errorf("the log holds a text: %s", log)
	}
	coretest.WantStatus(t, api.Post("/text-messages", map[string]any{"text": ""}).Code, http.StatusUnprocessableEntity)
}
