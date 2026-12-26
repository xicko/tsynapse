//go:build unix

package screen

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/screen/screentest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheProgramForThePhoneIsTheOneThatWasReviewed(t *testing.T) {
	t.Parallel()
	if sum := sha256.Sum256(program); hex.EncodeToString(sum[:]) != programChecksum {
		t.Fatalf("the scrcpy server has the checksum %x, want %s", sum, programChecksum)
	}
	if !strings.Contains(License(), "Apache License") {
		t.Fatal("the licence of scrcpy is missing")
	}
}

func TestAScreenIsShownFromTheFirstPictureToTheLast(t *testing.T) {
	t.Parallel()
	phone := screentest.New(t)
	screens, hub := computerFor(t, phone)
	viewer := look(t, hub, nodelink.ScreenOpen{})
	shown := phone.Next()
	if !bytes.Equal(shown.Jar, program) {
		t.Fatal("the phone got another program")
	}
	for _, option := range []string{"max_size=1280 ", "video_bit_rate=4000000 ", "max_fps=60 ", "audio=false ", "clipboard_autosync=false "} {
		if !strings.Contains(shown.Command, option) {
			t.Errorf("the phone was started without %s", option)
		}
	}
	viewer.sees("size", shown.Resize(576, 1280))
	viewer.sees("configuration", shown.Config())
	viewer.sees("first picture", shown.Key(3000))
	viewer.sees("second picture", shown.Picture(200))
	if screens.Busy() == "" || screens.Holds() == "" {
		t.Fatal("nobody knows that a screen is shown")
	}
	viewer.stream.Close()
	if word := shown.LastWord(); word != "" {
		t.Fatalf("the phone was told %q at the end", word)
	}
	until.True(t, "the computer is free again", func() bool { return screens.Busy() == "" && !screens.servers.IsRunning() })
	if servers := phone.Servers(); !slices.Equal(servers, []string{"100"}) {
		t.Fatalf("the adb servers ran with %q, want one with bursts and without USB and mDNS", servers)
	}
}

func TestAPhoneOnACableIsShownThroughTheServerThatHasTheCable(t *testing.T) {
	t.Parallel()
	phone := screentest.New(t)
	phone.AnswerConnect("failed to connect")
	screens, hub := computerFor(t, phone)
	viewer := look(t, hub, nodelink.ScreenOpen{Serial: nodelink.OnCable(cableServer + "-7")})
	shown := phone.Next()
	viewer.sees("size", shown.Resize(576, 1280))
	if servers := phone.Servers(); screens.servers.IsRunning() || len(servers) != 0 {
		t.Fatalf("adb servers without USB were started: %q", servers)
	}
	if asked := phone.Asked(); !slices.Equal(asked, []string{"host:transport-id:7"}) {
		t.Fatalf("the screen goes to %q", asked)
	}
	viewer.stream.Close()
	until.True(t, "the computer is free again", func() bool { return screens.Busy() == "" })
}

func TestAScreenThatCannotBeShown(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		request nodelink.ScreenOpen
		answer  string
		code    nodelink.Code
		words   string
	}{
		"no phone":            {nodelink.ScreenOpen{Quality: middling}, "", nodelink.CodeInvalid, "an address and a port"},
		"an option":           {nodelink.ScreenOpen{Serial: "-a", Quality: middling}, "", nodelink.CodeInvalid, "an address and a port"},
		"a serial":            {nodelink.ScreenOpen{Serial: "0123456789ABCDEF", Quality: middling}, "", nodelink.CodeInvalid, "an address and a port"},
		"no number":           {nodelink.ScreenOpen{Serial: nodelink.OnCable("7"), Quality: middling}, "", nodelink.CodeInvalid, "an address and a port"},
		"a cable that is out": {nodelink.ScreenOpen{Serial: nodelink.OnCable("ENDED-7"), Quality: middling}, "", nodelink.CodeUnavailable, "not on the cable any more"},
		"no quality":          {nodelink.ScreenOpen{Serial: serial}, "", nodelink.CodeInvalid, "not valid"},
		"a phone that is off": {nodelink.ScreenOpen{Serial: serial, Quality: middling}, "failed to connect to '" + serial + "': Operation timed out", nodelink.CodeUnavailable, "Operation timed out"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			phone := screentest.New(t)
			phone.AnswerConnect(test.answer)
			screens, hub := computerFor(t, phone)
			err := hub.Call(t.Context(), nodelink.MethodADBScreen, test.request, nil)
			if !nodelink.HasCode(err, test.code) || !strings.Contains(err.Error(), test.words) {
				t.Fatalf("error = %v, want %s with %q", err, test.code, test.words)
			}
			if screens.Busy() != "" {
				t.Fatal("the computer still counts as busy")
			}
		})
	}
}

func TestAPhoneThatCannotStartThePicture(t *testing.T) {
	t.Parallel()
	phone := screentest.New(t)
	phone.RefusePictures(true)
	_, hub := computerFor(t, phone)
	if err := look(t, hub, nodelink.ScreenOpen{}).ends(); !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.Contains(err.Error(), "could not start") {
		t.Fatalf("error = %v, want that the phone could not start", err)
	}
}

func TestAPhoneThatLeavesEndsTheView(t *testing.T) {
	t.Parallel()
	phone := screentest.New(t)
	_, hub := computerFor(t, phone)
	viewer := look(t, hub, nodelink.ScreenOpen{})
	shown := phone.Next()
	viewer.sees("size", shown.Resize(576, 1280))
	shown.Leave()
	if err := viewer.ends(); !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.Contains(err.Error(), "stopped") {
		t.Fatalf("error = %v, want that the phone stopped", err)
	}
}

func TestOneComputerShowsOnlyAFewScreens(t *testing.T) {
	t.Parallel()
	phone := screentest.New(t)
	_, hub := computerFor(t, phone)
	for range mostViews {
		look(t, hub, nodelink.ScreenOpen{})
		phone.Next()
	}
	err := hub.Call(t.Context(), nodelink.MethodADBScreen, nodelink.ScreenOpen{Serial: serial, Quality: middling}, nil)
	if !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("error = %v, want that there are enough", err)
	}
	if servers := phone.Servers(); len(servers) != 1 {
		t.Fatalf("%d adb servers ran, want one for all views", len(servers))
	}
}

func TestOnlyAPhoneThatSleptGoesBackToSleep(t *testing.T) {
	t.Parallel()
	const sleep = "input keyevent KEYCODE_SLEEP"
	phone := screentest.New(t)
	phone.Sleeps()
	_, hub := computerFor(t, phone)
	viewer := look(t, hub, nodelink.ScreenOpen{})
	first := phone.Next()
	viewer.sees("size", first.Resize(576, 1280))
	if !strings.Contains(first.Command, sleep) {
		t.Fatal("the phone does not know how to go back to sleep")
	}
	viewer.say(nodelink.ScreenInput{Quality: &low})
	second := phone.Next()
	viewer.seesTheStartOf(second)
	if word := first.LastWord(); word != keepAwake {
		t.Fatalf("the first run ended with %q, so the phone went dark under the second", word)
	}
	if !strings.Contains(second.Command, "state=mWakefulness=Asleep") {
		t.Fatal("the second run does not know that the phone slept")
	}
}
