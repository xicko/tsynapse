package screen

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	headerBytes = 12
	codecBytes  = 4
	codecH264   = "h264"

	sessionFlag = 1 << 31
	configFlag  = 1 << 30
	keyFlag     = 1 << 29
)

var (
	errNoPicture = errors.New("the phone could not start its video encoder")
	errTooLarge  = errors.New("the phone sent a picture that is too large")
)

type packetKind int

const (
	sessionPacket packetKind = iota
	configPacket
	keyPacket
	deltaPacket
)

type packet struct {
	kind packetKind
	data []byte
}

func (p packet) size() size {
	return size{width: binary.BigEndian.Uint32(p.data[4:]), height: binary.BigEndian.Uint32(p.data[8:])}
}

func readCodec(video io.Reader) error {
	var codec [codecBytes]byte
	if _, err := io.ReadFull(video, codec[:]); err != nil {
		return err
	}
	if string(codec[:]) != codecH264 {
		return errNoPicture
	}
	return nil
}

func readPacket(video io.Reader) (packet, error) {
	var header [headerBytes]byte
	if _, err := io.ReadFull(video, header[:]); err != nil {
		return packet{}, err
	}
	kind := kindOf(binary.BigEndian.Uint32(header[:]))
	if kind == sessionPacket {
		return packet{kind: kind, data: header[:]}, nil
	}
	size := binary.BigEndian.Uint32(header[headerBytes-4:])
	if size > nodelink.ScreenPacketLimit {
		return packet{}, fmt.Errorf("%w: %d bytes", errTooLarge, size)
	}
	data := make([]byte, headerBytes+int(size))
	copy(data, header[:])
	if _, err := io.ReadFull(video, data[headerBytes:]); err != nil {
		return packet{}, err
	}
	return packet{kind: kind, data: data}, nil
}

func kindOf(flags uint32) packetKind {
	switch {
	case flags&sessionFlag != 0:
		return sessionPacket
	case flags&configFlag != 0:
		return configPacket
	case flags&keyFlag != 0:
		return keyPacket
	default:
		return deltaPacket
	}
}
