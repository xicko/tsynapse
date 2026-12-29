package picture

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func progressiveJPEG(side, scans int) []byte {
	content := bytes.NewBufferString(beginning)
	add := func(marker byte, segment ...byte) {
		content.Write([]byte{markerStart, marker})
		content.Write(binary.BigEndian.AppendUint16(nil, uint16(len(segment)+2)))
		content.Write(segment)
	}
	oneCode := func(class, symbol byte) []byte {
		return append(append([]byte{class, 1}, make([]byte, 15)...), symbol)
	}
	add(0xDB, append([]byte{0}, bytes.Repeat([]byte{1}, 64)...)...)
	add(progressive, 8, byte(side>>8), byte(side), byte(side>>8), byte(side), 3, 1, 0x11, 0, 2, 0x11, 0, 3, 0x11, 0)
	add(0xC4, oneCode(0x00, 0)...)
	add(0xC4, oneCode(0x10, 0)...)
	blocks := ((side + 7) / 8) * ((side + 7) / 8)
	add(startOfScan, 3, 1, 0, 2, 0, 3, 0, 0, 0, 0)
	content.Write(make([]byte, (3*blocks+7)/8))
	for scan := range scans - 1 {
		add(startOfScan, 1, byte(1+scan%3), 0, 1, 63, 0)
		content.Write(make([]byte, (blocks+7)/8))
	}
	content.Write([]byte{markerStart, endOfPicture})
	return content.Bytes()
}

func TestAPictureThatCostsTooMuchIsNotDrawn(t *testing.T) {
	t.Parallel()
	encoded := func(encode func(*bytes.Buffer) error) []byte {
		t.Helper()
		var content bytes.Buffer
		if err := encode(&content); err != nil {
			t.Fatal(err)
		}
		return content.Bytes()
	}
	thin := func(height int) []byte {
		return encoded(func(to *bytes.Buffer) error {
			return png.Encode(to, image.NewPaletted(image.Rect(0, 0, 1, height), color.Palette{color.Black}))
		})
	}
	ordinary := encoded(func(to *bytes.Buffer) error {
		return jpeg.Encode(to, image.NewYCbCr(image.Rect(0, 0, 64, 64), image.YCbCrSubsampleRatio420), nil)
	})
	many := progressiveJPEG(16, mostScans+1)
	for name, test := range map[string]struct {
		mediaType string
		content   []byte
		isDrawn   bool
	}{
		"an ordinary JPEG":               {"image/jpeg", ordinary, true},
		"with a film behind it":          {"image/jpeg", append(ordinary, bytes.Repeat([]byte{markerStart, startOfScan}, 1000)...), true},
		"a JPEG in steps":                {"image/jpeg", progressiveJPEG(16, 12), true},
		"in as many steps as it may":     {"image/jpeg", progressiveJPEG(16, mostScans), true},
		"in too many steps":              {"image/jpeg", many, false},
		"with bytes between the steps":   {"image/jpeg", bytes.ReplaceAll(many, []byte{markerStart, startOfScan}, []byte{0, markerStart, 0xD3, 7, markerStart, markerStart, markerStart, startOfScan}), false},
		"in steps, with too many pixels": {"image/jpeg", progressiveJPEG(3800, 1), false},
		"as high as it may be":           {"image/png", thin(longestSide), true},
		"too high":                       {"image/png", thin(longestSide + 1), false},
	} {
		drawn, err := Shrink(bytes.NewReader(test.content), int64(len(test.content)), test.mediaType)
		if test.isDrawn && (err != nil || len(drawn) == 0) || !test.isDrawn && !errors.Is(err, ErrTooDetailed) {
			t.Errorf("%s: %d bytes, %v", name, len(drawn), err)
		}
	}
}

func FuzzScans(f *testing.F) {
	f.Add(progressiveJPEG(16, 3))
	f.Add([]byte("\xFF\xD8\xFF\xC2\x00\x02"))
	f.Add([]byte("\xFF\xD8\xFF\xC2\x00\x0B\x08\x00\x10\x00\x10\x01\x01\x00\x00"))
	f.Fuzz(func(_ *testing.T, content []byte) { isJPEGAffordable(bytes.NewReader(content)) })
}
