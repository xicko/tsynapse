package files

import (
	"errors"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAFileArrivesInChunks(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	sent := h.introduce(described("photo.jpg", content))
	if got := sent.received(); got != 0 {
		t.Fatalf("received %d bytes before the first chunk", got)
	}
	sent.wantAppended(sent.append(0, content[:400]), 400, "incomplete")
	if names := h.names(); len(names) != 1 || !strings.HasPrefix(names[0], partPrefix) {
		t.Fatalf("an unfinished file is visible as %q", names)
	}
	if got := sent.received(); got != 400 {
		t.Fatalf("received = %d, want 400", got)
	}
	got := sent.append(400, content[400:])
	sent.wantAppended(got, 1000, "complete")
	if got.header.Get("Upload-Receiver") != sent.ReceiverKey {
		t.Fatal("the answer does not prove which computer took the file")
	}
	h.wantNames("photo.jpg")
	h.wantContent("photo.jpg", content)
	h.wantSettled()
	details, err := os.Stat(filepath.Join(h.directory, "photo.jpg"))
	if err != nil || details.Mode().Perm()&0o111 != 0 {
		t.Fatalf("the file has mode %v, %v", details.Mode(), err)
	}
	if strings.Contains(h.logs.String(), "photo") || strings.Contains(h.logs.String(), sent.SenderKey) {
		t.Fatalf("the log tells the name or the key: %s", h.logs)
	}
}

func TestOnlyTheIntroducedSenderIsServed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(10, 1)
	sent := h.introduce(described("a.txt", content))
	refused := func(status int, headers map[string]string) {
		t.Helper()
		for _, method := range []string{http.MethodGet, http.MethodPatch, http.MethodDelete} {
			all := chunkHeaders(0)
			for name, value := range headers {
				all[name] = value
			}
			got := sent.send(sent.request(t.Context(), method, all, http.NoBody))
			sent.want(got, status)
			if got.header.Get("Upload-Receiver") != "" || strings.Contains(got.body, "a.txt") {
				t.Fatalf("a stranger learned %v %s", got.header, got.body)
			}
		}
	}
	for _, authorization := range []string{"", "Bearer ", "Bearer wrong", sent.SenderKey, "Bearer " + sent.ReceiverKey} {
		refused(http.StatusNotFound, map[string]string{"Authorization": authorization})
	}
	h.tailnet.callIs("n-other", nil)
	refused(http.StatusNotFound, nil)
	h.tailnet.callIs("", nil)
	refused(http.StatusNotFound, nil)
	h.tailnet.callIs("", identity.ErrUnknownPeer)
	refused(http.StatusForbidden, nil)
	h.tailnet.callIs(sender, errors.New("tailscale is stopped"))
	refused(http.StatusServiceUnavailable, nil)

	h.tailnet.callIs(sender, nil)
	rebound := sent.request(t.Context(), http.MethodGet, nil, http.NoBody)
	rebound.Host = "attacker.example"
	sent.want(sent.send(rebound), http.StatusMisdirectedRequest)
	h.wantNames()
	sent.wantAppended(sent.append(0, content), 10, "complete")
}

func TestAnIntroductionIsForOneFileOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	first := h.introduce(described("a.txt", content))
	first.wantAppended(first.append(0, content[:40]), 40, "incomplete")

	again := h.introduce(described("a.txt", content))
	if again.UploadID != first.UploadID || again.SenderKey == first.SenderKey || again.ReceiverKey == first.ReceiverKey {
		t.Fatalf("the second introduction is %+v, want the same upload with new keys", again)
	}
	first.want(first.ask(http.MethodGet), http.StatusNotFound)
	if got := again.received(); got != 40 {
		t.Fatalf("the transfer continues at %d, want 40", got)
	}
	again.wantAppended(again.append(40, content[40:]), 100, "complete")

	other := described("b.txt", pattern(100, 2))
	if _, err := h.expect(t.Context(), other); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("the key of one file was taken for another: %v", err)
	}
	h.wantNames("a.txt")
}

func TestAFinishedFileIsNotStoredTwice(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content), 100, "complete")
	sent.wantAppended(sent.append(100, nil), 100, "complete")
	sent.want(sent.ask(http.MethodDelete), http.StatusConflict)
	sent = h.introduce(described("a.txt", content))
	h.setPatience(func(patience *patience) { patience.answered = time.Millisecond })
	sent.wantAppended(sent.append(100, nil), 100, "complete")
	until.True(t, "the listener to close", func() bool { return !h.isOpen() })
	h.setPatience(func(patience *patience) { patience.answered = time.Minute })

	again := h.introduce(described("a.txt", content))
	if got := again.received(); got != 100 {
		t.Fatalf("the finished file is asked for again from %d", got)
	}
	again.wantAppended(again.append(100, nil), 100, "complete")
	h.wantNames("a.txt")

	anew := described("a.txt", content)
	anew.Key = "request-2"
	second := h.introduce(anew)
	second.wantAppended(second.append(0, content), 100, "complete")
	h.wantNames("a.txt", "a (2).txt")
}

func TestAChunkThatDoesNotFitIsRefused(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content[:40]), 40, "incomplete")
	for _, offset := range []int64{0, 39, 41, 100, 1 << 60} {
		got := sent.append(offset, content[40:50])
		sent.want(got, http.StatusConflict)
		if got.header.Get("Upload-Offset") != "40" {
			t.Fatalf("the answer sends the sender to %s", got.header.Get("Upload-Offset"))
		}
	}
	sent.want(sent.append(40, make([]byte, 61)), http.StatusRequestEntityTooLarge)
	for _, headers := range []map[string]string{
		{"Upload-Offset": "", "Content-Type": chunkType},
		{"Upload-Offset": "-1", "Content-Type": chunkType},
		{"Upload-Offset": "x", "Content-Type": chunkType},
	} {
		sent.want(sent.send(sent.request(t.Context(), http.MethodPatch, headers, strings.NewReader("x"))), http.StatusUnprocessableEntity)
	}
	plain := map[string]string{"Upload-Offset": "40", "Content-Type": "text/plain"}
	sent.want(sent.send(sent.request(t.Context(), http.MethodPatch, plain, strings.NewReader("x"))), http.StatusUnsupportedMediaType)
	endless := sent.request(t.Context(), http.MethodPatch, chunkHeaders(40), strings.NewReader("x"))
	endless.ContentLength = -1
	sent.want(sent.send(endless), http.StatusLengthRequired)
	huge := sent.startAppend(40, maxChunk+1)
	if err := <-huge.answered; err == nil && huge.got.status != http.StatusRequestEntityTooLarge {
		t.Fatalf("a chunk that is too long got %d", huge.got.status)
	}
	sent.wantAppended(sent.append(40, content[40:]), 100, "complete")
	h.wantContent("a.txt", content)
}

func TestAPageOfTheHubMayAsk(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	sent := h.introduce(described("a.txt", pattern(10, 1)))
	preflight := sent.request(t.Context(), http.MethodOptions, map[string]string{
		"Origin":                         "http://hub.example",
		"Access-Control-Request-Method":  http.MethodPatch,
		"Access-Control-Request-Headers": "authorization,content-type,upload-offset",
	}, http.NoBody)
	preflight.Header.Del("Authorization")
	got := sent.send(preflight)
	sent.want(got, http.StatusNoContent)
	if got.header.Get("Access-Control-Allow-Origin") != "*" || !strings.Contains(got.header.Get("Access-Control-Allow-Methods"), http.MethodPatch) {
		t.Fatalf("the preflight was answered with %v", got.header)
	}
	for _, name := range []string{"Authorization", "Content-Type", "Upload-Offset"} {
		if !strings.Contains(got.header.Get("Access-Control-Allow-Headers"), name) {
			t.Fatalf("a page may not send %s", name)
		}
	}
	if exposed := sent.ask(http.MethodGet).header.Get("Access-Control-Expose-Headers"); !strings.Contains(exposed, "Upload-Receiver") {
		t.Fatalf("a page can only read %q", exposed)
	}
}

func TestTheListenerIsOpenOnlyWhileAFileIsExpected(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if h.isOpen() {
		t.Fatal("the computer listens without an introduction")
	}
	sent := h.introduce(described("a.txt", pattern(10, 1)))
	if !h.isOpen() || sent.received() != 0 {
		t.Fatal("the computer does not listen for an introduced file")
	}
	h.setPatience(func(patience *patience) { patience.unused = 30 * time.Millisecond })
	sent = h.introduce(described("a.txt", pattern(10, 1)))
	until.True(t, "the introduction to end", func() bool { return !h.isOpen() })
	if _, err := exchange(sent.request(t.Context(), http.MethodGet, nil, http.NoBody)); err == nil {
		t.Fatal("something still answers after the introduction ended")
	}
	h.wantSettled()
}

func TestAStalledTransferIsPutAside(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.patience.idle = 30 * time.Millisecond
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content[:40]), 40, "incomplete")
	until.True(t, "the listener to close", func() bool { return !h.isOpen() })
	h.wantAside(1)
	sent = h.introduce(described("a.txt", content))
	if got := sent.received(); got != 40 {
		t.Fatalf("the transfer continues at %d, want 40", got)
	}
	sent.wantAppended(sent.append(40, content[40:]), 100, "complete")
	h.wantContent("a.txt", content)
	h.wantSettled()
}

func TestQuestionsDoNotKeepAStalledTransfer(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.patience.idle = 100 * time.Millisecond
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content[:1]), 1, "incomplete")
	until.True(t, "the listener to close", sent.isGone)
	h.wantAside(1)
}

func TestATransferThatIsAboutToEndGoesOn(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.patience.idle = h.patience.unused
	content := pattern(100, 1)
	first := h.introduce(described("a.txt", content))
	first.wantAppended(first.append(0, content[:40]), 40, "incomplete")
	h.setPatience(func(patience *patience) { patience.idle = time.Millisecond })
	again := h.introduce(described("a.txt", content))
	if got := again.received(); got != 40 {
		t.Fatalf("a transfer without time left continues at %d, want 40", got)
	}
	again.wantAppended(again.append(40, content[40:]), 100, "complete")
	h.setPatience(func(patience *patience) { patience.answered = patience.unused / 2 })
	finished := h.introduce(described("a.txt", content))
	if got := finished.received(); got != 100 {
		t.Fatalf("a finished file is asked for again from %d", got)
	}
	h.wantNames("a.txt")
}

func TestAnIntroductionNeedsTheRightDetails(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for name, change := range map[string]func(*nodelink.FileExpect){
		"no sender":    func(wanted *nodelink.FileExpect) { wanted.SenderID = "" },
		"no key":       func(wanted *nodelink.FileExpect) { wanted.Key = "" },
		"no name":      func(wanted *nodelink.FileExpect) { wanted.Name = "" },
		"no size":      func(wanted *nodelink.FileExpect) { wanted.SizeBytes = 0 },
		"a wrong size": func(wanted *nodelink.FileExpect) { wanted.SizeBytes = -1 },
		"no hash":      func(wanted *nodelink.FileExpect) { wanted.SHA256 = "" },
		"a wrong hash": func(wanted *nodelink.FileExpect) { wanted.SHA256 = strings.Repeat("G", 64) },
	} {
		wanted := described("a.txt", pattern(10, 1))
		change(&wanted)
		if _, err := h.expect(t.Context(), wanted); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("an introduction with %s got %v", name, err)
		}
	}
	elsewhere := described("a.txt", pattern(10, 1))
	for _, address := range []netip.Addr{{}, netip.MustParseAddr("0.0.0.0"), netip.MustParseAddr("192.0.2.1")} {
		elsewhere.Address = address
		if _, err := h.expect(t.Context(), elsewhere); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Errorf("the computer listens on %s, which is not its own: %v", address, err)
		}
	}
	if h.isOpen() {
		t.Fatal("a refused introduction opened a port")
	}
}

func TestOneSenderCannotKeepOthersOut(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(10, 1)
	next := func(number int) nodelink.FileExpect {
		wanted := described("a.txt", content)
		wanted.Key = "many-" + strconv.Itoa(number)
		return wanted
	}
	for number := range mostExpected + 5 {
		sent := h.introduce(next(number))
		sent.wantAppended(sent.append(0, content), 10, "complete")
	}
	for number := range mostExpected {
		h.introduce(next(100 + number))
	}
	if _, err := h.expect(t.Context(), next(99)); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("one introduction too many got %v", err)
	}
	h.introduce(next(100))
	other := next(99)
	other.SenderID = "n-other"
	h.introduce(other)
}

func TestTheConfiguredPortIsUsedAgain(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.patience.unused = time.Millisecond
	h.port = h.introduce(described("a.txt", pattern(10, 1))).Port
	until.True(t, "the listener to close", func() bool { return !h.isOpen() })
	h.patience.unused = time.Minute
	for range 5 {
		sent := h.introduce(described("a.txt", pattern(10, 1)))
		if sent.Port != h.port || sent.received() != 0 {
			t.Fatalf("listens on %d, want %d", sent.Port, h.port)
		}
		sent.want(sent.ask(http.MethodDelete), http.StatusNoContent)
	}
}
