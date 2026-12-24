package screen

import (
	"encoding/binary"
	"math"
	"slices"
)

type controlKind byte

const (
	controlKey          controlKind = 0
	controlText         controlKind = 1
	controlTouch        controlKind = 2
	controlScroll       controlKind = 3
	controlBackOrWake   controlKind = 4
	controlGetClipboard controlKind = 8
	controlSetClipboard controlKind = 9
	controlDisplay      controlKind = 10
	controlRotate       controlKind = 11
	controlFreshVideo   controlKind = 17

	touchDown   = 0
	touchUp     = 1
	touchCancel = 3

	keyBytes       = 14
	textHeader     = 5
	textLimit      = 300
	touchBytes     = 32
	scrollBytes    = 21
	backBytes      = 2
	clipboardStart = 14
	clipboardLimit = 100_000
	lengthBytes    = 4

	touchPosition  = 10
	touchPressure  = 22
	scrollPosition = 1

	answerSequence = 1
)

func checkControl(message []byte) (kind controlKind, isValid bool) {
	if len(message) == 0 {
		return 0, false
	}
	kind = controlKind(message[0])
	switch kind {
	case controlKey:
		isValid = len(message) == keyBytes
	case controlText:
		isValid = len(message) > textHeader && len(message)-textHeader <= textLimit && lengthAt(message, 1) == len(message)-textHeader
	case controlTouch:
		isValid = len(message) == touchBytes
	case controlScroll:
		isValid = len(message) == scrollBytes
	case controlBackOrWake:
		isValid = len(message) == backBytes
	case controlSetClipboard:
		size := len(message) - clipboardStart
		isValid = size > 0 && size <= clipboardLimit && lengthAt(message, clipboardStart-lengthBytes) == size
	case controlRotate:
		isValid = len(message) == 1
	default:
	}
	return kind, isValid
}

func lengthAt(message []byte, start int) int {
	length := binary.BigEndian.Uint32(message[start:])
	if length > math.MaxInt32 {
		return -1
	}
	return int(length)
}

func fingerOf(touch []byte) (pointer uint64, action byte) {
	return binary.BigEndian.Uint64(touch[2:]), touch[1]
}

func lifted(touch []byte) []byte {
	message := slices.Clone(touch)
	message[1] = touchUp
	binary.BigEndian.PutUint16(message[touchPressure:], 0)
	binary.BigEndian.PutUint32(message[touchPressure+6:], 0)
	return message
}

func positionIn(kind controlKind) int {
	switch kind {
	case controlTouch:
		return touchPosition
	case controlScroll:
		return scrollPosition
	default:
		return 0
	}
}

func fitTo(shown size, message []byte, position int) []byte {
	x, y := binary.BigEndian.Uint32(message[position:]), binary.BigEndian.Uint32(message[position+4:])
	width, height := uint32(binary.BigEndian.Uint16(message[position+8:])), uint32(binary.BigEndian.Uint16(message[position+10:]))
	isTurned := (width > height) != (shown.width > shown.height)
	if width == 0 || height == 0 || isTurned || (width == shown.width && height == shown.height) || shown.width > math.MaxUint16 || shown.height > math.MaxUint16 {
		return message
	}
	fitted := slices.Clone(message)
	binary.BigEndian.PutUint32(fitted[position:], scaled(x, width, shown.width))
	binary.BigEndian.PutUint32(fitted[position+4:], scaled(y, height, shown.height))
	binary.BigEndian.PutUint16(fitted[position+8:], uint16(shown.width))
	binary.BigEndian.PutUint16(fitted[position+10:], uint16(shown.height))
	return fitted
}

func scaled(value, from, to uint32) uint32 {
	return min(value, from-1) * to / from
}

func isPaste(message []byte) bool {
	return message[1+sequenceBytes] != 0
}

func withoutAnswer(paste []byte) []byte {
	message := slices.Clone(paste)
	clear(message[1 : 1+sequenceBytes])
	return message
}

func freshVideo() []byte {
	return []byte{byte(controlFreshVideo)}
}

func askForClipboard() []byte {
	return []byte{byte(controlGetClipboard), 0}
}

func displayPower(isOn bool) []byte {
	message := []byte{byte(controlDisplay), 0}
	if isOn {
		message[1] = 1
	}
	return message
}

func putBack(clipboard []byte) []byte {
	message := make([]byte, clipboardStart-lengthBytes, clipboardStart-lengthBytes+len(clipboard))
	message[0], message[sequenceBytes] = byte(controlSetClipboard), answerSequence
	return append(message, clipboard...)
}
