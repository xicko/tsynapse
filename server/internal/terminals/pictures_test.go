package terminals

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/picture"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (r *rig) paste(login, terminalID, mediaType string, content []byte, want int) []byte {
	r.t.Helper()
	request, err := http.NewRequestWithContext(r.t.Context(), http.MethodPost, r.address+"/terminals/"+terminalID+"/pictures", bytes.NewReader(content))
	if err != nil {
		r.t.Fatal(err)
	}
	request.Header.Set(loginHeader, login)
	request.Header.Set("Content-Type", mediaType)
	response, err := r.client.Do(request)
	if err != nil {
		r.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	answer, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != want {
		r.t.Fatalf("a picture of %d bytes from %s = %d %s, %v, want %d", len(content), login, response.StatusCode, answer, err, want)
	}
	return answer
}

func TestAPictureReachesTheComputerOfTheTerminal(t *testing.T) {
	t.Parallel()
	r := &rig{t: t, shells: make(chan *shell, 16)}
	arrived := make(chan []byte, 1)
	r.build(map[string]nodelink.Handler{
		nodelink.MethodTerminalOpen: r.serveShell,
		nodelink.MethodTerminalPicture: func(ctx context.Context, _ json.RawMessage, stream *nodelink.Stream) (any, error) {
			build, err := nodelink.ReceiveBuild(ctx, stream)
			if err != nil {
				return nil, err
			}
			content, err := io.ReadAll(build)
			if err != nil {
				return nil, err
			}
			if string(content) == "a script" {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "only a picture")
			}
			arrived <- content
			return nodelink.TerminalPictureKept{Text: "/cache/picture.png"}, nil
		},
	})
	opened, _ := r.open()
	pixels := bytes.Repeat([]byte("pixels"), 1<<20)
	answer := coretest.Decode[PastedPicture](t, r.paste(me, opened.ID, picture.BinaryType, pixels, http.StatusCreated))
	if content := until.Received(t, arrived); answer.Text != "/cache/picture.png" || !bytes.Equal(content, pixels) {
		t.Fatalf("the computer got %d bytes, and the app hears %q", len(content), answer.Text)
	}

	r.paste(stranger, opened.ID, picture.BinaryType, pixels, http.StatusNotFound)
	r.paste(nobody, opened.ID, picture.BinaryType, pixels, http.StatusForbidden)
	r.paste(me, opened.ID, "text/plain", pixels, http.StatusUnsupportedMediaType)
	r.paste(me, opened.ID, picture.BinaryType, nil, http.StatusUnprocessableEntity)
	r.paste(me, opened.ID, picture.BinaryType, make([]byte, nodelink.PictureLimit+1), http.StatusRequestEntityTooLarge)
	r.paste(me, opened.ID, picture.BinaryType, []byte("a script"), http.StatusUnprocessableEntity)
}

func TestOnlyAFewPicturesAreTakenAtOnce(t *testing.T) {
	t.Parallel()
	r := &rig{t: t, shells: make(chan *shell, 16)}
	taken := make(chan struct{}, 3*picture.AtOnce)
	var most atomic.Int64
	r.build(map[string]nodelink.Handler{
		nodelink.MethodTerminalOpen: r.serveShell,
		nodelink.MethodTerminalPicture: func(ctx context.Context, _ json.RawMessage, stream *nodelink.Stream) (any, error) {
			taken <- struct{}{}
			defer func() { <-taken }()
			build, err := nodelink.ReceiveBuild(ctx, stream)
			if err != nil {
				return nil, err
			}
			_, err = io.Copy(io.Discard, build)
			<-time.After(100 * time.Millisecond)
			most.Store(max(most.Load(), int64(len(taken))))
			return nodelink.TerminalPictureKept{Text: "/cache/picture.png"}, err
		},
	})
	opened, _ := r.open()
	var group sync.WaitGroup
	for range cap(taken) {
		group.Go(func() { r.paste(me, opened.ID, picture.BinaryType, []byte("pixels"), http.StatusCreated) })
	}
	group.Wait()
	if most.Load() > picture.AtOnce {
		t.Fatalf("%d pictures were taken at once, want at most %d", most.Load(), picture.AtOnce)
	}
}

func TestAnOlderComputerTakesNoPicture(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	opened, _ := r.open()
	if answer := r.paste(me, opened.ID, picture.BinaryType, []byte("pixels"), http.StatusServiceUnavailable); !bytes.Contains(answer, []byte("too old")) {
		t.Fatalf("the app hears %s", answer)
	}
}
