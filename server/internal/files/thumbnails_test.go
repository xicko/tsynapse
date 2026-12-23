package files

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

var (
	red  = color.RGBA{R: 255, A: 255}
	blue = color.RGBA{B: 255, A: 255}
)

func leftRedRightBlue(width, height int) *image.RGBA {
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			if x < width/2 {
				picture.SetRGBA(x, y, red)
			} else {
				picture.SetRGBA(x, y, blue)
			}
		}
	}
	return picture
}

func asPNG(t *testing.T, picture image.Image) []byte {
	t.Helper()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func asJPEG(t *testing.T, picture image.Image) []byte {
	t.Helper()
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, picture, nil); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func turned(photo []byte, orientation byte) []byte {
	facts := append([]byte("Exif\x00\x00MM\x00\x2A\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00"), orientation, 0, 0)
	marked := []byte{0xFF, 0xD8, 0xFF, 0xE1}
	marked = binary.BigEndian.AppendUint16(marked, uint16(len(facts)+2))
	return append(append(marked, facts...), photo[2:]...)
}

func claiming(width, height uint32) []byte {
	header := binary.BigEndian.AppendUint32([]byte("IHDR"), width)
	header = append(binary.BigEndian.AppendUint32(header, height), 8, 6, 0, 0, 0)
	file := append([]byte("\x89PNG\r\n\x1a\n"), 0, 0, 0, 13)
	return binary.BigEndian.AppendUint32(append(file, header...), crc32.ChecksumIEEE(header))
}

func isMostly(shown color.Color, want color.RGBA) bool {
	r, _, b, _ := shown.RGBA()
	return (r > b) == (want.R > want.B)
}

func (h *harness) thumbnail(file File) image.Image {
	h.t.Helper()
	got := h.get("/files/" + file.ID + "/thumbnail")
	h.want(got, http.StatusOK)
	if got.header.Get("Content-Type") != "image/jpeg" || got.header.Get("X-Content-Type-Options") != "nosniff" {
		h.t.Fatalf("a thumbnail came with %v", got.header)
	}
	picture, err := jpeg.Decode(bytes.NewReader(got.body))
	if err != nil {
		h.t.Fatal(err)
	}
	return picture
}

func TestThumbnailsOfPictures(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	wide := leftRedRightBlue(800, 400)
	paletted := image.NewPaletted(image.Rect(0, 0, 40, 20), color.Palette{red, blue})
	var moving bytes.Buffer
	if err := gif.Encode(&moving, paletted, nil); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		content []byte
		size    image.Point
		first   color.RGBA
	}{
		"a PNG":                      {content: asPNG(t, wide), size: image.Pt(320, 160), first: red},
		"a JPEG":                     {content: asJPEG(t, wide), size: image.Pt(320, 160), first: red},
		"a small GIF":                {content: moving.Bytes(), size: image.Pt(40, 20), first: red},
		"a very wide picture":        {content: asPNG(t, leftRedRightBlue(1000, 1)), size: image.Pt(320, 1), first: red},
		"a photo held upside down":   {content: turned(asJPEG(t, wide), 3), size: image.Pt(320, 160), first: blue},
		"a photo held upright":       {content: turned(asJPEG(t, wide), 6), size: image.Pt(160, 320), first: red},
		"a photo held the other way": {content: turned(asJPEG(t, wide), 8), size: image.Pt(160, 320), first: blue},
	}
	for name, testCase := range cases {
		file := h.store("photo", testCase.content)
		if !file.HasThumbnail {
			t.Errorf("%s has no thumbnail", name)
			continue
		}
		for range 2 {
			picture := h.thumbnail(file)
			if got := picture.Bounds().Size(); got != testCase.size {
				t.Errorf("%s is %v, want %v", name, got, testCase.size)
			}
			if first := picture.At(0, 0); !isMostly(first, testCase.first) {
				t.Errorf("%s begins with %v, want %v", name, first, testCase.first)
			}
		}
	}
}

func TestEveryOrientation(t *testing.T) {
	t.Parallel()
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
	f.Add(turned([]byte{0xFF, 0xD8, 0xFF, 0xDA}, 6))
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x00"))
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x10Exif\x00\x00II\x2A\x00\xFF\xFF\xFF\xFF"))
	f.Fuzz(func(_ *testing.T, start []byte) { orientationOf(start) })
}

func TestPicturesWithoutAThumbnail(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for name, content := range map[string][]byte{
		"a picture that claims to be huge": claiming(100_000, 100_000),
		"a picture that is cut short":      asPNG(t, leftRedRightBlue(80, 80))[:60],
	} {
		file := h.store("photo.png", content)
		if !file.HasThumbnail {
			t.Errorf("%s was refused before anyone looked", name)
		}
		h.want(h.get("/files/"+file.ID+"/thumbnail"), http.StatusNotFound)
		if h.file(file.ID).HasThumbnail {
			t.Errorf("%s still promises a thumbnail", name)
		}
	}
	text := h.store("a.txt", []byte("text"))
	if text.HasThumbnail || text.ViewType != "text/plain; charset=utf-8" {
		t.Errorf("a text is %+v", text)
	}
	h.want(h.get("/files/"+text.ID+"/thumbnail"), http.StatusNotFound)
}

func TestTheSenderAddsAThumbnail(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const film = "\x00\x00\x00\x18ftypisom"
	upload := h.create(map[string]any{"name": "a.mp4", "sizeBytes": len(film)})
	put := func(content []byte) answer {
		return h.call(http.MethodPut, "/files/"+upload.ID+"/thumbnail", map[string]string{"Content-Type": "image/jpeg"}, bytes.NewReader(content))
	}
	small := asJPEG(t, leftRedRightBlue(320, 180))
	h.want(put([]byte("<script>")), http.StatusUnprocessableEntity)
	h.want(put(small[:len(small)/2]), http.StatusUnprocessableEntity)
	h.want(put(asJPEG(t, leftRedRightBlue(513, 10))), http.StatusUnprocessableEntity)
	h.want(put(make([]byte, thumbnailLimit+1)), http.StatusRequestEntityTooLarge)
	h.callAs("nOTHER")
	h.want(put(small), http.StatusForbidden)
	h.callAs(coretest.Caller.DeviceID)
	h.want(put(small), http.StatusNoContent)
	h.wantAppended(h.append(upload.ID, 0, []byte(film)), int64(len(film)), "complete")
	file := h.file(upload.ID)
	if !file.HasThumbnail || file.ViewType != "video/mp4" {
		t.Errorf("the video is %+v", file)
	}
	if got := h.thumbnail(file).Bounds().Size(); got != image.Pt(320, 180) {
		t.Errorf("the thumbnail is %v", got)
	}
	h.want(h.remove("/files/"+file.ID), http.StatusNoContent)
	h.want(h.get("/files/"+file.ID+"/thumbnail"), http.StatusNotFound)
	h.want(put(small), http.StatusNotFound)
}

func TestOlderFilesGetAViewType(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	picture := h.store("a.png", asPNG(t, leftRedRightBlue(8, 8)))
	archive := h.store("a.zip", []byte("PK\x03\x04"))
	empty := h.store("empty", nil)
	if _, err := h.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE files SET view_type = NULL"); err != nil {
		t.Fatal(err)
	}
	if h.file(picture.ID).ViewType != "" {
		t.Fatal("the file was not made older")
	}
	if err := h.service.reconcile(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := h.file(picture.ID); got.ViewType != "image/png" || !got.HasThumbnail {
		t.Errorf("an older picture is %+v", got)
	}
	for _, file := range []File{archive, empty} {
		if got := h.file(file.ID); got.ViewType != "" || got.HasThumbnail {
			t.Errorf("another older file is %+v", got)
		}
	}
}
