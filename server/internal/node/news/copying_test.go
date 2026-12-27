package news

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock/clocktest"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/node/clipboard"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/secrecy"
	"github.com/xicko/tsynapse/server/internal/until"
)

const secret = "Summer2026!"

type sharedText struct {
	text        string
	isSensitive bool
}

type copyingTest struct {
	language wording.Language
	*copying
	t        *testing.T
	isOff    bool
	pictures bool
	fails    error
	latest   clipboard.Clip
	picture  string
	loads    int
	shared   []sharedText
	lines    []any
	logs     strings.Builder
}

func (c *copyingTest) Share(_ context.Context, text string, sensitive bool) error {
	switch {
	case c.fails != nil:
		return c.fails
	case !sensitive && secrecy.Guess(text) != secrecy.Nothing:
		return clipboard.HeldError{Kind: secrecy.Guess(text)}
	}
	c.shared = append(c.shared, sharedText{text: text, isSensitive: sensitive})
	return nil
}

func (c *copyingTest) SharePicture(_ context.Context, content []byte) error {
	if c.fails == nil {
		c.shared = append(c.shared, sharedText{text: "picture " + string(content)})
	}
	return c.fails
}

func (c *copyingTest) Picture(context.Context, string) ([]byte, error) {
	c.loads++
	return []byte(c.picture), c.fails
}

func (c *copyingTest) Latest(_ context.Context, withPictures bool) (clipboard.Clip, error) {
	if withPictures != c.pictures {
		c.t.Errorf("asked with pictures: %v", withPictures)
	}
	if c.fails != nil {
		return clipboard.Clip{}, c.fails
	}
	if c.latest.ID == "" {
		return clipboard.Clip{}, clipboard.ErrNothing
	}
	return c.latest, nil
}

func newCopyingTest(t *testing.T) *copyingTest {
	t.Helper()
	c := &copyingTest{t: t}
	c.copying = &copying{
		hub:      c,
		isShared: func(context.Context) (Sharing, error) { return Sharing{IsOn: !c.isOff, Pictures: c.pictures}, nil },
		ownID:    func(context.Context) (string, error) { return "desk", nil },
		language: func(context.Context) wording.Language { return c.language },
		say:      func(line any) error { c.lines = append(c.lines, line); return nil },
		logger:   slog.New(slog.NewJSONHandler(&c.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
		wake:     make(chan struct{}, 1),
	}
	t.Cleanup(func() {
		if logs := c.logs.String(); strings.Contains(logs, secret) || strings.Contains(logs, "Buy milk") {
			t.Errorf("a log has a copied text: %s", logs)
		}
	})
	return c
}

func (c *copyingTest) after(event events.Type) error {
	c.receive(event)
	return c.look(c.t.Context())
}

func (c *copyingTest) copy(text string) error {
	c.hear(said{Copied: text})
	return c.look(c.t.Context())
}

func (c *copyingTest) said() []any {
	said := c.lines
	c.lines = nil
	return said
}

func (c *copyingTest) start() {
	c.t.Helper()
	if err := c.after(events.Ready); err != nil {
		c.t.Fatal(err)
	}
	if said := c.said(); !slices.Equal(said, []any{Sharing{IsOn: true, Pictures: c.pictures}}) {
		c.t.Fatalf("said %v at the start", said)
	}
}

func TestWhatIsCopiedGoesOutInItsOrder(t *testing.T) {
	t.Parallel()
	c := newCopyingTest(t)
	c.start()
	c.hear(said{Copied: "one"})
	if err := c.copy("Buy milk"); err != nil {
		t.Fatal(err)
	}
	if wanted := []sharedText{{text: "one"}, {text: "Buy milk"}}; !slices.Equal(c.shared, wanted) {
		t.Fatalf("shared %v, want %v", c.shared, wanted)
	}
}

func TestNothingGoesOutWhileItIsOff(t *testing.T) {
	t.Parallel()
	c := newCopyingTest(t)
	if err := c.copy("before the hub said anything"); err != nil {
		t.Fatal(err)
	}
	c.start()
	if err := c.copy(secret); err != nil {
		t.Fatal(err)
	}
	id := c.said()[0].(Held).Kept.ID
	c.isOff = true
	if err := c.after(events.SettingsUpdated); err != nil {
		t.Fatal(err)
	}
	if said := c.said(); said[0] != (LetGo{ID: id}) || said[len(said)-1] != (Sharing{}) {
		t.Fatalf("said %v", said)
	}
	c.hear(said{Share: id})
	if err := c.copy("Buy milk"); err != nil {
		t.Fatal(err)
	}
	if len(c.shared) != 0 {
		t.Fatalf("shared %v", c.shared)
	}
}

func TestASecretStaysHereUntilTheOwnerSendsIt(t *testing.T) {
	t.Parallel()
	c := newCopyingTest(t)
	c.start()
	if err := c.copy(secret); err != nil {
		t.Fatal(err)
	}
	told := c.said()
	written, err := json.Marshal(told)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.shared) != 0 || len(told) != 2 || strings.Contains(string(written), secret) {
		t.Fatalf("shared %v, said %s", c.shared, written)
	}
	first := told[0].(Held).Kept
	if first.Kind != secrecy.Password {
		t.Fatalf("held as %q", first.Kind)
	}
	if err := c.copy("482913"); err != nil {
		t.Fatal(err)
	}
	second := c.said()[0].(Held).Kept
	c.hear(said{Share: first.ID})
	c.hear(said{Share: second.ID})
	c.hear(said{Share: second.ID})
	if err := c.look(t.Context()); err != nil {
		t.Fatal(err)
	}
	if wanted := []sharedText{{text: "482913", isSensitive: true}}; !slices.Equal(c.shared, wanted) {
		t.Fatalf("shared %v, want %v", c.shared, wanted)
	}
	if said := c.said(); said[0] != (LetGo{ID: second.ID}) {
		t.Fatalf("said %v", said)
	}
}

func TestAHeldTextIsForgotten(t *testing.T) {
	t.Parallel()
	c := newCopyingTest(t)
	c.start()
	if err := c.copy(secret); err != nil {
		t.Fatal(err)
	}
	id := c.said()[0].(Held).Kept.ID
	c.forget("another")
	c.forget(id)
	if c.held != nil || c.said()[0] != (LetGo{ID: id}) {
		t.Fatalf("still here: %v", c.heldAs)
	}
}

func TestWhatAnotherDeviceCopiedArrivesOnce(t *testing.T) {
	t.Parallel()
	c := newCopyingTest(t)
	c.start()
	now := time.Now()
	cases := []struct {
		name   string
		latest clipboard.Clip
		comes  bool
	}{
		{"from the phone", clipboard.Clip{ID: "1", DeviceID: "phone", Text: "Buy milk", CopiedAt: now}, true},
		{"the same again", clipboard.Clip{ID: "1", DeviceID: "phone", Text: "Buy milk", CopiedAt: now}, false},
		{"our own", clipboard.Clip{ID: "2", DeviceID: "desk", Text: "two", CopiedAt: now}, false},
		{"from this morning", clipboard.Clip{ID: "3", DeviceID: "phone", Text: "three", CopiedAt: now.Add(-freshFor - time.Minute)}, false},
		{"from a clock that is ahead", clipboard.Clip{ID: "4", DeviceID: "phone", Text: "four", CopiedAt: now.Add(time.Minute)}, true},
		{"a secret", clipboard.Clip{ID: "5", DeviceID: "phone", Text: secret, Sensitive: true, CopiedAt: now, ExpiresAt: now.Add(freshFor)}, true},
	}
	for _, one := range cases {
		c.latest = one.latest
		if err := c.after(events.ClipboardUpdated); err != nil {
			t.Fatal(err)
		}
		said := c.said()
		if comes := len(said) == 1; comes != one.comes {
			t.Errorf("%s: said %v", one.name, said)
			continue
		}
		if !one.comes {
			continue
		}
		clip := said[0].(Paste).Clip
		if clip.Text != one.latest.Text || clip.SecondsOld > 1 || clip.SecondsLeft > 0 != one.latest.Sensitive {
			t.Errorf("%s: came as %+v", one.name, clip)
		}
	}
}

func TestACopyWaitsForTheHubAndGoesBeforeAnythingElse(t *testing.T) {
	t.Parallel()
	c := newCopyingTest(t)
	c.start()
	c.fails = clipboard.ErrAway
	if err := c.copy("Buy milk"); !errors.Is(err, clipboard.ErrAway) {
		t.Fatalf("copy() = %v", err)
	}
	c.unsent = append([]*copied{
		{text: "too old", at: time.Now().Add(-freshFor - time.Minute)},
		{text: "from before a nap", at: clocktest.BeforeNap(8 * time.Hour)},
	}, c.unsent...)
	c.fails = nil
	c.latest = clipboard.Clip{ID: "1", DeviceID: "phone", Text: "from the phone", CopiedAt: time.Now()}
	if err := c.after(events.ClipboardUpdated); err != nil {
		t.Fatal(err)
	}
	if wanted := []sharedText{{text: "Buy milk"}}; !slices.Equal(c.shared, wanted) {
		t.Fatalf("shared %v, want %v", c.shared, wanted)
	}
	c.fails = errors.New("the hub answers: no")
	if err := c.copy("Buy milk again"); err != nil || len(c.unsent) != 0 {
		t.Fatalf("a refusal is asked again: %v", err)
	}
}

func TestPicturesGoAlongOnlyWhileTheOwnerWantsThem(t *testing.T) {
	t.Parallel()
	c := newCopyingTest(t)
	c.start()
	c.hear(said{Picture: []byte("one")})
	if err := c.copy("Buy milk"); err != nil {
		t.Fatal(err)
	}
	c.pictures = true
	if err := c.after(events.SettingsUpdated); err != nil {
		t.Fatal(err)
	}
	c.fails = clipboard.ErrAway
	c.hear(said{Picture: []byte("two")})
	c.hear(said{Copied: "Buy eggs"})
	c.hear(said{Picture: []byte("three")})
	if err := c.look(t.Context()); !errors.Is(err, clipboard.ErrAway) {
		t.Fatalf("look() = %v", err)
	}
	c.fails = nil
	if err := c.look(t.Context()); err != nil {
		t.Fatal(err)
	}
	if wanted := []sharedText{{text: "Buy milk"}, {text: "Buy eggs"}, {text: "picture three"}}; !slices.Equal(c.shared, wanted) {
		t.Fatalf("shared %v, want %v", c.shared, wanted)
	}
	c.fails = clipboard.ErrAway
	c.hear(said{Picture: []byte("four")})
	c.fails, c.pictures = nil, false
	if err := c.after(events.SettingsUpdated); err != nil || len(c.shared) != 3 {
		t.Fatalf("shared %v, %v", c.shared, err)
	}
}

func TestAPictureOfAnotherDeviceIsLoadedOnce(t *testing.T) {
	t.Parallel()
	c := newCopyingTest(t)
	c.pictures, c.picture = true, "drawn"
	c.start()
	c.latest = clipboard.Clip{ID: "1", DeviceID: "phone", Picture: &struct{}{}, CopiedAt: time.Now().Add(-3 * time.Second)}
	for range 2 {
		if err := c.after(events.ClipboardUpdated); err != nil {
			t.Fatal(err)
		}
	}
	said := c.said()
	if len(said) != 1 || c.loads != 1 {
		t.Fatalf("loaded %d times and said %v", c.loads, said)
	}
	if came := said[0].(Paste).Clip; string(came.Picture) != "drawn" || came.Text != "" || came.SecondsOld != 3 {
		t.Fatalf("came as %+v", came)
	}
	c.latest.ID, c.latest.DeviceID = "2", "desk"
	if err := c.after(events.ClipboardUpdated); err != nil || c.loads != 1 {
		t.Fatalf("its own picture was loaded, %v", err)
	}
}

func TestTheClipboardWorksWithoutMessages(t *testing.T) {
	t.Parallel()
	hub := newLiveHub(t)
	posted := make(chan string, 2)
	hub.routes.HandleFunc("GET /api/v1/settings", hub.say(func() string {
		return `{"clipboardShared":true,"clipboardPictures":true,"clipboardPicturesByThemselves":true}`
	}))
	hub.routes.HandleFunc("GET /api/v1/clips/latest", hub.say(func() string {
		return `{"id":"1","deviceId":"another","picture":{},"copiedAt":"` + time.Now().Format(time.RFC3339) + `"}`
	}))
	hub.routes.HandleFunc("GET /api/v1/clips/1/picture", hub.say(func() string { return "drawn" }))
	take := func(response http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		response.WriteHeader(http.StatusCreated)
		posted <- string(body)
	}
	hub.routes.HandleFunc("POST /api/v1/clips", take)
	hub.routes.HandleFunc("POST /api/v1/clips/pictures", take)
	hub.store("1", "a message that nobody wants")
	reading, writing := io.Pipe()
	watcher, err := New(config.Node{HubURL: hub.server.URL, NewsSilent: true, NewsClipboard: true}, "", nodeIsSilent, writing, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- watcher.Run(ctx) }()
	lines := json.NewDecoder(reading)
	next := func() (line map[string]any) {
		if err := lines.Decode(&line); err != nil {
			t.Fatal(err)
		}
		return line
	}
	if line := next(); line["sharing"] != true {
		t.Fatalf("first %v", line)
	}
	if paste, _ := next()["paste"].(map[string]any); paste["picture"] != base64.StdEncoding.EncodeToString([]byte("drawn")) {
		t.Fatalf("came %v", paste)
	}
	long := strings.Repeat("\x01", clipboard.LongestText)
	large := strings.Repeat("\xff", nodelink.PictureLimit)
	var input strings.Builder
	for _, one := range []map[string]any{{"copied": long}, {"picture": []byte(large)}} {
		if err := json.NewEncoder(&input).Encode(one); err != nil {
			t.Fatal(err)
		}
	}
	watcher.Listen(ctx, strings.NewReader(input.String()))
	received := func() string {
		select {
		case body := <-posted:
			return body
		case <-time.After(patience):
			t.Fatal("nothing was posted")
			return ""
		}
	}
	var clip struct{ Text string }
	if err := json.Unmarshal([]byte(received()), &clip); err != nil || clip.Text != long {
		t.Fatalf("posted %d bytes: %v", len(clip.Text), err)
	}
	if picture := received(); picture != large {
		t.Fatalf("posted a picture of %d bytes", len(picture))
	}
	stop()
	if err := until.Received(t, ended); err != nil {
		t.Fatal(err)
	}
	if hub.asked("/api/v1/notes") != 0 {
		t.Fatal("messages were read although nobody shows them")
	}
}
