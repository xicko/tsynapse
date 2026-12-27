package agents

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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

var errWasSent = errors.New("the build was sent over the hub")

func TestABuildForASimulatedPhoneStaysOnItsComputer(t *testing.T) {
	t.Parallel()
	b, _ := newPhoneBench(t)
	session := b.startAt(workshop, "/work/app", nil)
	phoneID := uuid.New()
	var asked nodelink.AgentSimulatedInstallHere
	var answer error
	b.fixture.Nodes.Handlers[nodelink.MethodAgentInstallHere] = func(_ string, parameters any) (any, error) {
		asked, _ = parameters.(nodelink.AgentSimulatedInstallHere)
		return nodelink.AgentSimulatedInstalled{Computer: "10.0.0.1"}, answer
	}
	file := core.PhoneFile{Path: "out/app.apk", Open: func(context.Context) (core.PhoneBuild, error) {
		return core.PhoneBuild{}, errWasSent
	}}
	phone := b.service.SimulatedPhone(uuid.MustParse(session.ID), phoneID)
	note, err := phone.InstallForAgent(t.Context(), workshop, file)
	if err != nil || !strings.Contains(note, "10.0.0.1") {
		t.Fatalf("InstallForAgent() = %q, %v", note, err)
	}
	if want := (nodelink.AgentSimulatedInstallHere{PhoneID: phoneID.String(), SessionID: session.ID, Run: 1, File: file.Path}); asked != want {
		t.Fatalf("the computer was asked %+v, want %+v", asked, want)
	}
	answer = nodelink.Errorf(nodelink.CodeNotFound, "there is no file at this path")
	if _, err := phone.InstallForAgent(t.Context(), workshop, file); err == nil || errors.Is(err, errWasSent) || !strings.Contains(err.Error(), "no file") {
		t.Fatalf("InstallForAgent() = %v, want the answer of the computer", err)
	}
	answer = nodelink.Errorf(nodelink.CodeUnknownMethod, "not supported here")
	if _, err := phone.InstallForAgent(t.Context(), workshop, file); !errors.Is(err, errWasSent) {
		t.Fatalf("InstallForAgent() = %v on an older computer, want the build over the hub", err)
	}
}
