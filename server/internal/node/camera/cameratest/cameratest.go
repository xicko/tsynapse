package cameratest

import (
	"bytes"
	"image"
	"image/jpeg"
)

const (
	barWidth   = 24
	brightest  = 235
	colourless = 128
)

var (
	greys = []uint8{40, 60, 80, 100, 120, 140, 160, 180}
	blues = []uint8{90, 110, 130, 150, 170}
)

func Draw(width, height, step int) image.Image {
	drawn := image.NewYCbCr(image.Rect(0, 0, width, height), image.YCbCrSubsampleRatio420)
	at := step * 4 % width
	for y := range height {
		for x := range width {
			drawn.Y[drawn.YOffset(x, y)] = greys[x*len(greys)/width]
			if x >= at && x < at+barWidth {
				drawn.Y[drawn.YOffset(x, y)] = brightest
			}
		}
	}
	for at := range drawn.Cb {
		drawn.Cb[at], drawn.Cr[at] = blues[at*len(blues)/len(drawn.Cb)], colourless
	}
	return drawn
}

func JPEG(width, height, step int) []byte {
	var written bytes.Buffer
	_ = jpeg.Encode(&written, Draw(width, height, step), nil)
	return written.Bytes()
}
