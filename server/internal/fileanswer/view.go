package fileanswer

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/filename"
)

const (
	NoView      = ""
	RunsNothing = "default-src 'none'; sandbox"

	lookedAt     = 512
	askAgain     = "private, no-cache"
	binaryType   = "application/octet-stream"
	portableType = "application/pdf"
)

var (
	stillPictures = []string{"avif", "avis"}
	phonePictures = []string{"heic", "heix", "heim", "heis", "hevc", "mif1", "msf1"}
	soundsOnly    = []string{"M4A ", "M4B ", "M4P "}
)

func ToSave(name string) http.Header {
	return http.Header{
		"Content-Disposition": {filename.Disposition("attachment", name)},
		"Content-Type":        {binaryType},
	}
}

func ToShow(name, viewType string) http.Header {
	header := http.Header{
		"Cache-Control":       {askAgain},
		"Content-Disposition": {filename.Disposition("inline", name)},
		"Content-Type":        {viewType},
		"Referrer-Policy":     {"no-referrer"},
	}
	if viewType != portableType {
		header.Set("Content-Security-Policy", RunsNothing)
	}
	return header
}

func ViewType(name string, content io.ReaderAt) (string, error) {
	start := make([]byte, lookedAt)
	read, err := content.ReadAt(start, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return NoView, fmt.Errorf("look at the start of the content: %w", err)
	}
	return typeOf(name, start[:read]), nil
}

func typeOf(name string, start []byte) string {
	if brand, found := brandOf(start); found {
		return typeOfBrand(brand)
	}
	ending := strings.ToLower(path.Ext(name))
	switch {
	case bytes.HasPrefix(start, []byte("fLaC")):
		return "audio/flac"
	case beginsFrame(start) && ending == ".mp3":
		return "audio/mpeg"
	case beginsFrame(start) && ending == ".aac":
		return "audio/aac"
	}
	switch detected := http.DetectContentType(start); {
	case detected == "application/ogg" && ending == ".ogv":
		return "video/ogg"
	case detected == "application/ogg":
		return "audio/ogg"
	case detected == "video/webm" && bytes.Contains(start, []byte("matroska")):
		return "video/x-matroska"
	case strings.HasPrefix(detected, "text/"):
		_, charset, _ := strings.Cut(detected, ";")
		return "text/plain;" + charset
	case detected == portableType, strings.HasPrefix(detected, "image/"),
		strings.HasPrefix(detected, "audio/"), strings.HasPrefix(detected, "video/"):
		return detected
	default:
		return NoView
	}
}

func brandOf(start []byte) (string, bool) {
	if len(start) < 12 || string(start[4:8]) != "ftyp" {
		return "", false
	}
	return string(start[8:12]), true
}

func typeOfBrand(brand string) string {
	switch {
	case slices.Contains(stillPictures, brand):
		return "image/avif"
	case slices.Contains(phonePictures, brand):
		return "image/heic"
	case slices.Contains(soundsOnly, brand):
		return "audio/mp4"
	case brand == "qt  ":
		return "video/quicktime"
	default:
		return "video/mp4"
	}
}

func beginsFrame(start []byte) bool {
	return len(start) > 1 && start[0] == 0xFF && start[1]&0xE0 == 0xE0
}
