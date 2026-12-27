package push

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestLongTextIsCutBetweenCharacters(t *testing.T) {
	for text, want := range map[string]string{
		"":                "",
		"ten bytes!":      "ten bytes!",
		"eleven byte":     "eleven …",
		"ééééé":           "ééééé",
		"éééééé":          "ééé…",
		"a\xffb":          "ab",
		`"""""`:           `"""""`,
		`""""""`:          `"""…`,
		"\x01\x01\x01":    "\x01…",
		"four \U0001F600": "four \U0001F600",
	} {
		if got := shortened(text, 10); got != want {
			t.Errorf("shortened(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestTheLongestMessageFitsInFourKilobytes(t *testing.T) {
	t.Parallel()
	for _, character := range []string{"a", "é", "漢", "\U0001F600", `"`, "\n", "\x01"} {
		service := New(core.Dependencies{Now: time.Now, Devices: &coretest.Devices{}, Config: config.Hub{NtfyURL: "https://ntfy.example.com", NtfyTopic: "alerts"}})
		err := service.Send(t.Context(), core.Message{
			Title:    wording.AsIs(strings.Repeat(character, 200)),
			Body:     wording.AsIs(strings.Repeat(character, 4000)),
			Category: "notification",
			Key:      "notification:0197a0b1-0000-7000-8000-000000000000",
			GivesWay: true, HappenedAt: time.Now(), EndsAt: time.Now().Add(time.Hour),
			Data: map[string]string{
				"notificationId": "0197a0b1-0000-7000-8000-000000000000",
				"deviceId":       strings.Repeat("n", 64),
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		queued, _ := service.next()
		for _, made := range []fcmMessage{newFCMMessage("", queued, time.Now()), newFCMDataMessage("", queued, time.Now())} {
			var encoded strings.Builder
			encoder := json.NewEncoder(&encoded)
			encoder.SetEscapeHTML(false)
			if err := encoder.Encode([]any{made.Notification, made.Data}); err != nil {
				t.Fatal(err)
			}
			if encoded.Len() > 4000 || encoded.Len() < 3000 {
				t.Errorf("a message of %q takes %d bytes", character, encoded.Len())
			}
		}
		if character != "\x01" && queued.Title.String() != strings.Repeat(character, 200) {
			t.Errorf("a title of 200 %q is cut", character)
		}
		if !utf8.ValidString(queued.Body.String()) || !strings.HasSuffix(queued.Body.String(), ellipsis) {
			t.Errorf("a body of %q is cut badly", character)
		}
	}
}
