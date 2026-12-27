package nodelink

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestWhatALookoutHoldsIsNeverWritten(t *testing.T) {
	t.Parallel()
	order := Lookout{Project: "example", Access: "access-secret", Phones: []LookoutPhone{{DeviceID: "nPHONE", Address: "address-secret"}}}
	written := []string{
		fmt.Sprint(order), fmt.Sprintf("%+v", order), fmt.Sprintf("%#v", order), fmt.Sprintf("%v %s %q", &order, order.Access, order.Access),
	}
	for _, handler := range []func(*bytes.Buffer) slog.Handler{
		func(to *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(to, nil) },
		func(to *bytes.Buffer) slog.Handler { return slog.NewTextHandler(to, nil) },
	} {
		var log bytes.Buffer
		slog.New(handler(&log)).Info("said", "order", order, "access", order.Access, "phone", order.Phones[0])
		written = append(written, log.String())
	}
	for _, text := range written {
		if strings.Contains(text, "secret") {
			t.Errorf("a secret is written: %s", text)
		}
	}
	sent, err := json.Marshal(order)
	var arrived Lookout
	if err != nil || json.Unmarshal(sent, &arrived) != nil || arrived.Access != "access-secret" || arrived.Phones[0].Address != "address-secret" {
		t.Errorf("the link carries %s, %v", sent, err)
	}
}
