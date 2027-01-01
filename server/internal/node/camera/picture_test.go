package camera

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/camera/cameratest"
)

const plenty = 1 << 20

func painted(t *testing.T, taken frame, longestSide, mostBytes int) (image.Image, []byte) {
	t.Helper()
	picture, err := newPainter().paint(taken, longestSide, mostBytes)
	if err != nil {
		t.Fatal(err)
	}
	read, err := jpeg.Decode(bytes.NewReader(picture))
	if err != nil {
		t.Fatalf("nobody can read the picture: %v", err)
	}
	return read, picture
}

func TestAPictureThatFitsStaysAsTheCameraMadeIt(t *testing.T) {
	made := cameratest.JPEG(640, 360, 3)
	if _, picture := painted(t, frame{format: MJPG, data: made}, 640, plenty); !bytes.Equal(picture, made) {
		t.Fatal("a picture of the right size was written again")
	}
	read, picture := painted(t, frame{format: MJPG, data: made}, 320, plenty)
	if size := read.Bounds().Size(); size != image.Pt(320, 180) {
		t.Fatalf("the smaller picture has %v", size)
	}
	if _, tight := painted(t, frame{format: MJPG, data: made}, 640, len(picture)/4); len(tight) >= len(made) {
		t.Fatalf("a slow connection gets %d bytes, the camera made %d", len(tight), len(made))
	}
}

func TestAPictureWithoutTablesGetsThem(t *testing.T) {
	made := cameratest.JPEG(320, 180, 3)
	tables, start := segment(made, tableMark)
	bare := append(bytes.Clone(made[:start]), made[start+len(tables):]...)
	if _, err := jpeg.Decode(bytes.NewReader(bare)); err == nil {
		t.Fatal("the picture without tables can be read, so this test proves nothing")
	}
	painted(t, frame{format: MJPG, data: bare}, 320, plenty)
}

func TestRawPicturesKeepTheirColours(t *testing.T) {
	const width, height = 64, 32
	yuyv, nv12 := make([]byte, 0, width*height*2), bytes.Repeat([]byte{81}, width*height)
	for range width * height / 2 {
		yuyv = append(yuyv, 81, 90, 81, 240)
	}
	for range width * height / 4 {
		nv12 = append(nv12, 90, 240)
	}
	for _, taken := range []frame{{format: YUYV, width: width, height: height, data: yuyv}, {format: NV12, width: width, height: height, data: nv12}} {
		read, _ := painted(t, taken, 640, plenty)
		red, green, blue, _ := read.At(width/2, height/2).RGBA()
		if red>>8 < 245 || green>>8 > 10 || blue>>8 > 10 {
			t.Errorf("red in %s became %d %d %d", taken.format, red>>8, green>>8, blue>>8)
		}
	}
}

func TestABrokenPictureIsRefused(t *testing.T) {
	made := cameratest.JPEG(320, 180, 3)
	for name, taken := range map[string]frame{
		"nothing":        {format: MJPG},
		"no picture":     {format: MJPG, data: []byte("a camera")},
		"only its start": {format: MJPG, data: made[:12]},
		"half a head":    {format: MJPG, data: made[:30]},
		"too few pixels": {format: YUYV, width: 640, height: 360, data: make([]byte, 100)},
		"odd":            {format: NV12, width: 3, height: 3, data: make([]byte, 100)},
		"huge":           {format: NV12, width: 1 << 30, height: 1 << 30, data: make([]byte, 100)},
		"another format": {format: "H264", width: 4, height: 4, data: make([]byte, 100)},
	} {
		if _, err := newPainter().paint(taken, 640, plenty); !errors.Is(err, errBroken) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
