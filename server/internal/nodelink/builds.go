package nodelink

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"
)

const (
	MethodAgentReadBuild = "agent.readBuild"
	MethodADBInstall     = "adb.install"

	LargestBuild   = 500 << 20
	LongestInstall = LongestCrewCall - 30*time.Second

	buildWindow = 8
	buildPart   = 256 << 10

	UnknownInstallProblem = "UNKNOWN"
)

var (
	ErrBuildChanged = Errorf(CodeUnavailable, "the file changed while it was read. Wait until it is built, then try again")

	errBadBuild = errors.New("the build arrives in another form than announced")
)

type AgentBuildAsk struct {
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
	File      string `json:"file"`
}

type ADBInstall struct {
	Serial string `json:"serial"`
}

type ADBInstalled struct {
	Problem string `json:"problem,omitempty"`
}

type BuildPart struct {
	SizeBytes int64  `json:"sizeBytes,omitempty"`
	Data      []byte `json:"data"`
}

type BuildTaken struct {
	Parts int `json:"parts"`
}

type Build struct {
	Size int64

	ctx    context.Context
	stream *Stream
	left   int64
	rest   []byte
}

func SendBuild(ctx context.Context, stream *Stream, content io.Reader, size int64) error {
	window := NewWindow(buildWindow)
	ctx, stop := context.WithCancelCause(ctx)
	var hearing sync.WaitGroup
	defer hearing.Wait()
	defer stop(nil)
	hearing.Go(func() {
		for {
			var taken BuildTaken
			if err := stream.Receive(ctx, &taken); err != nil {
				stop(err)
				return
			}
			if !window.Release(taken.Parts) {
				stop(errBadBuild)
				return
			}
		}
	})
	buffer := make([]byte, buildPart)
	for sent := int64(0); sent < size; {
		part := BuildPart{Data: buffer[:min(int64(len(buffer)), size-sent)]}
		if sent == 0 {
			part.SizeBytes = size
		}
		switch _, err := io.ReadFull(content, part.Data); {
		case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
			return ErrBuildChanged
		case err != nil:
			return err
		}
		if window.Acquire(ctx) != nil {
			return context.Cause(ctx)
		}
		if err := stream.Send(ctx, part); err != nil {
			return errors.Join(err, context.Cause(ctx))
		}
		sent += int64(len(part.Data))
	}
	return nil
}

func ReceiveBuild(ctx context.Context, stream *Stream) (*Build, error) {
	build := &Build{ctx: ctx, stream: stream}
	first, err := build.next()
	if err != nil {
		return nil, err
	}
	if first.SizeBytes < 1 || first.SizeBytes > LargestBuild || int64(len(first.Data)) > first.SizeBytes {
		return nil, errBadBuild
	}
	build.Size, build.left, build.rest = first.SizeBytes, first.SizeBytes, first.Data
	return build, nil
}

func (b *Build) Read(into []byte) (int, error) {
	if b.left == 0 {
		return 0, io.EOF
	}
	if len(b.rest) == 0 {
		part, err := b.next()
		if errors.Is(err, ErrStreamEnded) {
			return 0, io.ErrUnexpectedEOF
		}
		if err != nil {
			return 0, err
		}
		if len(part.Data) == 0 || int64(len(part.Data)) > b.left {
			return 0, errBadBuild
		}
		b.rest = part.Data
	}
	count := copy(into, b.rest)
	b.rest = b.rest[count:]
	b.left -= int64(count)
	return count, nil
}

func (b *Build) Close() error {
	b.stream.Close()
	return nil
}

func (b *Build) next() (BuildPart, error) {
	var part BuildPart
	if err := b.stream.Receive(b.ctx, &part); err != nil {
		return part, err
	}
	_ = b.stream.Send(b.ctx, BuildTaken{Parts: 1})
	return part, nil
}
