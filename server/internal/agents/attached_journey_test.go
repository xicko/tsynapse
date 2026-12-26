//go:build darwin || linux

package agents_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func screenshot(t *testing.T) []byte {
	t.Helper()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewGray(image.Rect(0, 0, 40, 30))); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func (s *system) upload(name string, content []byte) string {
	s.t.Helper()
	request, err := http.NewRequestWithContext(s.t.Context(), http.MethodPost, s.phone.URL+httpx.BasePath+"/agent-attachments?name="+name, bytes.NewReader(content))
	if err != nil {
		s.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/octet-stream")
	response, err := s.phone.Client().Do(request)
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	coretest.WantStatus(s.t, response.StatusCode, http.StatusCreated)
	return coretest.Decode[agents.AgentAttachment](s.t, answer).ID
}

func (s *system) startWith(prompt string, to agents.AgentTarget, attachments ...string) agents.AgentSession {
	s.t.Helper()
	var list agents.AgentSessionList
	body := map[string]any{"prompt": prompt, "targets": []agents.AgentTarget{to}, "attachments": attachments}
	coretest.WantStatus(s.t, s.request(http.MethodPost, "/agent-sessions", body, &list), http.StatusCreated)
	return list.Items[0]
}

func (s *system) hears(id, text string) {
	s.t.Helper()
	until.True(s.t, "the agent says "+text, func() bool { return slices.Contains(messages(s.timeline(id)), text) })
}

func TestAScreenshotFromThePhoneReachesBothAgents(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	settings, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	stored := filepath.Join(settings, "tsynapse")
	shot, notes := screenshot(t), []byte("private notes")
	for provider, mediaType := range map[string]string{"claude": "image/png", "codex": "localImage"} {
		folder := computer.Folder(provider)
		first, second := s.upload("private.png", shot), s.upload("private.txt", notes)
		id := s.startWith("open", target("workshop", provider, folder), first, second).ID
		s.hears(id, agenttest.Seen(mediaType, shot))
		s.hears(id, "private.txt has "+base64.StdEncoding.EncodeToString(notes))
		s.waitForState(id, "idle")

		third := s.upload("private.png", append(screenshot(t), "again"...))
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/messages", map[string]any{"text": "", "attachments": []string{third}}, nil), http.StatusAccepted)
		s.hears(id, agenttest.Seen(mediaType, append(screenshot(t), "again"...)))
		s.waitForState(id, "idle")
		var shown []int
		for _, event := range s.timeline(id) {
			if event.Kind == "prompt" {
				shown = append(shown, len(event.Attachments))
			}
		}
		if !slices.Equal(shown, []int{2, 1}) {
			t.Fatalf("the prompts show %v attachments", shown)
		}
		if entries, err := os.ReadDir(folder); err != nil || slices.ContainsFunc(entries, func(entry os.DirEntry) bool { return strings.Contains(entry.Name(), "private") }) {
			t.Fatalf("the project holds %v, %v", entries, err)
		}
		if !holds(t, stored, "private.png") {
			t.Fatal("the test looks for the pictures in the wrong folder")
		}
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/stop", nil, nil), http.StatusAccepted)
		coretest.WantStatus(t, s.request(http.MethodDelete, "/agent-sessions/"+id, nil, nil), http.StatusNoContent)
		until.True(t, "the computer has no picture any more", func() bool { return !holds(t, stored, "private") })
		if left, err := os.ReadDir(s.folder); err != nil || len(left) != 0 {
			t.Fatalf("%d attachments stay on the hub, %v", len(left), err)
		}
	}
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds the name of an attachment")
	}
}

func holds(t *testing.T, folder, name string) bool {
	t.Helper()
	found := false
	entries, err := os.ReadDir(folder)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, entry := range entries {
		found = found || strings.HasPrefix(entry.Name(), name) || (entry.IsDir() && holds(t, filepath.Join(folder, entry.Name()), name))
	}
	return found
}

func TestAScreenshotWaitsForAComputerThatIsAway(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	stop := s.startNode("workshop", computer)
	id := s.start("say ready", target("workshop", "claude", computer.Folder("app")))[0].ID
	s.waitForState(id, "idle")
	stop()
	until.True(t, "the hub notices", func() bool {
		return !slices.Contains(s.current.Load().fixture.Dependencies.Nodes.WithCapability(nodelink.CapabilityAgent), "workshop")
	})
	shot := s.upload("shot.png", screenshot(t))
	s.sayLater(id, shot)
	s.stopHub()
	s.startHub()
	s.startNode("workshop", computer)
	s.hears(id, agenttest.Seen("image/png", screenshot(t)))
}

func (s *system) sayLater(id, attachment string) {
	s.t.Helper()
	encoded := strings.NewReader(`{"text":"","attachments":["` + attachment + `"]}`)
	request, err := http.NewRequestWithContext(s.t.Context(), http.MethodPost, s.phone.URL+httpx.BasePath+"/agent-sessions/"+id+"/messages", encoded)
	if err != nil {
		s.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "message-1")
	response, err := s.phone.Client().Do(request)
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	answer, err := io.ReadAll(response.Body)
	if err != nil || !coretest.Decode[agents.SentMessage](s.t, answer).Queued {
		s.t.Fatalf("the message does not wait: %s, %v", answer, err)
	}
}

type olderExecutor struct {
	node.Executor
}

func (e olderExecutor) Handlers(caller node.Caller) map[string]nodelink.Handler {
	handlers := e.Executor.Handlers(caller)
	maps.DeleteFunc(handlers, func(method string, _ nodelink.Handler) bool {
		return slices.Contains([]string{nodelink.MethodAgentStartAttached, nodelink.MethodAgentSendAttached, nodelink.MethodAgentForget, nodelink.MethodAgentStartPlanned}, method)
	})
	return handlers
}

func TestAnOlderNodeSaysThatItCannotTakePictures(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	s.adapt = func(executor node.Executor) node.Executor { return olderExecutor{executor} }
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	folder := computer.Folder("app")
	shot := s.upload("shot.png", screenshot(t))
	refused := s.startWith("say hello", target("workshop", "claude", folder), shot)
	if refused.State != "failed" || !strings.Contains(refused.Failure, "Update it") {
		t.Fatalf("the session is %s: %s", refused.State, refused.Failure)
	}
	id := s.start("say ready", target("workshop", "claude", folder))[0].ID
	s.waitForState(id, "idle")
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/messages", map[string]any{"text": "say more", "attachments": []string{shot}}, nil), http.StatusConflict)
	coretest.WantStatus(t, s.say(id, "say text"), http.StatusAccepted)
	s.hears(id, "text")
	if slices.Contains(messages(s.timeline(id)), "more") {
		t.Fatal("the text went without its picture")
	}
}
