package agents

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestOnlyWhatTheHubSaysInASessionIsTranslated(t *testing.T) {
	t.Parallel()
	const hubWords, hubWordsInMongolian = "nobody answered in time", "хугацаанд нь хэн ч хариулсангүй"
	for name, test := range map[string]struct{ event, want AgentEvent }{
		"a message of the agent": {AgentEvent{Kind: kindMessage, Text: hubWords}, AgentEvent{Kind: kindMessage, Text: hubWords}},
		"a prompt":               {AgentEvent{Kind: kindPrompt, Text: hubWords}, AgentEvent{Kind: kindPrompt, Text: hubWords}},
		"the end of a tool":      {AgentEvent{Kind: "result", Detail: hubWords}, AgentEvent{Kind: "result", Detail: hubWords}},
		"a state":                {AgentEvent{Kind: kindState, Text: stateIdle, Detail: hubWords}, AgentEvent{Kind: kindState, Text: stateIdle, Detail: hubWordsInMongolian}},
		"a denied request with the words of a person": {
			AgentEvent{Kind: kindState, Tool: "Bash", Detail: "denied from Kettle: " + hubWords},
			AgentEvent{Kind: kindState, Tool: "Bash", Detail: "Kettle дээрээс татгалзсан: " + hubWords},
		},
		"a message that was not delivered": {
			AgentEvent{Kind: kindError, Text: "Not delivered, because the computer was offline for 24 hours:\n" + hubWords},
			AgentEvent{Kind: kindError, Text: "Хүргээгүй: компьютер 24 цаг холболтгүй байсан:\n" + hubWords},
		},
		"an error of the agent": {AgentEvent{Kind: kindError, Text: "API Error: 529"}, AgentEvent{Kind: kindError, Text: "API Error: 529"}},
	} {
		got, _ := test.event.ToldIn(wording.Mongolian).(AgentEvent)
		if got.Text != test.want.Text || got.Detail != test.want.Detail {
			t.Errorf("%s reads %q and %q, want %q and %q", name, got.Text, got.Detail, test.want.Text, test.want.Detail)
		}
	}
}

func TestTheReasonOfAPersonIsNotTranslated(t *testing.T) {
	t.Parallel()
	const reason, inMongolian = "nobody answered in time", "хугацаанд нь хэн ч хариулсангүй"
	for deviceID, want := range map[string]string{"": inMongolian, "nKettle": reason} {
		told, _ := AgentApproval{Reason: reason, DecidedBy: deviceID}.ToldIn(wording.Mongolian).(AgentApproval)
		if told.Reason != want {
			t.Errorf("a request that %q decided gives the reason %q, want %q", deviceID, told.Reason, want)
		}
	}
}
