package picture

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
)

const (
	mostScans        = 100
	coefficientBytes = 4

	markerStart  = 0xFF
	stuffed      = 0x00
	progressive  = 0xC2
	firstRestart = 0xD0
	lastRestart  = 0xD7
	endOfPicture = 0xD9
	startOfScan  = 0xDA
	beginning    = "\xFF\xD8"
)

func isJPEGAffordable(content io.Reader) bool {
	source := bufio.NewReader(content)
	if _, err := source.Discard(len(beginning)); err != nil {
		return true
	}
	for scans := 0; ; {
		marker, err := nextMarker(source)
		if err != nil || marker == endOfPicture {
			return true
		}
		size, err := segmentSize(source)
		if err != nil {
			return true
		}
		switch marker {
		case startOfScan:
			if scans++; scans > mostScans {
				return false
			}
		case progressive:
			frame, err := source.Peek(min(size, source.Size()))
			if err != nil {
				return true
			}
			if coefficientsIn(frame) > decodedLimit/coefficientBytes {
				return false
			}
		}
		if _, err := source.Discard(size); err != nil {
			return true
		}
	}
}

func nextMarker(source *bufio.Reader) (byte, error) {
	for {
		if _, err := source.ReadSlice(markerStart); err != nil {
			if errors.Is(err, bufio.ErrBufferFull) {
				continue
			}
			return 0, err
		}
		marker := byte(markerStart)
		for marker == markerStart {
			var err error
			if marker, err = source.ReadByte(); err != nil {
				return 0, err
			}
		}
		if marker != stuffed && (marker < firstRestart || marker > lastRestart) {
			return marker, nil
		}
	}
}

func segmentSize(source *bufio.Reader) (int, error) {
	var length [2]byte
	if _, err := io.ReadFull(source, length[:]); err != nil {
		return 0, err
	}
	return max(int(binary.BigEndian.Uint16(length[:]))-len(length), 0), nil
}

func coefficientsIn(frame []byte) int64 {
	const beforeParts, partLength = 6, 3
	if len(frame) < beforeParts {
		return 0
	}
	height, width := int64(binary.BigEndian.Uint16(frame[1:])), int64(binary.BigEndian.Uint16(frame[3:]))
	var across, down, samples int64 = 1, 1, 0
	for parts := frame[beforeParts:]; len(parts) >= partLength; parts = parts[partLength:] {
		horizontal, vertical := int64(parts[1]>>4), int64(parts[1]&0x0F)
		across, down, samples = max(across, horizontal), max(down, vertical), samples+horizontal*vertical
	}
	return width * height * samples / (across * down)
}
