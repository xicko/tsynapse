//go:build unix

package screen

import (
	"bytes"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/screen/screentest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func started(t *testing.T, request nodelink.ScreenOpen) (*screentest.Phone, *viewer, *screentest.Run) {
	t.Helper()
	phone := screentest.New(t)
	_, hub := computerFor(t, phone)
	viewer := look(t, hub, request)
	shown := phone.Next()
	viewer.sees("size", shown.Resize(576, 1280))
	viewer.sees("configuration", shown.Config())
	return phone, viewer, shown
}

func TestASlowViewerMissesPicturesAndThenGetsAFreshOne(t *testing.T) {
	t.Parallel()
	_, viewer, shown := started(t, nodelink.ScreenOpen{})
	size := uint32(windowFor(middling.BitRate) / 3)
	received := 0
	for _, packet := range [][]byte{shown.Key(size), shown.Picture(size)} {
		viewer.sees("picture", packet)
		received += len(packet)
	}
	for range 5 {
		shown.Picture(size)
	}
	if output := viewer.receive(); !output.Skipped {
		t.Fatalf("got %d bytes, want the word that pictures are missing", len(output.Packet))
	}
	viewer.seesNothing()
	if !shown.HearsNothing() {
		t.Fatal("the phone was asked for a fresh picture that has no room yet")
	}
	viewer.say(nodelink.ScreenInput{Acknowledged: received})
	if message := shown.Told(); !bytes.Equal(message, freshVideo()) {
		t.Fatalf("the phone was told %v, want to start afresh", message)
	}
	shown.Picture(size)
	viewer.sees("size", shown.Resize(576, 1280))
	viewer.sees("configuration", shown.Config())
	viewer.sees("fresh picture", shown.Key(size))
	viewer.sees("picture after it", shown.Picture(100))
}

func TestAViewerWhoComesBackStartsWithAFreshPicture(t *testing.T) {
	t.Parallel()
	_, viewer, shown := started(t, nodelink.ScreenOpen{})
	viewer.sees("picture", shown.Key(500))
	viewer.say(nodelink.ScreenInput{Control: touch(touchDown, 10, 20, 576, 1280)})
	if message := shown.Told(); message[1] != touchDown {
		t.Fatalf("the phone was told %v", message)
	}
	viewer.say(nodelink.ScreenInput{Watched: pointerTo(false)})
	if message := shown.Told(); message[1] != touchUp || message[touchPressure] != 0 || !bytes.Equal(message[2:22], touch(touchDown, 10, 20, 576, 1280)[2:22]) {
		t.Fatalf("the phone was told %v, want that the finger is gone", message)
	}
	shown.Picture(300)
	viewer.seesNothing()
	viewer.say(nodelink.ScreenInput{Watched: pointerTo(true)})
	if message := shown.Told(); !bytes.Equal(message, freshVideo()) {
		t.Fatalf("the phone was told %v, want to start afresh", message)
	}
	size, configuration := viewer.receive(), viewer.receive()
	if kindOf(uint32(size.Packet[0])<<24) != sessionPacket || kindOf(uint32(configuration.Packet[0])<<24) != configPacket {
		t.Fatal("the viewer does not learn what the picture looks like")
	}
	viewer.sees("fresh picture", shown.Key(500))
}

func TestAnotherQualityTakesOverWithoutAGap(t *testing.T) {
	t.Parallel()
	phone, viewer, first := started(t, nodelink.ScreenOpen{})
	viewer.sees("picture", first.Key(500))
	viewer.say(nodelink.ScreenInput{Quality: &middling})
	if !phone.IsLeftAlone() {
		t.Fatal("the same quality started the phone again")
	}
	viewer.say(nodelink.ScreenInput{Quality: &low})
	second := phone.Next()
	size, configuration := second.Resize(288, 640), second.Config()
	viewer.sees("picture meanwhile", first.Picture(100))
	picture := second.Key(200)
	viewer.sees("new size", size)
	viewer.sees("new configuration", configuration)
	viewer.sees("new picture", picture)
	if word := first.LastWord(); word != keepAwake {
		t.Fatalf("the first run ended with %q", word)
	}
	viewer.say(nodelink.ScreenInput{Control: touch(touchDown, 288, 640, 576, 1280)})
	if message := second.Told(); !bytes.Equal(message, touch(touchDown, 144, 320, 288, 640)) {
		t.Fatalf("the phone was told %v, want the touch where it was meant", message)
	}
}

func TestAnotherQualityWaitsForTheFinger(t *testing.T) {
	t.Parallel()
	phone, viewer, first := started(t, nodelink.ScreenOpen{})
	viewer.say(nodelink.ScreenInput{Control: touch(touchDown, 10, 20, 576, 1280)})
	first.Told()
	viewer.say(nodelink.ScreenInput{Quality: &low})
	second := phone.Next()
	size, configuration, picture := second.Resize(288, 640), second.Config(), second.Key(300)
	viewer.sees("picture meanwhile", first.Key(100))
	viewer.say(nodelink.ScreenInput{Control: touch(touchUp, 10, 20, 576, 1280)})
	if message := first.Told(); message[1] != touchUp {
		t.Fatalf("the run with the finger was told %v", message)
	}
	viewer.sees("new size", size)
	viewer.sees("new configuration", configuration)
	fresh := second.Key(400)
	switch shown := viewer.receive().Packet; {
	case bytes.Equal(shown, picture):
		viewer.sees("picture after the one that came late", fresh)
	case !bytes.Equal(shown, fresh):
		t.Fatalf("the viewer sees %v, want a whole picture", shown)
	default:
		if message := second.Told(); !bytes.Equal(message, freshVideo()) {
			t.Fatalf("the phone was told %v, want a picture that the viewer has not missed", message)
		}
	}
}

func TestAQualityThatDoesNotStartChangesNothing(t *testing.T) {
	t.Parallel()
	phone, viewer, shown := started(t, nodelink.ScreenOpen{})
	phone.RefusePictures(true)
	viewer.say(nodelink.ScreenInput{Quality: &low})
	viewer.sees("picture", shown.Key(500))
	phone.RefusePictures(false)
	other := nodelink.ScreenQuality{LongestSide: 800, BitRate: 800_000, FramesPerSecond: 24}
	viewer.say(nodelink.ScreenInput{Quality: &other})
	viewer.seesTheStartOf(phone.Next())
}
