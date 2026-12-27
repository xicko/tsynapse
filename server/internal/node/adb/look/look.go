package look

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/draw"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostPixels     = 40_000_000
	pictureQuality = 80
)

var (
	pngMark = []byte("\x89PNG\r\n\x1a\n")

	errNoPicture = errors.New("the phone sent no picture of its screen")
)

func Picture(taken []byte, longestSide int) (nodelink.ADBLook, error) {
	start := bytes.Index(taken, pngMark)
	if start < 0 {
		return nodelink.ADBLook{}, errNoPicture
	}
	taken = taken[start:]
	sizes, err := png.DecodeConfig(bytes.NewReader(taken))
	if err != nil || sizes.Width < 1 || sizes.Height < 1 || sizes.Width*sizes.Height > mostPixels {
		return nodelink.ADBLook{}, errNoPicture
	}
	full, err := png.Decode(bytes.NewReader(taken))
	if err != nil {
		return nodelink.ADBLook{}, fmt.Errorf("read the picture of the screen: %w", err)
	}
	width, height := sizes.Width, sizes.Height
	if longest := max(width, height); longest > longestSide {
		width, height = max(1, width*longestSide/longest), max(1, height*longestSide/longest)
	}
	small := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.ApproxBiLinear.Scale(small, small.Bounds(), full, full.Bounds(), draw.Src, nil)
	var written bytes.Buffer
	if err := jpeg.Encode(&written, small, &jpeg.Options{Quality: pictureQuality}); err != nil {
		return nodelink.ADBLook{}, fmt.Errorf("write the picture of the screen: %w", err)
	}
	return nodelink.ADBLook{
		Picture: written.Bytes(), Width: width, Height: height, ScreenWidth: sizes.Width, ScreenHeight: sizes.Height,
	}, nil
}

func AddElements(to *nodelink.ADBLook, output []byte) error {
	read, err := readOutput(output)
	if err != nil {
		return err
	}
	windows, err := parse(read.tree)
	if err != nil {
		return err
	}
	if read.width > 0 && read.height > 0 {
		if (read.width > read.height) != (to.ScreenWidth > to.ScreenHeight) {
			read.width, read.height = read.height, read.width
		}
		to.ScreenWidth, to.ScreenHeight = read.width, read.height
	}
	addWindows(to, windows)
	return nil
}

func addWindows(to *nodelink.ADBLook, windows []node) {
	shown, keyboard := inFront(windows)
	to.Keyboard = keyboard
	seen := found{screen: area{right: to.ScreenWidth, bottom: to.ScreenHeight}}
	for index, window := range shown {
		if index == 0 {
			to.App = shorten.Line(window.Package, labelLimit)
		}
		seen.walk(window, false)
	}
	to.Elements, to.LeftOut = seen.elements, seen.leftOut
}
