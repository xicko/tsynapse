package agent

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestWhatFillsAConversation(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		answer string
		want   []nodelink.AgentRoomPart
	}{
		"more in the pieces than in the messages": {
			`{"categories":[{"id":"messages","kind":"used","tokens":10}],"messageBreakdown":{"toolResultTokens":900,"attachmentTokens":-5}}`,
			[]nodelink.AgentRoomPart{{Kind: "results", Tokens: 10}},
		},
		"no pieces of the messages": {
			`{"categories":[{"id":"messages","kind":"used","tokens":10},{"id":"skills","kind":"used","tokens":0}]}`,
			[]nodelink.AgentRoomPart{{Kind: "messages", Tokens: 10}},
		},
		"rows of a later version": {
			`{"categories":[{"id":"new","kind":"used","tokens":3},{"kind":"used","tokens":4},{"id":"messages","kind":"new","tokens":5},{"id":"new","kind":"buffer","tokens":6}]}`,
			[]nodelink.AgentRoomPart{{Kind: "other", Tokens: 7}, {Kind: "reserve", Tokens: 6}},
		},
		"rows of an earlier version": {`{"categories":[{"name":"Messages","tokens":10}]}`, []nodelink.AgentRoomPart{}},
		"nothing":                    {`{}`, []nodelink.AgentRoomPart{}},
	} {
		var told claudeRoomAnswer
		if err := json.Unmarshal([]byte(test.answer), &told); err != nil {
			t.Fatal(err)
		}
		if got := told.parts().Parts; !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: %+v, want %+v", name, got, test.want)
		}
	}
}
