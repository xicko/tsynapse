package push

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func sealKey() []byte {
	key := make([]byte, sealKeySize)
	for index := range key {
		key[index] = byte(index)
	}
	return key
}

func TestTheSealIsTheOneThatTheAppExpects(t *testing.T) {
	t.Parallel()
	data := map[string]string{"title": "Grüße 👋", "body": "", "key": "note:1", "category": "notes"}
	const expected = "hrUhFuC_0rzxtIxJs4xABsrOb1gPlOIZQjGuXED0bws"
	if seal := sealOf(sealKey(), data); seal != expected {
		t.Fatalf("the seal is %s, the app expects %s", seal, expected)
	}
	sealed := fcmMessage{Data: data}.sealedWith(sealKey())
	if sealed.Data[sealField] != expected || data[sealField] != "" {
		t.Fatalf("sealed %v, and what was given is %v", sealed.Data, data)
	}
	if again := sealed.sealedWith(sealKey()); again.Data[sealField] != expected {
		t.Fatalf("sealed twice gives %v", again.Data)
	}
	moved := map[string]string{"title": "Grüße 👋n", "body": "", "key": "ote:1", "category": "notes"}
	if sealOf(sealKey(), moved) == expected {
		t.Fatal("a letter that moved to another field keeps the seal")
	}
}

func TestEachMessageForAnAppWithAKeyIsSealed(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	api := coretest.Serve(t, running.Service, coretest.Caller)
	put := func(body map[string]any) int {
		return api.Put("/devices/n1/push-tokens/fcm", body).Code
	}
	coretest.WantStatus(t, put(map[string]any{"token": "sealed", "accepts": "data", "sealKey": []byte("short")}), http.StatusUnprocessableEntity)
	coretest.WantStatus(t, put(map[string]any{"token": "sealed", "accepts": "data", "sealKey": sealKey()}), http.StatusNoContent)
	running.register(t, map[string]string{"n2": "older"})
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("desk"), Body: wording.AsIs("waits for you"), Key: "note:1", Urgent: true})
	until.True(t, "the message", func() bool { return len(running.shown()) == 2 })
	running.Withdraw("note:1")
	until.True(t, "taking it back", func() bool { return running.takenBack()["sealed"] == "note:1" })
	running.finish(t)

	for _, message := range running.fcm.sent() {
		seal := message.Data[sealField]
		if message.Token == "older" && seal != "" {
			t.Errorf("an app without a key got a seal: %v", message.Data)
		}
		if message.Token == "sealed" && (seal == "" || seal != sealOf(sealKey(), message.Data)) {
			t.Errorf("the seal %q does not fit %v", seal, message.Data)
		}
	}
	if logged := running.logs.String(); strings.Contains(logged, base64.StdEncoding.EncodeToString(sealKey())) {
		t.Fatal("the key is in the log")
	}

	coretest.WantStatus(t, put(map[string]any{"token": "sealed", "accepts": "data"}), http.StatusNoContent)
	known, err := running.queries.ListPushTokens(t.Context(), store.ListPushTokensParams{Providers: []string{providerFCM}, OnlyDeviceID: "n1"})
	if err != nil || len(known) != 1 || known[0].SealKey != nil {
		t.Fatalf("an app that went back to an older version still has a key: %+v, %v", known, err)
	}
}
