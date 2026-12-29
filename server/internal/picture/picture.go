package picture

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"maps"
	"slices"

	"golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

const (
	thumbnailSide    = 320
	longestSide      = 1<<16 - 1
	thumbnailQuality = 80
	decodedLimit     = 160 << 20
	exifReach        = 128 << 10
	orientationTag   = 0x0112
	mostApart        = 12 << 8
)

var ErrTooDetailed = errors.New("the picture has too many pixels")

type format struct {
	measure func(io.Reader) (image.Config, error)
	decode  func(io.Reader) (image.Image, error)
}

var formats = map[string]format{
	"image/gif":  {measure: gif.DecodeConfig, decode: gif.Decode},
	"image/jpeg": {measure: jpeg.DecodeConfig, decode: jpeg.Decode},
	"image/png":  {measure: png.DecodeConfig, decode: png.Decode},
	"image/webp": {measure: webp.DecodeConfig, decode: webp.Decode},
}

var Types = slices.Sorted(maps.Keys(formats))

func Measure(content io.Reader, mediaType string) (image.Config, error) {
	known, found := formats[mediaType]
	if !found {
		return image.Config{}, fmt.Errorf("%q is no picture that can be drawn", mediaType)
	}
	measured, err := known.measure(content)
	if err != nil {
		return image.Config{}, fmt.Errorf("measure the picture: %w", err)
	}
	if !affordable(measured) {
		return image.Config{}, ErrTooDetailed
	}
	return measured, nil
}

func Shrink(content io.ReaderAt, size int64, mediaType string) ([]byte, error) {
	whole := func() io.Reader { return io.NewSectionReader(content, 0, size) }
	if _, err := Measure(whole(), mediaType); err != nil {
		return nil, err
	}
	if mediaType == "image/jpeg" && !isJPEGAffordable(whole()) {
		return nil, ErrTooDetailed
	}
	picture, err := formats[mediaType].decode(whole())
	if err != nil {
		return nil, fmt.Errorf("decode the picture: %w", err)
	}
	start := make([]byte, min(size, exifReach))
	if _, err := content.ReadAt(start, 0); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read how the picture is turned: %w", err)
	}
	var encoded bytes.Buffer
	small := upright(scaled(picture), orientationOf(start))
	if err := jpeg.Encode(&encoded, small, &jpeg.Options{Quality: thumbnailQuality}); err != nil {
		return nil, fmt.Errorf("encode the thumbnail: %w", err)
	}
	return encoded.Bytes(), nil
}

func LookAlike(thumbnail, other []byte) bool {
	first, err := jpeg.Decode(bytes.NewReader(thumbnail))
	if err != nil {
		return false
	}
	second, err := jpeg.Decode(bytes.NewReader(other))
	if err != nil || first.Bounds() != second.Bounds() {
		return false
	}
	bounds := first.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if areApart(first.At(x, y), second.At(x, y)) {
				return false
			}
		}
	}
	return true
}

func areApart(first, second color.Color) bool {
	red, green, blue, _ := first.RGBA()
	otherRed, otherGreen, otherBlue, _ := second.RGBA()
	return max(distance(red, otherRed), distance(green, otherGreen), distance(blue, otherBlue)) > mostApart
}

func distance(first, second uint32) uint32 {
	return max(first, second) - min(first, second)
}

func affordable(measured image.Config) bool {
	if min(measured.Width, measured.Height) < 1 || max(measured.Width, measured.Height) > longestSide {
		return false
	}
	perPixel := int64(4)
	switch measured.ColorModel {
	case color.RGBA64Model, color.NRGBA64Model, color.Gray16Model:
		perPixel = 8
	}
	return int64(measured.Width) <= decodedLimit/perPixel/int64(measured.Height)
}

func scaled(picture image.Image) *image.RGBA {
	from := picture.Bounds()
	width, height := fitted(from.Dx(), from.Dy())
	small := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(small, small.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(small, small.Bounds(), picture, from, draw.Over, nil)
	return small
}

func fitted(width, height int) (fittedWidth, fittedHeight int) {
	longest := max(width, height)
	if longest <= thumbnailSide {
		return width, height
	}
	return max(width*thumbnailSide/longest, 1), max(height*thumbnailSide/longest, 1)
}

func upright(picture *image.RGBA, orientation uint16) *image.RGBA {
	right, bottom := picture.Bounds().Dx()-1, picture.Bounds().Dy()-1
	var from func(x, y int) (int, int)
	switch orientation {
	case 2:
		from = func(x, y int) (int, int) { return right - x, y }
	case 3:
		from = func(x, y int) (int, int) { return right - x, bottom - y }
	case 4:
		from = func(x, y int) (int, int) { return x, bottom - y }
	case 5:
		from = func(x, y int) (int, int) { return y, x }
	case 6:
		from = func(x, y int) (int, int) { return y, bottom - x }
	case 7:
		from = func(x, y int) (int, int) { return right - y, bottom - x }
	case 8:
		from = func(x, y int) (int, int) { return right - y, x }
	default:
		return picture
	}
	width, height := right+1, bottom+1
	if orientation > 4 {
		width, height = height, width
	}
	turned := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			turned.SetRGBA(x, y, picture.RGBAAt(from(x, y)))
		}
	}
	return turned
}

func orientationOf(start []byte) uint16 {
	if !bytes.HasPrefix(start, []byte{0xFF, 0xD8}) {
		return 0
	}
	rest := start[2:]
	for len(rest) > 4 && rest[0] == 0xFF && rest[1] != 0xDA {
		length := 2 + int(binary.BigEndian.Uint16(rest[2:]))
		if length > len(rest) {
			return 0
		}
		if facts, found := bytes.CutPrefix(rest[4:max(length, 4)], []byte("Exif\x00\x00")); found && rest[1] == 0xE1 {
			return orientationIn(facts)
		}
		rest = rest[length:]
	}
	return 0
}

func orientationIn(facts []byte) uint16 {
	if len(facts) < 8 {
		return 0
	}
	var order binary.ByteOrder = binary.BigEndian
	if facts[0] == 'I' {
		order = binary.LittleEndian
	}
	directory := int64(order.Uint32(facts[4:]))
	if directory+2 > int64(len(facts)) {
		return 0
	}
	count := int(order.Uint16(facts[directory:]))
	entries := facts[directory+2:]
	for range count {
		if len(entries) < 12 {
			return 0
		}
		if order.Uint16(entries) == orientationTag {
			return order.Uint16(entries[8:])
		}
		entries = entries[12:]
	}
	return 0
}
