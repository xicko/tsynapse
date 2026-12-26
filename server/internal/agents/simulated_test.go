package agents

import (
	"reflect"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
)

func TestATextBecomesCommandsThatTypeItAsItIs(t *testing.T) {
	t.Parallel()
	text := func(content string) []string { return []string{"input", "text", content} }
	enter, tab := []string{"input", "keyevent", "KEYCODE_ENTER"}, []string{"input", "keyevent", "KEYCODE_TAB"}
	for content, want := range map[string][][]string{
		"it's 5 o'clock":     {text("it's 5 o'clock")},
		"one\r\ntwo\n":       {text("one"), enter, text("two"), enter},
		"name\tcity":         {text("name"), tab, text("city")},
		"\n":                 {enter},
		"100%safe and 5 % s": {text("100%"), text("safe and 5 % s")},
		"%s%s%":              {text("%"), text("s%"), text("s%")},
	} {
		if got := inputFor(core.PhoneTouch{Kind: touchText, Text: content}); !reflect.DeepEqual(got, want) {
			t.Errorf("typing %q runs %q, want %q", content, got, want)
		}
	}
}
