package screen

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	pictureTimeout = 15 * time.Second
	socketPause    = 30 * time.Millisecond
	tellTimeout    = 5 * time.Second

	readAhead     = 64 << 10
	longestWords  = 300
	mostClipboard = 1 << 20
	deviceClip    = 0
	deviceAck     = 1
	sequenceBytes = 8
)

var (
	errNoStart     = nodelink.Errorf(nodelink.CodeUnavailable, "the phone could not start to show its screen")
	errPictureEnds = nodelink.Errorf(nodelink.CodeUnavailable, "the phone stopped to show its screen")
)

type size struct {
	width  uint32
	height uint32
}

type run struct {
	quality    nodelink.ScreenQuality
	session    packet
	config     packet
	hasPicture bool
	program    net.Conn
	video      net.Conn
	control    net.Conn
	packets    *bufio.Reader
	ended      chan struct{}

	clipboards chan []byte
	answers    chan struct{}

	telling sync.Mutex
	closing sync.Once

	mutex       sync.Mutex
	wakefulness string
	words       string
}

func startRun(ctx context.Context, phone phone, quality nodelink.ScreenQuality, wakefulness string) (*run, error) {
	ctx, cancel := context.WithTimeout(ctx, pictureTimeout)
	defer cancel()
	runID := newRunID()
	started := &run{
		quality:    quality,
		ended:      make(chan struct{}),
		clipboards: make(chan []byte, 1),
		answers:    make(chan struct{}, 1),
	}
	var err error
	if started.program, err = phone.open(ctx, "exec:"+startCommand(runID, quality, wakefulness)); err != nil {
		return nil, startProblem(ctx, err)
	}
	go started.listen()
	if err := started.join(ctx, phone, runID); err != nil {
		started.close(false)
		return nil, err
	}
	go started.answer()
	return started, nil
}

func (r *run) join(ctx context.Context, phone phone, runID string) error {
	defer ownserver.CloseWith(ctx, r.program)()
	if _, err := r.program.Write(program); err != nil {
		return startProblem(ctx, err)
	}
	var err error
	if r.video, err = r.reach(ctx, phone, socketName(runID)); err != nil {
		return err
	}
	defer ownserver.CloseWith(ctx, r.video)()
	r.packets = bufio.NewReaderSize(r.video, readAhead)
	if _, err := r.packets.ReadByte(); err != nil {
		return startProblem(ctx, err)
	}
	if r.control, err = r.reach(ctx, phone, socketName(runID)); err != nil {
		return err
	}
	return startProblem(ctx, readCodec(r.packets))
}

func (r *run) reach(ctx context.Context, phone phone, service string) (net.Conn, error) {
	for {
		connection, err := phone.open(ctx, service)
		if err == nil {
			return connection, nil
		}
		if !errors.Is(err, ownserver.ErrRefused) {
			return nil, startProblem(ctx, err)
		}
		select {
		case <-ctx.Done():
			return nil, startProblem(ctx, ctx.Err())
		case <-r.ended:
			return nil, startProblem(ctx, err)
		case <-time.After(socketPause):
		}
	}
}

func startProblem(ctx context.Context, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(ctx.Err(), context.Canceled):
		return ctx.Err()
	default:
		return errors.Join(errNoStart, err)
	}
}

func (r *run) listen() {
	defer close(r.ended)
	output := bufio.NewReader(r.program)
	first, err := output.ReadString('\n')
	r.mutex.Lock()
	r.wakefulness = strings.TrimSpace(first)
	r.mutex.Unlock()
	if err != nil {
		return
	}
	words, _ := io.ReadAll(io.LimitReader(output, longestWords))
	r.mutex.Lock()
	r.words = strings.TrimSpace(string(words))
	r.mutex.Unlock()
	_, _ = io.Copy(io.Discard, output)
}

func (r *run) wasAsleep() bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return isAsleep(r.wakefulness)
}

func (r *run) next() (packet, error) {
	return readPacket(r.packets)
}

func (r *run) remember(arrived packet) {
	switch arrived.kind {
	case sessionPacket:
		r.session, r.config = arrived, packet{}
	case configPacket:
		r.config = arrived
	case keyPacket:
		r.hasPicture = true
	case deltaPacket:
	}
}

func (r *run) tell(message []byte) error {
	r.telling.Lock()
	defer r.telling.Unlock()
	if err := r.control.SetWriteDeadline(time.Now().Add(tellTimeout)); err != nil {
		return err
	}
	_, err := r.control.Write(message)
	return err
}

func (r *run) answer() {
	answers := bufio.NewReader(r.control)
	for {
		kind, err := answers.ReadByte()
		if err != nil {
			return
		}
		switch kind {
		case deviceClip:
			err = r.readClipboard(answers)
		case deviceAck:
			_, err = answers.Discard(sequenceBytes)
			offer(r.answers, struct{}{})
		default:
			_, err = io.Copy(io.Discard, answers)
		}
		if err != nil {
			return
		}
	}
}

func (r *run) readClipboard(answers io.Reader) error {
	content := make([]byte, lengthBytes)
	if _, err := io.ReadFull(answers, content); err != nil {
		return err
	}
	length := binary.BigEndian.Uint32(content)
	if length > mostClipboard {
		return errTooLarge
	}
	content = append(content, make([]byte, length)...)
	if _, err := io.ReadFull(answers, content[lengthBytes:]); err != nil {
		return err
	}
	offer(r.clipboards, content)
	return nil
}

func offer[T any](channel chan T, value T) {
	select {
	case channel <- value:
	default:
	}
}

func (r *run) close(isReplaced bool) {
	r.closing.Do(func() {
		if isReplaced {
			_ = r.program.SetWriteDeadline(time.Now().Add(tellTimeout))
			_, _ = r.program.Write([]byte(keepAwake + "\n"))
		}
		for _, connection := range []net.Conn{r.video, r.control, r.program} {
			if connection != nil {
				_ = connection.Close()
			}
		}
	})
}
