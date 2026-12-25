package nodelink

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func sending(content io.Reader, size int64) map[string]Handler {
	return map[string]Handler{MethodAgentReadBuild: func(ctx context.Context, _ json.RawMessage, stream *Stream) (any, error) {
		return nil, SendBuild(ctx, stream, content, size)
	}}
}

func TestABuildCrossesTwoLinks(t *testing.T) {
	t.Parallel()
	want := bytes.Repeat([]byte("0123456789abcdef"), 3*buildWindow*buildPart/16+1)
	from, _ := connect(t, nil, sending(bytes.NewReader(want), int64(len(want))))
	var got []byte
	to, _ := connect(t, nil, map[string]Handler{MethodADBInstall: func(ctx context.Context, _ json.RawMessage, stream *Stream) (any, error) {
		build, err := ReceiveBuild(ctx, stream)
		if err != nil {
			return nil, err
		}
		got, err = io.ReadAll(build)
		return ADBInstalled{Problem: "INSTALL_FAILED_OLDER_SDK"}, err
	}})
	source, err := from.Open(t.Context(), MethodAgentReadBuild, nil)
	if err != nil {
		t.Fatal(err)
	}
	build, err := ReceiveBuild(t.Context(), source)
	if err != nil || build.Size != int64(len(want)) {
		t.Fatalf("ReceiveBuild() = %+v, %v", build, err)
	}
	target, err := to.Open(t.Context(), MethodADBInstall, nil)
	if err != nil {
		t.Fatal(err)
	}
	var installed ADBInstalled
	if err := errors.Join(SendBuild(t.Context(), target, build, build.Size), target.Result(t.Context(), &installed)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) || installed.Problem != "INSTALL_FAILED_OLDER_SDK" {
		t.Fatalf("%d of %d bytes arrived, answered %+v", len(got), len(want), installed)
	}
}

func TestABuildThatDoesNotArriveWholeIsAnError(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		content io.Reader
		size    int64
		want    string
	}{
		"it became shorter":  {strings.NewReader("short"), 2 * buildPart, "changed while it was read"},
		"it cannot be read":  {iotest.ErrReader(Errorf(CodeInternal, "the disk is gone")), 5, "the disk is gone"},
		"it is empty":        {strings.NewReader(""), 0, ErrStreamEnded.Error()},
		"it is far too big":  {iotest.OneByteReader(neverEnds{}), LargestBuild + 1, errBadBuild.Error()},
		"it breaks off late": {io.MultiReader(io.LimitReader(neverEnds{}, 3*buildPart), iotest.ErrReader(Errorf(CodeInternal, "the disk is gone"))), 20 * buildPart, "the disk is gone"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			from, _ := connect(t, nil, sending(test.content, test.size))
			source, err := from.Open(t.Context(), MethodAgentReadBuild, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer source.Close()
			build, err := ReceiveBuild(t.Context(), source)
			if err == nil {
				_, err = io.Copy(io.Discard, build)
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("the build ended with %v, want %q", err, test.want)
			}
		})
	}
}

func TestABuildStopsWithItsReceiver(t *testing.T) {
	t.Parallel()
	refusal := Errorf(CodeUnavailable, "the phone is gone")
	to, _ := connect(t, nil, map[string]Handler{MethodADBInstall: func(ctx context.Context, _ json.RawMessage, stream *Stream) (any, error) {
		if _, err := ReceiveBuild(ctx, stream); err != nil {
			return nil, err
		}
		return nil, refusal
	}})
	target, err := to.Open(t.Context(), MethodADBInstall, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := SendBuild(t.Context(), target, neverEnds{}, LargestBuild); err == nil || !strings.Contains(err.Error(), refusal.Message) {
		t.Fatalf("SendBuild() = %v, want what the receiver said", err)
	}
}

type neverEnds struct{}

func (neverEnds) Read(into []byte) (int, error) {
	return len(into), nil
}
