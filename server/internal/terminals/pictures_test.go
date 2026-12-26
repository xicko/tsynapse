package terminals

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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
	picture := bytes.Repeat([]byte("pixels"), 1<<20)
	answer := coretest.Decode[PastedPicture](t, r.paste(me, opened.ID, binaryType, picture, http.StatusCreated))
	if content := <-arrived; answer.Text != "/cache/picture.png" || !bytes.Equal(content, picture) {
		t.Fatalf("the computer got %d bytes, and the app hears %q", len(content), answer.Text)
	}

	r.paste(stranger, opened.ID, binaryType, picture, http.StatusNotFound)
	r.paste(nobody, opened.ID, binaryType, picture, http.StatusForbidden)
	r.paste(me, opened.ID, "text/plain", picture, http.StatusUnsupportedMediaType)
	r.paste(me, opened.ID, binaryType, nil, http.StatusUnprocessableEntity)
	r.paste(me, opened.ID, binaryType, make([]byte, nodelink.PictureLimit+1), http.StatusRequestEntityTooLarge)
	r.paste(me, opened.ID, binaryType, []byte("a script"), http.StatusUnprocessableEntity)
}

func TestAnOlderComputerTakesNoPicture(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	opened, _ := r.open()
	if answer := r.paste(me, opened.ID, binaryType, []byte("pixels"), http.StatusServiceUnavailable); !bytes.Contains(answer, []byte("too old")) {
		t.Fatalf("the app hears %s", answer)
	}
}
