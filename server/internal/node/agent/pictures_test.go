//go:build darwin || linux

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const drawing = "\x89PNG\r\n\x1a\n and more"

func TestOnlyAPictureOfTheSessionIsRead(t *testing.T) {
	t.Parallel()
	place := t.TempDir()
	session, outside := filepath.Join(place, "app"), filepath.Join(place, "private")
	written(t, filepath.Join(session, "shots", "start page.PNG"), drawing)
	written(t, filepath.Join(session, "photo.jpg"), drawing)
	written(t, filepath.Join(session, "logo.svg"), "<svg></svg>")
	written(t, filepath.Join(session, "logo.png"), "<svg></svg>")
	written(t, filepath.Join(session, "page.html"), plan)
	written(t, filepath.Join(session, "large.png"), drawing+strings.Repeat("a", nodelink.PictureLimit))
	written(t, filepath.Join(outside, "secret.png"), drawing)
	linked(t, filepath.Join(outside, "secret.png"), filepath.Join(session, "linked.png"))
	linked(t, outside, filepath.Join(session, "elsewhere"))
	linked(t, "page.html", filepath.Join(session, "page.png"))
	for address, want := range map[string]error{
		"shots/start page.PNG":                          nil,
		"file://" + session + "/shots/start%20page.PNG": nil,
		session + "/photo.jpg":                          nil,

		"logo.svg":                      errNotAPicture,
		"logo.png":                      errNotAPicture,
		"page.html":                     errNotAPicture,
		"page.png":                      errNotAPicture,
		"":                              errNotAPicture,
		"large.png":                     errPictureLarge,
		"gone.png":                      errPictureGone,
		"linked.png":                    errPictureElsewhere,
		"elsewhere/secret.png":          errPictureElsewhere,
		"../private/secret.png":         errPictureElsewhere,
		"../private/no-such.png":        errPictureElsewhere,
		filepath.Join(outside, "a.png"): errPictureElsewhere,
	} {
		content, path, err := pictureFiles.read([]string{session}, address)
		if !errors.Is(err, want) || err == nil && (string(content) != drawing || filepath.Base(path) != filepath.Base(strings.ReplaceAll(address, "%20", " "))) {
			t.Errorf("%q is read as %.20q, called %q, with %v, want %v", address, content, path, err, want)
		}
	}
}

func TestAnAgentShowsAPicture(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	shown := make(chan nodelink.AgentPictureShown, 1)
	b.hub.crew = func(_ context.Context, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
		var picture nodelink.AgentPictureShown
		if err := json.Unmarshal(ask.Arguments, &picture); err != nil {
			return nodelink.AgentCrewAnswer{}, err
		}
		if ask.Tool != nodelink.ShowPicture || ask.Run != 1 {
			return nodelink.AgentCrewAnswer{Text: "wrong request", Failed: true}, nil
		}
		shown <- picture
		return nodelink.AgentCrewAnswer{Text: "shown"}, nil
	}
	folder := b.computer.Folder("app")
	written(t, filepath.Join(folder, "shot.png"), drawing)
	for _, provider := range []string{"claude", "codex"} {
		request := b.request(provider, folder, strings.Join([]string{
			"crew", `crew show_picture {"path":"shot.png","text":"The start page"}`, `crew show_picture {"path":"/etc/shot.png","text":"Mine"}`,
		}, "\n"))
		request.Pictures = true
		sessionID := b.start(request)
		b.waitForText(sessionID, "answered: shown")
		b.waitForText(sessionID, "failed: "+errPictureElsewhere.Message)
		if picture := until.Received(t, shown); picture.Text != "The start page" || b.hub.contents.content(picture.AttachmentID) != drawing {
			t.Fatalf("the hub got %+v", picture)
		}
	}
}
