//go:build unix

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/database"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/hub"
)

const (
	lastReleaseSetting = "TSYN_TEST_LAST_RELEASE"
	notesPath          = "/notes"
	foldersPath        = "/terminal-folders"
	rulesPath          = "/notification-rules"
)

type contract struct {
	Paths map[string]struct {
		Get *struct {
			Parameters []parameter `json:"parameters"`
		} `json:"get"`
	} `json:"paths"`
	Components struct {
		Schemas map[string]struct {
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"schemas"`
	} `json:"components"`
}

type parameter struct {
	Required bool `json:"required"`
}

func TestTheLastReleaseWorksWithThisOne(t *testing.T) {
	last := os.Getenv(lastReleaseSetting)
	if last == "" {
		t.Skip("pnpm check:last-release builds the program for it")
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	this, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	known := knownTo(t, last)
	settings := hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir())

	stop := startHubProgram(t, settings)
	call(t, http.MethodPost, "http://"+settings.Listen+"/api/v1"+notesPath, `{"body":"written with this version"}`, nil)
	call(t, http.MethodPost, "http://"+settings.Listen+"/api/v1"+rulesPath, `{"kind":"app","pattern":"com.example.whole"}`, nil)
	call(t, http.MethodPost, "http://"+settings.Listen+"/api/v1"+rulesPath, `{"kind":"app","pattern":"com.example.limited","withText":"offer"}`, nil)
	t.Run("its node with this hub", func(t *testing.T) { askThroughNode(t, settings, last, known) })
	stop()

	if refusesTheData(t, settings, last) {
		return
	}
	log := filepath.Join(t.TempDir(), "hub.log")
	output, err := os.Create(log)
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	defer startProgram(t, output, append(environmentOf(settings), "HOME="+t.TempDir()), last, "hub")()
	until.True(t, "the hub of the last release is ready", func() bool { return hub.CheckReady(t.Context(), settings) == nil })
	t.Run("its hub on the data of this one", func(t *testing.T) { askEverything(t, settings, known, log) })
	t.Run("this node with its hub", func(t *testing.T) { askThroughNode(t, settings, this, known) })
}

func refusesTheData(t *testing.T, settings config.Hub, last string) bool {
	t.Helper()
	settings.Environment = config.Production
	migrate := exec.CommandContext(t.Context(), last, "migrate")
	migrate.Env = append(environmentOf(settings), "HOME="+t.TempDir(), "TSYN_ALLOWED_LOGINS=owner@example.com")
	output, err := migrate.CombinedOutput()
	if err == nil {
		return false
	}
	if !strings.Contains(string(output), database.ErrNewer.Error()) {
		t.Fatalf("the last release cannot prepare the database: %v\n%s", err, output)
	}
	t.Logf("the last release refuses this data and says so, as hub.sh back needs it: %s", output)
	return true
}

func contentOf(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func askEverything(t *testing.T, settings config.Hub, known contract, log string) {
	t.Helper()
	questions := known.questions()
	if !slices.Contains(questions, notesPath) {
		t.Fatalf("the last release answers %q", questions)
	}
	for _, path := range questions {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+settings.Listen+"/api/v1"+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		if err := response.Body.Close(); err != nil {
			t.Fatal(err)
		}
		if err != nil || response.StatusCode == http.StatusInternalServerError {
			t.Errorf("GET %s: %s, %v: %s", path, response.Status, err, body)
		}
		if path == notesPath && !strings.Contains(string(body), "written with this version") {
			t.Errorf("the last release does not show the note: %s", body)
		}
		if path == rulesPath && !strings.Contains(string(body), "com.example.whole") {
			t.Errorf("the last release forgot a rule: %s", body)
		}
		if path == rulesPath && !known.has("NotificationRule", "withText") && strings.Contains(string(body), "com.example.limited") {
			t.Errorf("the last release blocks an app of which only messages with one word are blocked: %s", body)
		}
	}
	if t.Failed() {
		t.Log(contentOf(t, log))
	}
}

func knownTo(t *testing.T, executable string) contract {
	t.Helper()
	described, err := exec.CommandContext(t.Context(), executable, "openapi").Output()
	if err != nil {
		t.Fatal(err)
	}
	var known contract
	if err := json.Unmarshal(described, &known); err != nil {
		t.Fatal(err)
	}
	return known
}

func (c contract) has(schema, property string) bool {
	_, isKnown := c.Components.Schemas[schema].Properties[property]
	return isKnown
}

func (c contract) questions() []string {
	var questions []string
	for path, operations := range c.Paths {
		if operations.Get == nil || strings.Contains(path, "{") {
			continue
		}
		if !slices.ContainsFunc(operations.Get.Parameters, func(asked parameter) bool { return asked.Required }) {
			questions = append(questions, path)
		}
	}
	slices.Sort(questions)
	return questions
}

func askThroughNode(t *testing.T, settings config.Hub, executable string, known contract) {
	t.Helper()
	home, folder := t.TempDir(), t.TempDir()
	wanted := filepath.Join(folder, "made-by-the-test")
	if err := os.Mkdir(wanted, 0o700); err != nil {
		t.Fatal(err)
	}
	address := "http://" + settings.Listen
	startProgram(t, t.Output(), []string{
		"HOME=" + home, "TSYN_HUB_URL=" + address, "TSYN_NODE_CAPABILITIES=wake,files,terminal",
		"TSYN_RECEIVE_DIR=" + folder, "TSYN_TAILSCALE_SOCKET=" + settings.TailscaleSocket,
	}, executable, "node")
	var id string
	until.True(t, "the node is linked", func() bool {
		var nodes struct {
			Items []struct {
				linkedNode

				ID string `json:"id"`
			} `json:"items"`
		}
		if err := json.Unmarshal(call(t, http.MethodGet, address+"/api/v1/nodes", "", nil), &nodes); err != nil {
			t.Fatal(err)
		}
		if len(nodes.Items) != 1 || !nodes.Items[0].Connected || !slices.Contains(nodes.Items[0].Capabilities, "terminal") {
			return false
		}
		id = nodes.Items[0].ID
		return true
	})
	if _, isKnown := known.Paths[foldersPath]; !isKnown {
		return
	}
	question := url.Values{"nodeId": {id}, "prefix": {filepath.Join(folder, "made")}}
	if found := call(t, http.MethodGet, address+"/api/v1"+foldersPath+"?"+question.Encode(), "", nil); !strings.Contains(string(found), wanted) {
		t.Errorf("the computer names the folders %s", found)
	}
}
