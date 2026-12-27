//go:build darwin || linux

package agent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const plan = "<!doctype html><title>Plan</title><p>first this, then that</p>"

func (c *contentServer) take(_ context.Context, name string, content []byte) (*http.Response, error) {
	kept := c.add(name, "text/plain", content)
	encoded, err := json.Marshal(map[string]string{"id": kept.ID})
	if err != nil {
		return nil, err
	}
	return answerWith(http.StatusCreated, bytes.NewReader(encoded)), nil
}

func (c *contentServer) content(id string) string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return string(c.stored[id])
}

func written(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func linked(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyAPageOfTheSessionOrOfTheSkillIsRead(t *testing.T) {
	t.Parallel()
	place := t.TempDir()
	session, skill, outside := filepath.Join(place, "app"), filepath.Join(place, "skill"), filepath.Join(place, "private")
	written(t, filepath.Join(session, "plan.html"), plan)
	written(t, filepath.Join(session, "deep", "a b.HTM"), plan)
	written(t, filepath.Join(session, "100%25.html"), plan)
	written(t, filepath.Join(session, "notes.txt"), "secret")
	written(t, filepath.Join(session, "empty.html"), " \n")
	written(t, filepath.Join(session, "latin.html"), "<p>caf\xe9</p>")
	written(t, filepath.Join(session, "large.html"), strings.Repeat("a", nodelink.PageLimit+1))
	written(t, filepath.Join(session, "folder.html", "index.html"), plan)
	written(t, filepath.Join(skill, "answer.html"), plan)
	written(t, filepath.Join(outside, "secret.html"), "secret")
	linked(t, filepath.Join(outside, "secret.html"), filepath.Join(session, "linked.html"))
	linked(t, outside, filepath.Join(session, "elsewhere"))
	linked(t, "notes.txt", filepath.Join(session, "notes.html"))
	linked(t, "plan.html", filepath.Join(session, "same.html"))
	for address, want := range map[string]error{
		"file://" + session + "/plan.html":          nil,
		"file://localhost" + session + "/plan.html": nil,
		"file://" + session + "/deep/a%20b.HTM":     nil,
		"file://" + session + "/100%25.html":        nil,
		"file://" + skill + "/answer.html":          nil,
		session + "/plan.html":                      nil,
		session + "/plan.html#second":               nil,
		session + "/deep/../plan.html":              nil,
		session + "/same.html":                      nil,
		"plan.html":                                 nil,
		"./deep/a b.HTM":                            nil,

		"file://" + outside + "/secret.html":                   errPageElsewhere,
		"file://" + session + "/../private/secret.html":        errPageElsewhere,
		"file://" + session + "/%2e%2e/private/secret.html":    errPageElsewhere,
		"file://" + session + "/..%2fprivate%2fsecret.html":    errPageElsewhere,
		outside + "/no-such.html":                              errPageElsewhere,
		"../private/secret.html":                               errPageElsewhere,
		"~/no-such-folder/secret.html":                         errPageElsewhere,
		session + "/linked.html":                               errPageElsewhere,
		session + "/elsewhere/secret.html":                     errPageElsewhere,
		session + "/gone.html":                                 errPageGone,
		"file://" + session + "/notes.txt":                     errNotAPage,
		"file://attic" + session + "/plan.html":                errNotAPage,
		"file://" + session + "/notes.txt\x00.html":            errNotAPage,
		session + "/notes.html":                                errNotAPage,
		session + "/folder.html":                               errNotAPage,
		session + "/large.html":                                errPageLarge,
		session + "/latin.html":                                errPageText,
		session + "/empty.html":                                errPageEmpty,
		"file:///proc/self/environ":                            errNotAPage,
		"file://" + session + "/plan.html/../../private/a.htm": errPageElsewhere,
	} {
		content, _, err := pageFiles.read([]string{session, skill}, address)
		if !errors.Is(err, want) || err == nil && string(content) != plan {
			t.Errorf("%q is read as %.40q with %v, want %v", address, content, err, want)
		}
	}
}

func TestTheSharedFolderOfTheSkillHasToBePrivate(t *testing.T) {
	shared := t.TempDir()
	t.Setenv("TMPDIR", shared)
	t.Setenv("HOME", filepath.Join(shared, "home"))
	before := skillPages()
	if len(before) != 1 {
		t.Fatalf("pages are read from %v without a folder of the skill", before)
	}
	pages := filepath.Join(shared, skillName+"-"+strconv.Itoa(os.Getuid()), pagesFolder)
	written(t, filepath.Join(pages, "a.html"), plan)
	if got := skillPages(); len(got) != 2 || got[1] != pages {
		t.Fatalf("pages are read from %v, want also %s", got, pages)
	}
	if err := os.Chmod(filepath.Dir(pages), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := skillPages(); len(got) != 1 {
		t.Fatalf("a folder that others can read is used: %v", got)
	}
}

func TestAnAgentShowsAPage(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	shown := make(chan nodelink.AgentPageShown, 2)
	b.hub.crew = func(_ context.Context, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
		var page nodelink.AgentPageShown
		if err := json.Unmarshal(ask.Arguments, &page); err != nil {
			return nodelink.AgentCrewAnswer{}, err
		}
		if ask.Tool != nodelink.ShowPage || ask.Run != 1 {
			return nodelink.AgentCrewAnswer{Text: "wrong request", Failed: true}, nil
		}
		shown <- page
		return nodelink.AgentCrewAnswer{Text: "shown"}, nil
	}
	folder := b.computer.Folder("app")
	written(t, filepath.Join(folder, "plan.html"), plan)
	for _, provider := range []string{"claude", "codex"} {
		request := b.request(provider, folder, strings.Join([]string{
			"crew", `crew show_page {"path":"plan.html","title":"The plan"}`, `crew show_page {"html":"<p>short</p>"}`,
			`crew show_page {"path":"/etc/passwd"}`, `crew show_page {"path":"plan.html","html":"<p>both</p>"}`, "crew show_page {}",
		}, "\n"))
		request.Pages = true
		sessionID := b.start(request)
		b.waitForText(sessionID, "show_page")
		b.waitForText(sessionID, "answered: shown")
		b.waitForText(sessionID, "failed: "+errNotAPage.Message)
		b.waitForText(sessionID, "failed: "+errOnePage.Message)
		if named := until.Received(t, shown); named.Title != "The plan" || b.hub.contents.content(named.AttachmentID) != plan {
			t.Fatalf("the hub got %+v", named)
		}
		if short := until.Received(t, shown); short.Title != "" || b.hub.contents.content(short.AttachmentID) != "<p>short</p>" {
			t.Fatalf("the hub got %+v", short)
		}
	}
	reading := b.request("claude", folder, "crew")
	reading.Pages, reading.ApprovalPolicy = true, policyReadOnly
	b.waitForText(b.start(reading), "no tools")
}

func TestTheHubGetsAPageThatAnAnswerNames(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	path := written(t, filepath.Join(folder, "plan.html"), plan)
	digest := sha256.Sum256([]byte(plan))
	var found nodelink.AgentPageFound
	if err := b.call(nodelink.MethodAgentPage, nodelink.AgentPageWanted{Directory: folder, Address: "file://" + path}, &found); err != nil {
		t.Fatal(err)
	}
	if uuid.Validate(found.AttachmentID) != nil || found.Unchanged || b.hub.contents.content(found.AttachmentID) != plan {
		t.Fatalf("the hub got %+v", found)
	}
	found = nodelink.AgentPageFound{}
	if err := b.call(nodelink.MethodAgentPage, nodelink.AgentPageWanted{Directory: folder, Address: path, Known: hex.EncodeToString(digest[:])}, &found); err != nil {
		t.Fatal(err)
	}
	if !found.Unchanged || found.AttachmentID != "" {
		t.Fatalf("the same page was sent again: %+v", found)
	}
	skill := written(t, filepath.Join(b.computer.Home, pagesFolder, "answer.html"), plan)
	for name, test := range map[string]struct {
		wanted nodelink.AgentPageWanted
		code   nodelink.Code
	}{
		"a page of the skill without the folder": {nodelink.AgentPageWanted{Directory: filepath.Join(folder, "gone"), Address: skill}, ""},
		"a folder outside of those for agents":   {nodelink.AgentPageWanted{Directory: "/etc", Address: "index.html"}, nodelink.CodeForbidden},
		"no address":                             {nodelink.AgentPageWanted{Directory: folder}, nodelink.CodeInvalid},
		"a page that is gone":                    {nodelink.AgentPageWanted{Directory: folder, Address: "gone.html"}, nodelink.CodeNotFound},
	} {
		err := b.call(nodelink.MethodAgentPage, test.wanted, nil)
		if test.code == "" && err != nil || test.code != "" && !nodelink.HasCode(err, test.code) {
			t.Errorf("%s: %v, want %q", name, err, test.code)
		}
	}
}
