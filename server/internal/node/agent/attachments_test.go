//go:build darwin || linux

package agent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type contentServer struct {
	mutex   sync.Mutex
	stored  map[string][]byte
	served  int
	distort func(ctx context.Context, content []byte) (*http.Response, error)
}

func (c *contentServer) add(name, mediaType string, content []byte) nodelink.AgentAttachment {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.stored == nil {
		c.stored = map[string][]byte{}
	}
	digest := sha256.Sum256(content)
	added := nodelink.AgentAttachment{ID: uuid.NewString(), Name: name, MediaType: mediaType, SizeBytes: int64(len(content)), SHA256: hex.EncodeToString(digest[:])}
	c.stored[added.ID] = content
	return added
}

func (c *contentServer) fetch(ctx context.Context, id string) (*http.Response, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.served++
	content, found := c.stored[id]
	switch {
	case !found:
		return answerWith(http.StatusNotFound, http.NoBody), nil
	case c.distort != nil:
		return c.distort(ctx, content)
	default:
		return answerWith(http.StatusOK, bytes.NewReader(content)), nil
	}
}

func (c *contentServer) behave(distort func(ctx context.Context, content []byte) (*http.Response, error)) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.distort = distort
}

func (c *contentServer) count() int {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.served
}

func answerWith(status int, body io.Reader) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(body)}
}

func (b *bench) startWith(request nodelink.AgentStart, attachments ...nodelink.AgentAttachment) (string, error) {
	b.t.Helper()
	request.Attachments = attachments
	return request.SessionID, b.call(nodelink.MethodAgentStartAttached, request, nil)
}

func (b *bench) sendWith(sessionID, messageID, text string, attachments ...nodelink.AgentAttachment) error {
	b.t.Helper()
	return b.call(nodelink.MethodAgentSendAttached, nodelink.AgentSend{SessionID: sessionID, Run: 1, Text: text, MessageID: messageID, Attachments: attachments}, nil)
}

func (b *bench) waitForMessage(sessionID, text string) {
	b.t.Helper()
	b.waitFor(sessionID, "the agent says "+text, func(event nodelink.AgentEvent) bool { return event.Kind == "message" && event.Text == text })
}

func (b *bench) attachmentFolder() string {
	b.t.Helper()
	folder, err := filepath.EvalSymlinks(filepath.Join(b.computer.Home, "state"))
	if err != nil {
		b.t.Fatal(err)
	}
	return filepath.Join(folder, attachmentFolder)
}

func (b *bench) storedAttachments() []string {
	b.t.Helper()
	var found []string
	err := filepath.WalkDir(b.attachmentFolder(), func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(b.attachmentFolder(), path)
		found = append(found, relative)
		return err
	})
	if err != nil {
		b.t.Fatal(err)
	}
	return found
}

func TestPicturesAndFilesReachTheAgent(t *testing.T) {
	t.Parallel()
	for provider, seen := range map[string]string{"claude": "image/png", "codex": "localImage"} {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			picture, notes := []byte("\x89PNG private picture"), []byte("private notes")
			shot := b.hub.contents.add("private shot.png", "image/png", picture)
			text := b.hub.contents.add("private notes.txt", "text/plain", notes)
			id, err := b.startWith(b.request(provider, folder, "say ready\nopen"), shot, text)
			if err != nil {
				t.Fatal(err)
			}
			b.waitForMessage(id, agenttest.Seen(seen, picture))
			b.waitForMessage(id, "private notes.txt has "+base64.StdEncoding.EncodeToString(notes))
			prompt := b.waitForState(id, stateIdle)[slices.IndexFunc(b.hub.received(id), func(event nodelink.AgentEvent) bool { return event.Kind == "prompt" })]
			if prompt.Text != "say ready\nopen" || !slices.Equal(prompt.Attachments, []string{shot.ID, text.ID}) {
				t.Fatalf("the prompt is %+v", prompt)
			}
			if asked := b.hub.requests(); len(asked) != 0 {
				t.Fatalf("the agent asked for %+v", asked)
			}

			second := []byte("GIF89a another private picture")
			moving := b.hub.contents.add("private.gif", "image/gif", second)
			if err := b.sendWith(id, "message-1", "", moving); err != nil {
				t.Fatal(err)
			}
			b.waitForMessage(id, agenttest.Seen(strings.Replace(seen, "png", "gif", 1), second))
			b.wantOnlyInItsFolder(id, folder, shot.ID, text.ID, moving.ID)
			if strings.Contains(b.log.String(), "private") {
				t.Fatal("the log holds the name of an attachment")
			}
		})
	}
}

func (b *bench) wantOnlyInItsFolder(sessionID, project string, ids ...string) {
	b.t.Helper()
	if entries, err := os.ReadDir(project); err != nil || slices.ContainsFunc(entries, func(entry fs.DirEntry) bool { return !strings.HasSuffix(entry.Name(), ".used") }) {
		b.t.Fatalf("the project holds %v, %v", entries, err)
	}
	stored := b.storedAttachments()
	if len(stored) != len(ids) {
		b.t.Fatalf("stored %q", stored)
	}
	for _, path := range stored {
		if !slices.ContainsFunc(ids, func(id string) bool { return strings.HasPrefix(path, filepath.Join(sessionID, id)+"/") }) {
			b.t.Fatalf("%q is no place for an attachment", path)
		}
		for current := path; current != "."; current = filepath.Dir(current) {
			information, err := os.Stat(filepath.Join(b.attachmentFolder(), current))
			if err != nil {
				b.t.Fatal(err)
			}
			if information.Mode().Perm()&0o077 != 0 {
				b.t.Fatalf("others may use %s: %s", current, information.Mode())
			}
		}
	}
}

func TestAnAgentReadsOnlyTheFilesOfItsOwnSessionUnasked(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	other := b.hub.contents.add("other.txt", "text/plain", []byte("other"))
	stranger, err := b.startWith(b.request("claude", b.computer.Folder("other"), "say ready"), other)
	if err != nil {
		t.Fatal(err)
	}
	b.waitForState(stranger, stateIdle)
	elsewhere := filepath.Join(b.attachmentFolder(), stranger, other.ID, "other.txt")
	b.hub.set(func() {
		b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{}, nil
		}
	})
	own := b.hub.contents.add("own.txt", "text/plain", []byte("own"))
	id, err := b.startWith(b.request("claude", b.computer.Folder("app"), `use Read {"file_path":"`+elsewhere+`"}`), own)
	if err != nil {
		t.Fatal(err)
	}
	b.waitForState(id, stateIdle)
	if asked := b.hub.requests(); len(asked) != 1 || asked[0].SessionID != id || asked[0].Tool != "Read" {
		t.Fatalf("the agent asked for %+v", asked)
	}
	inside := filepath.Join(b.attachmentFolder(), id, own.ID, "own.txt")
	if err := b.sendWith(id, "message-1", `use Edit {"file_path":"`+inside+`"}`); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the agent asks before it writes there", func() bool {
		asked := b.hub.requests()
		return len(asked) == 2 && asked[1].Tool == "Edit"
	})
}

func TestABrokenDownloadStartsNothing(t *testing.T) {
	t.Parallel()
	b := startBench(t, func(executor *Executor) { executor.timing.idle = time.Minute })
	b.executor.attachments.silent = 100 * time.Millisecond
	content := bytes.Repeat([]byte("picture"), 10_000)
	shot := b.hub.contents.add("shot.png", "image/png", content)
	folder := b.computer.Folder("app")
	running := b.start(b.request("claude", folder, "say ready"))
	b.waitForState(running, stateIdle)
	for name, distort := range map[string]func(ctx context.Context, content []byte) (*http.Response, error){
		"the hub is away": func(context.Context, []byte) (*http.Response, error) { return nil, errors.New("no route") },
		"the hub fails": func(context.Context, []byte) (*http.Response, error) {
			return answerWith(http.StatusInternalServerError, http.NoBody), nil
		},
		"cut short": func(_ context.Context, content []byte) (*http.Response, error) {
			return answerWith(http.StatusOK, bytes.NewReader(content[:9])), nil
		},
		"cut off": func(_ context.Context, content []byte) (*http.Response, error) {
			return answerWith(http.StatusOK, io.MultiReader(bytes.NewReader(content[:9]), iotest.ErrReader(io.ErrUnexpectedEOF))), nil
		},
		"other bytes": func(_ context.Context, content []byte) (*http.Response, error) {
			return answerWith(http.StatusOK, bytes.NewReader(bytes.ToUpper(content))), nil
		},
		"too many bytes": func(_ context.Context, content []byte) (*http.Response, error) {
			return answerWith(http.StatusOK, bytes.NewReader(append(bytes.Clone(content), 'x'))), nil
		},
		"silence": func(ctx context.Context, content []byte) (*http.Response, error) {
			return answerWith(http.StatusOK, io.MultiReader(bytes.NewReader(content[:9]), waiting{ctx})), nil
		},
	} {
		b.hub.contents.behave(distort)
		id, err := b.startWith(b.request("claude", folder, "say hello"), shot)
		if !nodelink.HasCode(err, nodelink.CodeUnavailable) || b.executor.find(id) != nil {
			t.Errorf("%s: a start = %v", name, err)
		}
		if err := b.sendWith(running, "message-1", "say more", shot); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Errorf("%s: a message = %v", name, err)
		}
		if stored := b.storedAttachments(); len(stored) != 0 {
			t.Fatalf("%s: %q stays", name, stored)
		}
	}
	b.hub.contents.behave(nil)
	if err := b.sendWith(running, "message-1", "say more", shot); err != nil {
		t.Fatal(err)
	}
	b.waitForMessage(running, "more")
	if events := outline(b.hub.received(running)); slices.ContainsFunc(events, func(line string) bool { return strings.HasPrefix(line, "error") }) {
		t.Fatalf("events = %q", events)
	}
}

type waiting struct {
	open context.Context
}

func (w waiting) Read([]byte) (int, error) {
	<-w.open.Done()
	return 0, w.open.Err()
}

func TestAnAttachmentThatTheHubNoLongerHasIsNamedAsTheReason(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	gone := b.hub.contents.add("shot.png", "image/png", []byte("picture"))
	gone.ID = uuid.NewString()
	if _, err := b.startWith(b.request("codex", b.computer.Folder("app"), "say hello"), gone); !errors.Is(err, errNotOnTheHub) {
		t.Fatalf("a start = %v", err)
	}
}

func TestTheSameMessageTwiceFetchesItsPictureOnce(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request("claude", b.computer.Folder("app"), "say ready"))
	b.waitForState(id, stateIdle)
	shot := b.hub.contents.add("shot.png", "image/png", []byte("picture"))
	for range 2 {
		if err := b.sendWith(id, "message-1", "say more", shot); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.sendWith(id, "message-2", "say again", shot); err != nil {
		t.Fatal(err)
	}
	b.waitForMessage(id, "again")
	said := 0
	for _, event := range b.hub.received(id) {
		if event.Text == "more" {
			said++
		}
	}
	if served := b.hub.contents.count(); said != 1 || served != 1 {
		t.Fatalf("the agent got the message %d times and the picture was fetched %d times", said, served)
	}
}

func TestAStopEndsAFetchThatWaits(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request("claude", b.computer.Folder("app"), "say ready"))
	b.waitForState(id, stateIdle)
	shot := b.hub.contents.add("shot.png", "image/png", []byte("picture"))
	reached := make(chan struct{})
	b.hub.contents.behave(func(ctx context.Context, _ []byte) (*http.Response, error) {
		close(reached)
		return answerWith(http.StatusOK, waiting{ctx}), nil
	})
	result := make(chan error, 1)
	go func() { result <- b.sendWith(id, "message-1", "say more", shot) }()
	until.Received(t, reached)
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
	if err := until.Received(t, result); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Fatalf("a message to a stopped agent = %v", err)
	}
}

func TestOnlyPlainAttachmentsAreTaken(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	good := b.hub.contents.add("../../../escaped", "text/plain", []byte("notes"))
	folder := b.computer.Folder("app")
	for name, spoil := range map[string]func(attachment *nodelink.AgentAttachment){
		"a path as id": func(attachment *nodelink.AgentAttachment) { attachment.ID = "../../" + attachment.ID },
		"another form": func(attachment *nodelink.AgentAttachment) { attachment.ID = "{" + attachment.ID + "}" },
		"no hash":      func(attachment *nodelink.AgentAttachment) { attachment.SHA256 = "" },
		"no size":      func(attachment *nodelink.AgentAttachment) { attachment.SizeBytes = 0 },
		"too large":    func(attachment *nodelink.AgentAttachment) { attachment.SizeBytes = attachmentLimit + 1 },
	} {
		bad := good
		spoil(&bad)
		if _, err := b.startWith(b.request("claude", folder, "say hello"), bad); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := b.startWith(b.request("claude", folder, "say hello"), slices.Repeat([]nodelink.AgentAttachment{good}, attachmentsAtMost+1)...); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("too many: %v", err)
	}
	if _, err := b.startWith(b.request("claude", folder, "  ")); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("an empty prompt: %v", err)
	}
	id, err := b.startWith(b.request("claude", folder, "say hello"), good)
	if err != nil {
		t.Fatal(err)
	}
	if stored := b.storedAttachments(); !slices.Equal(stored, []string{filepath.Join(id, good.ID, "_.._.._escaped")}) {
		t.Fatalf("stored %q", stored)
	}
}

func TestAttachmentsGoWithTheirSession(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	shot := b.hub.contents.add("shot.png", "image/png", []byte("picture"))
	folder := b.computer.Folder("app")
	var ids []string
	for range 3 {
		id, err := b.startWith(b.request("claude", folder, "say hello"), shot)
		if err != nil {
			t.Fatal(err)
		}
		b.waitForState(id, stateIdle)
		ids = append(ids, id)
	}
	if err := b.call(nodelink.MethodAgentForget, nodelink.AgentForget{SessionID: ids[0]}, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("the attachments of an agent that runs = %v", err)
	}
	for _, id := range ids {
		if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.call(nodelink.MethodAgentForget, nodelink.AgentForget{SessionID: ids[0]}, nil); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "..", ids[1] + "/..", "."} {
		if err := b.call(nodelink.MethodAgentForget, nodelink.AgentForget{SessionID: id}, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Fatalf("forget %q = %v", id, err)
		}
	}
	b.hub.set(func() { b.hub.unneeded = []string{ids[1], "..", uuid.NewString()} })
	b.unlink()
	b.link()
	until.True(t, "the computer forgets what the hub no longer has", func() bool {
		return slices.Equal(b.storedAttachments(), []string{filepath.Join(ids[2], shot.ID, "shot.png")})
	})
	report, _ := b.hub.lastReport()
	if kept := slices.Sorted(slices.Values(report.Kept)); !slices.Equal(kept, slices.Sorted(slices.Values(ids[1:]))) {
		t.Fatalf("the computer reports %q", kept)
	}
}

func TestAFolderThatIsUsedAgainStays(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	compared := time.Now()
	shot := b.hub.contents.add("shot.png", "image/png", []byte("picture"))
	id := uuid.NewString()
	if _, err := b.executor.attachments.collect(t.Context(), id, []nodelink.AgentAttachment{shot}); err != nil {
		t.Fatal(err)
	}
	b.executor.forgetFolders([]string{id}, compared)
	if len(b.storedAttachments()) != 1 {
		t.Fatal("a folder went although it was used after the report")
	}
	b.executor.forgetFolders([]string{id}, time.Now())
	if len(b.storedAttachments()) != 0 {
		t.Fatal("a folder stays although nobody uses it")
	}
}
