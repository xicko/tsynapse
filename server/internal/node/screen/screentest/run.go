//go:build unix

package screentest

import (
	"bufio"
	"encoding/binary"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	configFlag = 1 << 62
	keyFlag    = 1 << 61
)

type Run struct {
	Command string
	Jar     []byte

	t       *testing.T
	running chan struct{}
	joined  chan struct{}
	ended   chan struct{}
	told    chan []byte
	last    string

	mutex   sync.Mutex
	video   net.Conn
	control net.Conn
}

func newRun(t *testing.T, command string) *Run {
	return &Run{
		Command: command,
		t:       t,
		running: make(chan struct{}),
		joined:  make(chan struct{}),
		ended:   make(chan struct{}),
		told:    make(chan []byte, 1024),
	}
}

func (r *Run) isRunning() bool {
	select {
	case <-r.running:
		return true
	default:
		return false
	}
}

func (r *Run) join(connection net.Conn) {
	r.mutex.Lock()
	isVideo := r.video == nil
	if isVideo {
		r.video = connection
		_, _ = connection.Write([]byte{0})
	} else {
		r.control = connection
		_, _ = io.WriteString(r.video, "h264")
		close(r.joined)
	}
	r.mutex.Unlock()
	if isVideo {
		until.Received(r.t, r.ended)
		return
	}
	messages := bufio.NewReader(connection)
	for {
		message, err := readControl(messages)
		if err != nil {
			return
		}
		r.told <- message
	}
}

func readControl(messages *bufio.Reader) ([]byte, error) {
	kind, err := messages.Peek(1)
	if err != nil {
		return nil, err
	}
	length := 1
	switch kind[0] {
	case 0:
		length = 14
	case 1:
		head, err := messages.Peek(5)
		if err != nil {
			return nil, err
		}
		length = 5 + int(binary.BigEndian.Uint32(head[1:]))
	case 2:
		length = 32
	case 3:
		length = 21
	case 4, 8, 10:
		length = 2
	case 9:
		head, err := messages.Peek(14)
		if err != nil {
			return nil, err
		}
		length = 14 + int(binary.BigEndian.Uint32(head[10:]))
	}
	message := make([]byte, length)
	_, err = io.ReadFull(messages, message)
	return message, err
}

func (r *Run) Told() []byte {
	r.t.Helper()
	select {
	case message := <-r.told:
		return message
	case <-time.After(patience):
		r.t.Fatal("the phone was told nothing")
		return nil
	}
}

func (r *Run) HearsNothing() bool {
	select {
	case <-r.told:
		return false
	case <-time.After(200 * time.Millisecond):
		return true
	}
}

func (r *Run) Answer(message []byte) {
	r.t.Helper()
	until.Received(r.t, r.joined)
	if _, err := r.control.Write(message); err != nil {
		r.t.Error(err)
	}
}

func (r *Run) Resize(width, height uint32) []byte {
	session := make([]byte, 12)
	session[0] = 0x80
	binary.BigEndian.PutUint32(session[4:], width)
	binary.BigEndian.PutUint32(session[8:], height)
	return r.Send(session)
}

func (r *Run) Config() []byte {
	return r.media(configFlag, 6)
}

func (r *Run) Key(size uint32) []byte {
	return r.media(keyFlag|1000, size)
}

func (r *Run) Picture(size uint32) []byte {
	return r.media(2000, size)
}

func (r *Run) media(flags uint64, size uint32) []byte {
	packet := binary.BigEndian.AppendUint64(nil, flags)
	packet = binary.BigEndian.AppendUint32(packet, size)
	return r.Send(append(packet, make([]byte, size)...))
}

func (r *Run) Send(packet []byte) []byte {
	r.t.Helper()
	until.Received(r.t, r.joined)
	if _, err := r.video.Write(packet); err != nil {
		r.t.Error(err)
	}
	return packet
}

func (r *Run) Leave() {
	until.Received(r.t, r.joined)
	_ = r.video.Close()
}

func (r *Run) LastWord() string {
	r.t.Helper()
	select {
	case <-r.ended:
		return r.last
	case <-time.After(patience):
		r.t.Fatal("the screen is still shown on the phone")
		return ""
	}
}

func (r *Run) IsShown() bool {
	select {
	case <-r.ended:
		return false
	default:
		return true
	}
}
