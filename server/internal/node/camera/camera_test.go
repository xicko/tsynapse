package camera

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image/jpeg"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed/printedtest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func at(desk *madeUpDesk, pace pace) *Cameras {
	return newCameras(desk, desk, pace, slog.New(slog.DiscardHandler))
}

func TestTheMessageIsThereAsLongAsTheCameraIsOn(t *testing.T) {
	desk := newDesk()
	cameras := at(desk, quickPace)
	hub := linked(t, cameras)
	phone := look(t, hub, "phone", middling)
	phone.begins()
	phone.sees()
	tablet := look(t, hub, "tablet", middling)
	tablet.begins()
	tablet.sees()
	if cameras.Holds() == "" {
		t.Fatal("an update may stop the node while somebody looks")
	}
	phone.stream.Close()
	until.True(t, "the message names only who still looks", func() bool { return desk.counts("message tablet") == 1 })
	tablet.sees()
	tablet.stream.Close()
	until.True(t, "the message goes away", func() bool { return desk.counts("message gone") == 1 })
	want := []string{"message phone", "camera on", "message phone,tablet", "message tablet", "camera off", "message gone"}
	if saw := desk.saw(); !slices.Equal(saw, want) {
		t.Fatalf("the person at the computer saw %q, want %q", saw, want)
	}
	if cameras.Holds() != "" {
		t.Fatal("the node still says that somebody looks")
	}
}

func TestNoPictureWithoutTheMessage(t *testing.T) {
	desk := newDesk()
	desk.hidden = endedAs(nodelink.CameraNobodyThere, nil)
	look(t, linked(t, at(desk, quickPace)), "phone", middling).endsWith(nodelink.CameraNobodyThere)
	if desk.counts("camera on") > 0 {
		t.Fatal("the camera was on without a message")
	}
}

func TestAViewThatEndsWhileTheMessageComesOpensNoCamera(t *testing.T) {
	stopped := newDesk()
	stopped.during = func() { stopped.vanish(nodelink.CameraStopped) }
	look(t, linked(t, at(stopped, quickPace)), "phone", middling).endsWith(nodelink.CameraStopped)

	left := newDesk()
	cameras, shown := at(left, quickPace), make(chan struct{})
	left.during = func() {
		close(shown)
		cameras.mutex.Lock()
		leaving := cameras.viewers[0]
		cameras.mutex.Unlock()
		until.Received(t, leaving.life.Done())
		if held, mayWatch := cameras.join(leaving); held != nil || mayWatch {
			t.Error("a viewer who left gets a camera")
		}
	}
	phone := look(t, linked(t, cameras), "phone", middling)
	until.Received(t, shown)
	phone.stream.Close()
	for _, desk := range []*madeUpDesk{stopped, left} {
		until.True(t, "the message goes away", func() bool { return desk.counts("message gone") == 1 })
		if desk.counts("camera on") > 0 {
			t.Fatalf("the person at the computer saw %q", desk.saw())
		}
	}
}

func TestTheComputerEndsEachView(t *testing.T) {
	desk := newDesk()
	hub := linked(t, at(desk, quickPace))
	phone, tablet := look(t, hub, "phone", middling), look(t, hub, "tablet", middling)
	phone.begins()
	tablet.begins()
	desk.vanish(nodelink.CameraStopped)
	phone.endsWith(nodelink.CameraStopped)
	tablet.endsWith(nodelink.CameraStopped)
	until.True(t, "the camera is off", func() bool { return desk.counts("camera off") == 1 })

	again := look(t, hub, "phone", middling)
	again.begins()
	if saw := desk.saw(); saw[len(saw)-1] != "camera on" || saw[len(saw)-2] != "message phone" {
		t.Fatalf("the camera is on again, and the person at the computer saw %q", saw)
	}
}

func TestTheComputerKeepsNoPicture(t *testing.T) {
	folder := t.TempDir()
	t.Chdir(folder)
	for _, name := range []string{"HOME", "TMPDIR", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, folder)
	}
	var log printedtest.Buffer
	desk := newDesk()
	hub := linked(t, newCameras(desk, desk, quickPace, slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	phone := look(t, hub, "phone", middling)
	phone.begins()
	start := phone.sees()[:12]
	desk.broken <- endedAs(nodelink.CameraOther, errors.New("the camera broke"))
	phone.endsWith(nodelink.CameraOther)
	until.True(t, "the end is in the log", func() bool { return log.Count("the camera broke") > 0 })
	for _, form := range []string{strconv.Quote(string(start)), base64.StdEncoding.EncodeToString(start), strings.Trim(fmt.Sprintf("%d", start), "[]")} {
		if log.Count(strings.Trim(form, `"`)) > 0 {
			t.Errorf("the node writes down the picture: %s", log.String())
		}
	}
	if kept, err := os.ReadDir(folder); err != nil || len(kept) > 0 {
		t.Errorf("the node keeps %v, %v", kept, err)
	}
}

func TestThreeLookAndTheFourthDoesNot(t *testing.T) {
	desk := newDesk()
	hub := linked(t, at(desk, quickPace))
	for _, device := range []string{"phone", "tablet", "laptop"} {
		look(t, hub, device, middling).begins()
	}
	look(t, hub, "watch", middling).endsWith(nodelink.CameraFull)
	if desk.counts("camera on") != 1 {
		t.Fatalf("the camera was opened %d times for three", desk.counts("camera on"))
	}
}

func TestAViewNobodyWatchesEnds(t *testing.T) {
	silent, long := quickPace, quickPace
	silent.silence, long.longest = 200*time.Millisecond, 200*time.Millisecond
	for want, pace := range map[nodelink.CameraEnd]pace{nodelink.CameraLeft: silent, nodelink.CameraTimeOver: long} {
		desk := newDesk()
		phone := look(t, linked(t, at(desk, pace)), "phone", middling)
		phone.begins()
		phone.endsWith(want)
		until.True(t, "the camera is off", func() bool { return desk.counts("camera off") == 1 })
	}
}

func TestACameraThatEndsSaysWhy(t *testing.T) {
	desk := newDesk()
	hub := linked(t, at(desk, quickPace))
	phone := look(t, hub, "phone", middling)
	phone.begins()
	desk.broken <- endedAs(nodelink.CameraUnplugged, errors.New("no such device"))
	phone.endsWith(nodelink.CameraUnplugged)

	used := newDesk()
	used.refuses = endedAs(nodelink.CameraInUse, nil)
	look(t, linked(t, at(used, quickPace)), "phone", middling).endsWith(nodelink.CameraInUse)
	until.True(t, "the message goes away", func() bool { return used.counts("message gone") == 1 })

	still, stalls := newDesk(), quickPace
	stalls.stalled = time.Nanosecond
	waiting := look(t, linked(t, at(still, stalls)), "phone", middling)
	waiting.begins()
	waiting.endsWith(nodelink.CameraOther)
}

func TestTheCameraGrowsWithItsViewers(t *testing.T) {
	desk := newDesk()
	hub := linked(t, at(desk, quickPace))
	phone := look(t, hub, "phone", middling)
	phone.begins()
	phone.sees()
	large := middling
	large.LongestSide = 1280
	phone.says(nodelink.CameraInput{Quality: &large})
	until.True(t, "the larger picture arrives", func() bool {
		size, err := jpeg.DecodeConfig(bytes.NewReader(phone.sees()))
		return err == nil && size.Width == 1280
	})
	small := middling
	small.LongestSide = 320
	phone.says(nodelink.CameraInput{Quality: &small})
	until.True(t, "the smaller picture arrives", func() bool {
		size, err := jpeg.DecodeConfig(bytes.NewReader(phone.sees()))
		return err == nil && size.Width == 320
	})
	if desk.counts("camera on") != 2 {
		t.Fatalf("the camera was opened %d times, want again only for more", desk.counts("camera on"))
	}
}

func TestASlowViewerMissesWholePictures(t *testing.T) {
	desk := newDesk()
	hub := linked(t, at(desk, quickPace))
	slow := middling
	slow.BytesPerSecond, slow.FramesPerSecond = nodelink.CameraLeastBytes, 10
	phone := look(t, hub, "phone", slow)
	phone.begins()
	underway := 0
	for output := phone.next(); !output.Skipped; output = phone.next() {
		underway += len(output.Picture) + headLength
		if underway > leastWindow {
			t.Fatalf("%d bytes are on their way and nobody has them", underway)
		}
	}
	phone.says(nodelink.CameraInput{Acknowledged: underway})
	if len(phone.sees()) == 0 {
		t.Fatal("no picture after the slow viewer has all of them")
	}
}
