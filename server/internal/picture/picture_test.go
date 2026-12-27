package picture

import (
	"image"
	"image/color"
	"testing"
)

func TestEveryOrientation(t *testing.T) {
	t.Parallel()
	red := color.RGBA{R: 255, A: 255}
	corners := image.NewRGBA(image.Rect(0, 0, 3, 2))
	corners.SetRGBA(0, 0, red)
	for orientation, want := range map[uint16]image.Point{
		0: {X: 0, Y: 0}, 1: {X: 0, Y: 0}, 2: {X: 2, Y: 0}, 3: {X: 2, Y: 1}, 4: {X: 0, Y: 1},
		5: {X: 0, Y: 0}, 6: {X: 1, Y: 0}, 7: {X: 1, Y: 2}, 8: {X: 0, Y: 2}, 9: {X: 0, Y: 0},
	} {
		if got := upright(corners, orientation).RGBAAt(want.X, want.Y); got != red {
			t.Errorf("with the orientation %d the first corner is not at %v", orientation, want)
		}
	}
}

func FuzzOrientation(f *testing.F) {
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x1EExif\x00\x00MM\x00\x2A\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\xFF\xDA"))
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x00"))
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x10Exif\x00\x00II\x2A\x00\xFF\xFF\xFF\xFF"))
	f.Fuzz(func(_ *testing.T, start []byte) { orientationOf(start) })
}
