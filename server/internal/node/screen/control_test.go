//go:build unix

package screen

import (
	"bytes"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestWhatAPhoneCanBeTold(t *testing.T) {
	t.Parallel()
	key := append([]byte{byte(controlKey)}, make([]byte, keyBytes-1)...)
	text := append([]byte{byte(controlText), 0, 0, 0, 5}, "hello"...)
	for name, test := range map[string]struct {
		message []byte
		isValid bool
	}{
		"a key":                    {key, true},
		"half a key":               {key[:8], false},
		"text":                     {text, true},
		"text of another length":   {text[:8], false},
		"text that is too long":    {append([]byte{byte(controlText), 0, 0, 2, 0}, make([]byte, 512)...), false},
		"a touch":                  {touch(touchDown, 1, 2, 3, 4), true},
		"two touches":              {append(touch(touchDown, 1, 2, 3, 4), 0), false},
		"back":                     {[]byte{byte(controlBackOrWake), 0}, true},
		"turn it":                  {[]byte{byte(controlRotate)}, true},
		"something to paste":       {clip("слово", true), true},
		"nothing to paste":         {clip("", true), false},
		"read the clipboard":       {askForClipboard(), false},
		"start an app":             {append([]byte{16, 4}, "home"...), false},
		"the panel for USB":        {[]byte{15}, false},
		"the power of the display": {displayPower(false), false},
		"a fresh picture":          {freshVideo(), false},
		"nothing":                  {nil, false},
	} {
		if _, isValid := checkControl(test.message); isValid != test.isValid {
			t.Errorf("%s counts as valid: %v, want %v", name, isValid, test.isValid)
		}
	}
}

func TestATouchLandsWhereItWasMeant(t *testing.T) {
	t.Parallel()
	shown := size{width: 288, height: 640}
	for name, test := range map[string]struct{ message, want []byte }{
		"the same size":     {touch(touchDown, 5, 6, 288, 640), touch(touchDown, 5, 6, 288, 640)},
		"twice the size":    {touch(touchDown, 100, 200, 576, 1280), touch(touchDown, 50, 100, 288, 640)},
		"the last corner":   {touch(touchDown, 576, 1280, 576, 1280), touch(touchDown, 287, 639, 288, 640)},
		"before it turned":  {touch(touchDown, 5, 6, 640, 288), touch(touchDown, 5, 6, 640, 288)},
		"without any size":  {touch(touchDown, 5, 6, 0, 0), touch(touchDown, 5, 6, 0, 0)},
		"a negative corner": {touch(touchDown, 1<<32-1, 0, 576, 1280), touch(touchDown, 287, 0, 288, 640)},
	} {
		if got := fitTo(shown, test.message, touchPosition); !bytes.Equal(got, test.want) {
			t.Errorf("%s: %v, want %v", name, got, test.want)
		}
	}
}

func TestAPasteGivesTheClipboardBack(t *testing.T) {
	t.Parallel()
	_, viewer, shown := started(t, nodelink.ScreenOpen{})
	viewer.say(nodelink.ScreenInput{Control: clip("сайн", true)})
	if message := shown.Told(); !bytes.Equal(message, askForClipboard()) {
		t.Fatalf("the phone was told %v, want the question for its clipboard", message)
	}
	shown.Answer(answered())
	if message := shown.Told(); !bytes.Equal(message, clip("сайн", true)) {
		t.Fatalf("the phone was told %v, want the paste", message)
	}
	viewer.say(nodelink.ScreenInput{Control: clip("уу", true)})
	if message := shown.Told(); !bytes.Equal(message, clip("уу", true)) {
		t.Fatalf("the phone was told %v, want the second paste without another question", message)
	}
	viewer.stream.Close()
	if message := shown.Told(); !bytes.Equal(message, putBack(answered()[1:])) {
		t.Fatalf("the phone was told %v, want its old clipboard back", message)
	}
	shown.Answer([]byte{deviceAck, 0, 0, 0, 0, 0, 0, 0, answerSequence})
	shown.LastWord()
	viewer.seesNothing()
}

func TestTheClipboardComesBackDuringTheView(t *testing.T) {
	t.Parallel()
	_, viewer, shown := started(t, nodelink.ScreenOpen{})
	viewer.say(nodelink.ScreenInput{Control: clip("сайн", true)})
	shown.Told()
	shown.Answer(answered())
	shown.Told()
	if message := shown.Told(); !bytes.Equal(message, putBack(answered()[1:])) {
		t.Fatalf("the phone was told %v, want its old clipboard back", message)
	}
	viewer.say(nodelink.ScreenInput{Control: clip("kept", false)})
	if message := shown.Told(); !bytes.Equal(message, clip("kept", false)) {
		t.Fatalf("the phone was told %v, want what was copied", message)
	}
}

func TestTheDisplayStaysOffAlsoAfterAChange(t *testing.T) {
	t.Parallel()
	phone, viewer, first := started(t, nodelink.ScreenOpen{Dark: true})
	if message := first.Told(); !bytes.Equal(message, displayPower(false)) {
		t.Fatalf("the phone was told %v, want its display off", message)
	}
	viewer.say(nodelink.ScreenInput{Quality: &low})
	second := phone.Next()
	viewer.sees("new size", second.Resize(288, 640))
	if message := second.Told(); !bytes.Equal(message, displayPower(false)) {
		t.Fatalf("the phone was told %v, want its display off again", message)
	}
	viewer.say(nodelink.ScreenInput{Dark: pointerTo(false)})
	if message := second.Told(); !bytes.Equal(message, displayPower(true)) {
		t.Fatalf("the phone was told %v, want its display on", message)
	}
}
