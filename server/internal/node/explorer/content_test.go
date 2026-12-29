//go:build unix

package explorer

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type sent struct {
	path    string
	content string
}

func (b *bench) sends() <-chan sent {
	arrived := make(chan sent, 4)
	b.executor.sender = newSender(func(_ context.Context, call node.Call) (*http.Response, error) {
		content, err := io.ReadAll(call.Body)
		if err == nil && int64(len(content)) == call.Length {
			arrived <- sent{call.Path, string(content)}
		}
		return &http.Response{Body: http.NoBody}, err
	}, slog.New(slog.DiscardHandler))
	return arrived
}

func home(path string) nodelink.ExplorerSpot {
	return nodelink.ExplorerSpot{PlaceID: kindHome, Path: path}
}

func TestAFileIsSentToWhoeverHasTheTicket(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	arrived := b.sends()
	b.write("deep/file.txt")
	b.link("deep/file.txt", "short")
	opened, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, home("short"))
	if err != nil || opened.Name != "short" || opened.SizeBytes != 13 || string(opened.Start) != "deep/file.txt" || opened.Version == "" {
		t.Fatalf("the file is %+v, %v", opened, err)
	}
	wanted := nodelink.ExplorerRead{ExplorerSpot: home("short"), Version: opened.Version, Offset: 5, Length: 4, Ticket: "t1"}
	if _, err := ask[struct{}](b, nodelink.MethodExplorerRead, wanted); err != nil {
		t.Fatal(err)
	}
	if got := until.Received(t, arrived); got != (sent{"/explorer/tickets/t1", "file"}) {
		t.Errorf("sent %+v", got)
	}
	until.True(t, "nothing is open", func() bool { return b.executor.Holds() == "" })

	if err := os.WriteFile(filepath.Join(b.home, "deep", "file.txt"), []byte("something else"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = ask[struct{}](b, nodelink.MethodExplorerRead, wanted)
	b.wantRefused("a file that changed", err, nodelink.CodeExplorerStale)
}

func TestWhatIsNoFileIsNotOpened(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.sends()
	b.write("folder/a", ".config/tsynapse/node.env")
	b.link(".config/tsynapse/node.env", "key")
	if err := syscall.Mkfifo(filepath.Join(b.home, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	for path, code := range map[string]nodelink.Code{
		"folder": nodelink.CodeExplorerUnsupported, "pipe": nodelink.CodeExplorerUnsupported, "": nodelink.CodeExplorerUnsupported, "nothing": nodelink.CodeExplorerMissing,
		"key": nodelink.CodeExplorerDenied, ".config/tsynapse/node.env": nodelink.CodeExplorerDenied,
	} {
		_, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, home(path))
		b.wantRefused("open "+path, err, code)
		_, err = ask[struct{}](b, nodelink.MethodExplorerRead, nodelink.ExplorerRead{ExplorerSpot: home(path), Length: 1, Ticket: "t1"})
		b.wantRefused("read "+path, err, code)
		_, err = ask[nodelink.ExplorerThumbnail](b, nodelink.MethodExplorerThumbnail, home(path))
		b.wantRefused("draw "+path, err, code)
	}
	for name, asked := range map[string]nodelink.ExplorerRead{"no ticket": {Length: 1}, "a ticket with a path": {Length: 1, Ticket: "a/../b"}, "no length": {Ticket: "t1"}, "before the start": {Offset: -1, Length: 1, Ticket: "t1"}} {
		_, err := ask[struct{}](b, nodelink.MethodExplorerRead, asked)
		b.wantRefused(name, err, nodelink.CodeInvalid)
	}
}

func TestTheComputerSaysWhatCanHoldAKey(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("plans/notes.txt", "plans/server.pem", ".ssh/id_ed25519")
	b.link("../.ssh/id_ed25519", "plans/short")
	b.link("plans/notes.txt", ".hidden")
	for path, want := range map[string]bool{"plans/notes.txt": false, "plans/server.pem": true, ".ssh/id_ed25519": true, "plans/short": true, ".hidden": false} {
		opened, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, home(path))
		if err != nil || opened.IsPrivate != want {
			t.Errorf("%s opens as %+v, %v", path, opened, err)
		}
		details, err := ask[nodelink.ExplorerDetails](b, nodelink.MethodExplorerLook, home(path))
		if err != nil || details.IsPrivate != want {
			t.Errorf("%s looks as %+v, %v", path, details, err)
		}
	}
}

func TestOnlyAPictureGetsASmallOne(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var drawn bytes.Buffer
	if err := png.Encode(&drawn, image.NewRGBA(image.Rect(0, 0, 900, 600))); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string][]byte{"picture.PNG": drawn.Bytes(), "broken.png": drawn.Bytes()[:50], "text.png": []byte("no picture"), "text.txt": []byte("text")} {
		if err := os.WriteFile(filepath.Join(b.home, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	small, err := ask[nodelink.ExplorerThumbnail](b, nodelink.MethodExplorerThumbnail, home("picture.PNG"))
	measured, _, _ := image.DecodeConfig(bytes.NewReader(small.JPEG))
	if err != nil || measured.Width != 320 {
		t.Errorf("the small picture is %+v, %v", measured, err)
	}
	for _, name := range []string{"broken.png", "text.png", "text.txt"} {
		_, err := ask[nodelink.ExplorerThumbnail](b, nodelink.MethodExplorerThumbnail, home(name))
		b.wantRefused(name, err, nodelink.CodeExplorerMissing)
	}
	folder, err := b.list(nodelink.ExplorerList{})
	for _, entry := range folder.Items {
		if entry.HasThumbnail != strings.HasSuffix(strings.ToLower(entry.Name), ".png") {
			t.Errorf("%s has a small picture: %v, %v", entry.Name, entry.HasThumbnail, err)
		}
	}
}

func TestOnlySoManyFilesAreOpenAtOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("a")
	b.executor.sender = newSender(func(ctx context.Context, _ node.Call) (*http.Response, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}, slog.New(slog.DiscardHandler))
	opened, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, home("a"))
	if err != nil {
		t.Fatal(err)
	}
	wanted := nodelink.ExplorerRead{ExplorerSpot: home("a"), Version: opened.Version, Length: 1, Ticket: "t"}
	for range mostSending {
		if _, err := ask[struct{}](b, nodelink.MethodExplorerRead, wanted); err != nil {
			t.Fatal(err)
		}
	}
	_, err = ask[struct{}](b, nodelink.MethodExplorerRead, wanted)
	b.wantRefused("one more", err, nodelink.CodeExplorerBusy)
	b.executor.Close()
	if b.executor.Holds() != "" {
		t.Error("files are open after the end")
	}
}
