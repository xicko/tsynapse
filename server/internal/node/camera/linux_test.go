//go:build linux && !madeupcamera

package camera

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/vladimirvivien/go4vl/v4l2"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheSmallestSizeThatIsEnough(t *testing.T) {
	var fixed []v4l2.FrameSizeEnum
	for _, one := range []size{{1920, 1080}, {640, 480}, {640, 360}, {1280, 720}, {320, 240}} {
		fixed = append(fixed, v4l2.FrameSizeEnum{Type: v4l2.FrameSizeTypeDiscrete, Size: v4l2.FrameSize{MaxWidth: one.width, MaxHeight: one.height}})
	}
	anySize := []v4l2.FrameSizeEnum{{Type: v4l2.FrameSizeTypeStepwise, Size: v4l2.FrameSize{MinWidth: 48, MaxWidth: 1920, StepWidth: 16, MinHeight: 32, MaxHeight: 1080, StepHeight: 8}}}
	for _, one := range []struct {
		sizes []v4l2.FrameSizeEnum
		side  int
		want  size
	}{
		{fixed, 640, size{640, 360}},
		{fixed, 641, size{1280, 720}},
		{fixed, 160, size{320, 240}},
		{fixed, 4000, size{1920, 1080}},
		{anySize, 640, size{640, 360}},
		{anySize, 4000, size{1920, 1080}},
		{nil, 640, size{}},
	} {
		if got := bestOf(one.sizes, one.side); got != one.want {
			t.Errorf("%d of %d sizes gives %v, want %v", one.side, len(one.sizes), got, one.want)
		}
	}
}

func TestWhyACameraCannotBeOpened(t *testing.T) {
	here := filepath.Join(t.TempDir(), "video0")
	if err := os.WriteFile(here, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, one := range []struct {
		path string
		err  error
		want nodelink.CameraEnd
	}{
		{here, syscall.EBUSY, nodelink.CameraInUse},
		{here, syscall.EACCES, nodelink.CameraNotAllowed},
		{here, syscall.ENODEV, nodelink.CameraUnplugged},
		{here, syscall.EIO, nodelink.CameraOther},
		{here + "1", syscall.EIO, nodelink.CameraUnplugged},
	} {
		if got := whyOf(asEnding(one.path, fmt.Errorf("open: %w", one.err))); got != one.want {
			t.Errorf("%v at %s is %q, want %q", one.err, filepath.Base(one.path), got, one.want)
		}
	}
}

func TestACameraHasOneNameThatLasts(t *testing.T) {
	folder := t.TempDir()
	byID, byPath, video := filepath.Join(folder, "by-id"), filepath.Join(folder, "by-path"), filepath.Join(folder, "video0")
	for _, err := range []error{
		os.Mkdir(byID, 0o700), os.Mkdir(byPath, 0o700), os.WriteFile(video, nil, 0o600),
		os.Symlink("../video0", filepath.Join(byID, "usb-camera")), os.Symlink("../video0", filepath.Join(byPath, "pci-1")),
		os.Symlink("../video9", filepath.Join(byPath, "pci-2")),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if names := namesIn([]string{byID, byPath}); len(names) != 1 || names[video] != "usb-camera" {
		t.Fatalf("the cameras are called %v", names)
	}
	for card, want := range map[string]string{"HD Webcam: HD Webcam": "HD Webcam", "HD Pro Webcam C920": "HD Pro Webcam C920", "Desk: Left": "Desk: Left", " Eye ": "Eye"} {
		if got := plainName(card); got != want {
			t.Errorf("%q is called %q, want %q", card, got, want)
		}
	}
}
