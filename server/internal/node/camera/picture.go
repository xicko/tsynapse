package camera

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"sync"

	"golang.org/x/image/draw"
)

const (
	longestPictureSide = 8192

	firstQuality  = 75
	leastQuality  = 35
	mostQuality   = 85
	qualityFalls  = 10
	qualityClimbs = 5

	darkest       = 16
	lumaRange     = 219
	chromaRange   = 224
	colourless    = 128
	brightest     = 255
	tableMark     = 0xc4
	pictureStarts = 0xd8
	scanMark      = 0xda
	markStarts    = 0xff
	markLength    = 2
	lengthLength  = 2
)

const (
	MJPG format = "MJPG"
	YUYV format = "YUYV"
	NV12 format = "NV12"
)

var (
	errBroken = errors.New("the camera gave a broken picture")

	fullLuma, fullChroma = fullRange(darkest, lumaRange, 0), fullRange(colourless, chromaRange, colourless)
	usualTables          = sync.OnceValue(findTables)
)

type format string

type frame struct {
	format        format
	width, height int
	data          []byte
	isKept        bool
}

type painter struct {
	quality int
}

func newPainter() *painter {
	return &painter{quality: firstQuality}
}

func (p *painter) paint(taken frame, longestSide, mostBytes int) ([]byte, error) {
	if taken.format == MJPG {
		whole, size, err := wholeJPEG(taken.data)
		if err != nil {
			return nil, err
		}
		if max(size.Width, size.Height) <= longestSide && len(whole) <= mostBytes {
			return whole, nil
		}
		taken.data = whole
	}
	full, err := taken.read()
	if err != nil {
		return nil, err
	}
	return p.write(scaled(full, longestSide), mostBytes)
}

func (p *painter) write(picture image.Image, mostBytes int) ([]byte, error) {
	for {
		var written bytes.Buffer
		if err := jpeg.Encode(&written, picture, &jpeg.Options{Quality: p.quality}); err != nil {
			return nil, fmt.Errorf("write a picture of the camera: %w", err)
		}
		switch {
		case written.Len() > mostBytes && p.quality > leastQuality:
			p.quality = max(p.quality-qualityFalls, leastQuality)
			continue
		case written.Len() < mostBytes/2:
			p.quality = min(p.quality+qualityClimbs, mostQuality)
		}
		return written.Bytes(), nil
	}
}

func scaled(full image.Image, longestSide int) image.Image {
	width, height := full.Bounds().Dx(), full.Bounds().Dy()
	longest := max(width, height)
	if longest <= longestSide {
		return full
	}
	small := image.NewRGBA(image.Rect(0, 0, max(1, width*longestSide/longest), max(1, height*longestSide/longest)))
	draw.ApproxBiLinear.Scale(small, small.Bounds(), full, full.Bounds(), draw.Src, nil)
	return small
}

func (f frame) read() (image.Image, error) {
	if f.format == MJPG {
		read, err := jpeg.Decode(bytes.NewReader(f.data))
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errBroken, err)
		}
		return read, nil
	}
	if f.width < 2 || f.height < 2 || f.width%2 != 0 || f.height%2 != 0 || max(f.width, f.height) > longestPictureSide {
		return nil, errBroken
	}
	switch f.format {
	case YUYV:
		return f.readYUYV()
	case NV12:
		return f.readNV12()
	default:
		return nil, errBroken
	}
}

func (f frame) readYUYV() (image.Image, error) {
	if len(f.data) < f.width*f.height*2 {
		return nil, errBroken
	}
	read := image.NewYCbCr(image.Rect(0, 0, f.width, f.height), image.YCbCrSubsampleRatio422)
	for at := range f.width * f.height / 2 {
		pair := f.data[at*4 : at*4+4]
		read.Y[at*2], read.Y[at*2+1] = fullLuma[pair[0]], fullLuma[pair[2]]
		read.Cb[at], read.Cr[at] = fullChroma[pair[1]], fullChroma[pair[3]]
	}
	return read, nil
}

func (f frame) readNV12() (image.Image, error) {
	pixels := f.width * f.height
	if len(f.data) < pixels*3/2 {
		return nil, errBroken
	}
	read := image.NewYCbCr(image.Rect(0, 0, f.width, f.height), image.YCbCrSubsampleRatio420)
	for at, luma := range f.data[:pixels] {
		read.Y[at] = fullLuma[luma]
	}
	for at := range pixels / 4 {
		pair := f.data[pixels+at*2 : pixels+at*2+2]
		read.Cb[at], read.Cr[at] = fullChroma[pair[0]], fullChroma[pair[1]]
	}
	return read, nil
}

func fullRange(middle, spread, becomes int) (table [256]uint8) {
	for value := range table {
		table[value] = uint8(min(max((value-middle)*brightest/spread+becomes, 0), brightest))
	}
	return table
}

func wholeJPEG(data []byte) ([]byte, image.Config, error) {
	size, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, image.Config{}, fmt.Errorf("%w: %w", errBroken, err)
	}
	if size.Width < 1 || size.Height < 1 || max(size.Width, size.Height) > longestPictureSide {
		return nil, image.Config{}, errBroken
	}
	if tables, _ := segment(data, tableMark); tables != nil {
		return data, size, nil
	}
	_, scan := segment(data, scanMark)
	if scan < 0 {
		return nil, image.Config{}, errBroken
	}
	whole := make([]byte, 0, len(data)+len(usualTables()))
	return append(append(append(whole, data[:scan]...), usualTables()...), data[scan:]...), size, nil
}

func segment(data []byte, wanted byte) (content []byte, at int) {
	if len(data) < markLength || data[0] != markStarts || data[1] != pictureStarts {
		return nil, -1
	}
	for at = markLength; at+markLength+lengthLength <= len(data) && data[at] == markStarts; {
		length := markLength + int(data[at+2])<<8 + int(data[at+3])
		if data[at+1] == wanted {
			return data[at:min(at+length, len(data))], at
		}
		if data[at+1] == scanMark || length < markLength+lengthLength {
			break
		}
		at += length
	}
	return nil, -1
}

func findTables() []byte {
	var smallest bytes.Buffer
	_ = jpeg.Encode(&smallest, image.NewYCbCr(image.Rect(0, 0, 1, 1), image.YCbCrSubsampleRatio420), nil)
	tables, _ := segment(smallest.Bytes(), tableMark)
	return tables
}
