package picture

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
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

func pageWith(word string) *image.RGBA {
	page := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	draw.Draw(page, page.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(page, image.Rect(0, 0, 400, 1080), image.NewUniform(color.RGBA{R: 40, G: 60, B: 90, A: 255}), image.Point{}, draw.Src)
	pen := font.Drawer{Dst: page, Src: image.Black, Face: basicfont.Face7x13}
	for line := range 40 {
		pen.Dot = fixed.P(440, 40+line*24)
		pen.DrawString("What stands on this page is the same each time, except for one ")
		if line == 20 {
			pen.DrawString(word)
		}
	}
	return page
}

func TestOnlyAnotherEncodingLooksAlike(t *testing.T) {
	t.Parallel()
	small := func(mediaType string, encode func(*bytes.Buffer) error) []byte {
		t.Helper()
		var encoded bytes.Buffer
		if err := encode(&encoded); err != nil {
			t.Fatal(err)
		}
		thumbnail, err := Shrink(bytes.NewReader(encoded.Bytes()), int64(encoded.Len()), mediaType)
		if err != nil {
			t.Fatal(err)
		}
		return thumbnail
	}
	asPNG := func(page image.Image) []byte {
		return small("image/png", func(to *bytes.Buffer) error { return png.Encode(to, page) })
	}
	asJPEG := func(page image.Image) []byte {
		return small("image/jpeg", func(to *bytes.Buffer) error { return jpeg.Encode(to, page, &jpeg.Options{Quality: 75}) })
	}
	page := pageWith("word")
	copied := asPNG(page)
	if !LookAlike(copied, asPNG(page)) || !LookAlike(copied, asJPEG(page)) {
		t.Error("the same page in another encoding is taken for a new one")
	}
	if LookAlike(copied, asPNG(pageWith("ward"))) {
		t.Error("a page with another letter is taken for the same one")
	}
	if LookAlike(copied, asPNG(page.SubImage(image.Rect(0, 0, 1080, 1080)))) || LookAlike(copied, nil) {
		t.Error("a picture of another size is taken for the same one")
	}
}

func FuzzOrientation(f *testing.F) {
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x1EExif\x00\x00MM\x00\x2A\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\xFF\xDA"))
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x00"))
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x10Exif\x00\x00II\x2A\x00\xFF\xFF\xFF\xFF"))
	f.Fuzz(func(_ *testing.T, start []byte) { orientationOf(start) })
}
