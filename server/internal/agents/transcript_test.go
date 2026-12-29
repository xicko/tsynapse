package agents

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) exports(id string) (SavedArtifact, string) {
	b.t.Helper()
	response := b.phone.Post("/agent-sessions/" + id + "/export")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	copies := b.fixture.Files.Copies()
	return coretest.Decode[SavedArtifact](b.t, response.Body.Bytes()), string(copies[len(copies)-1].Written)
}

func TestASessionGoesToFilesAsMarkdown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+id, map[string]any{"title": "Fix the cart: 1/2"}).Code, http.StatusOK)
	b.deliver(id,
		nodelink.AgentEvent{Number: 1, Run: 1, Kind: kindPrompt, Text: "fix it\n\n# not a heading"},
		state(2, 1, stateWorking),
		nodelink.AgentEvent{Number: 3, Run: 1, Kind: kindMessage, Text: "I look first.\n\n```go\nfunc main() {"},
		nodelink.AgentEvent{Number: 4, Run: 1, Kind: kindTool, Tool: "Bash", Call: "one", Action: "run", About: "echo `date`", Text: "input"},
		nodelink.AgentEvent{Number: 5, Run: 1, Kind: "result", Call: "one", Text: "\x1b[32mTue\x1b[0m Dec 29\n"},
		nodelink.AgentEvent{Number: 6, Run: 1, Kind: kindTool, Tool: "Edit", Call: "two", Action: "edit", About: "cart.go"},
		nodelink.AgentEvent{Number: 7, Run: 1, Kind: "result", Call: "two", Text: "what the file holds"},
	)
	store := b.request(id, kindQuestion, "Which store?", nodelink.AgentQuestion{Text: "Which store?", Choices: []nodelink.AgentChoice{{Label: "Postgres"}, {Label: "SQLite"}}})
	coretest.WantStatus(t, b.reply(b.phone, store.id, "allow", picked(1)), http.StatusOK)
	plan := b.request(id, kindPlan, "1. Write it")
	coretest.WantStatus(t, b.decide(b.phone, plan.id, "deny", "smaller steps"), http.StatusOK)
	b.deliver(id, nodelink.AgentEvent{Number: 8, Run: 1, Kind: kindMessage, Text: "Done."}, nodelink.AgentEvent{Number: 9, Run: 1, Kind: kindError, Text: "it broke"})

	saved, written := b.exports(id)
	at := b.clock.read().UTC().Format("2006-01-02 15:04") + " UTC"
	wanted := `# Fix the cart: 1/2

- Agent: Claude Code
- Computer: workshop
- Folder: ` + "`" + b.session(id).Directory + "`" + `
- Began: ` + at + `

## You, ` + at + `

> fix it
> ` + `
> # not a heading

## Claude Code, ` + at + `

I look first.

` + "```go\nfunc main() {\n```" + `

- Ran ` + "`` echo `date` ``\n\n  ```\n  Tue Dec 29\n  ```\n" + `
- Edited ` + "`cart.go`" + `

**Question:** Which store?

> SQLite

> **You answered.**

**Plan**

1. Write it

> **You did not approve the plan.**

> smaller steps

Done.

> **Error:** it broke

`
	if written != wanted {
		t.Fatalf("the document is\n%s\nwant\n%s", written, wanted)
	}
	if saved.State != savedState || saved.Name != "Fix the cart: 1/2.md" || saved.FileID == "" {
		t.Fatalf("the hub answers %+v", saved)
	}
	if again, _ := b.exports(id); again.State != existingState {
		t.Fatalf("the same document is there twice: %+v", again)
	}
	b.wantAuditedAs(exportAction, id)
}

func (b *bench) wantAuditedAs(action, target string) {
	b.t.Helper()
	for _, entry := range b.fixture.Audit.Entries() {
		if entry.Action == action && entry.Target == target && entry.Outcome == core.Succeeded {
			return
		}
	}
	b.t.Fatalf("the audit log has %+v", b.fixture.Audit.Entries())
}

func TestADocumentHasTheTaskOfASessionThatSaidNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	if _, written := b.exports(session.ID); !strings.Contains(written, "\n\n> "+session.Prompt+"\n") {
		t.Fatalf("the document is\n%s", written)
	}
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+uuid.NewString()+"/export").Code, http.StatusNotFound)
}

func TestADocumentSpeaksTheLanguageOfTheReader(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	coretest.AnswerIn[SavedArtifact](t, "mn", b.service, http.MethodPost, "/agent-sessions/"+b.startOne().ID+"/export", nil)
	if written := string(b.fixture.Files.Copies()[0].Written); !strings.Contains(written, "## Та, ") {
		t.Fatalf("the document is\n%s", written)
	}
}

func TestAFenceThatStaysOpenIsClosed(t *testing.T) {
	t.Parallel()
	for text, wanted := range map[string]string{
		"plain":                        "plain",
		"```\na\n```":                  "```\na\n```",
		"```go\na":                     "```go\na\n```",
		"~~~\n```\na":                  "~~~\n```\na\n~~~",
		"````\n```\na\n```":            "````\n```\na\n```\n````",
		"```\na\n```\ntext\n```sh\nls": "```\na\n```\ntext\n```sh\nls\n```",
	} {
		if closed := closeFence(text); closed != wanted {
			t.Errorf("%q became %q, want %q", text, closed, wanted)
		}
	}
}

func TestADocumentLeavesOutWhatTheAgentForgot(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.threeMessages()
	b.rewinds(nodelink.AgentRewound{Done: true, Removed: 4})
	if done := b.rewind(id, b.sequenceOf(id, "fix the private bug")); !done.Rewound {
		t.Fatalf("going back gives %+v", done)
	}
	b.deliver(id, wrote(14, "write a test", "e", true), state(15, 1, stateWorking), said(16, "pear"), state(17, 1, stateIdle))

	_, written := b.exports(id)
	for _, gone := range []string{"fix the private bug", "second", "third", "apple", "cherry"} {
		if strings.Contains(written, gone) {
			t.Errorf("the document has %q:\n%s", gone, written)
		}
	}
	for _, left := range []string{"The session went back to an earlier message.", "> write a test", "pear"} {
		if strings.Count(written, left) != 1 {
			t.Errorf("the document does not have %q once:\n%s", left, written)
		}
	}
}

func (b *bench) document(id string) AgentSessionDocument {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/markdown")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentSessionDocument](b.t, response.Body.Bytes())
}

func TestADocumentHasTheShortenedOutputOfEachCommand(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	lines := make([]string, 100)
	for index := range lines {
		lines[index] = fmt.Sprintf("line %d", index+1)
	}
	b.deliver(id,
		nodelink.AgentEvent{Number: 1, Run: 1, Kind: kindTool, Tool: "Bash", Call: "long", Action: "run", About: strings.Repeat("x", 500)},
		nodelink.AgentEvent{Number: 2, Run: 1, Kind: kindTool, Tool: "Bash", Call: "short", Action: "run", About: "cat notes"},
		nodelink.AgentEvent{Number: 3, Run: 1, Kind: "result", Call: "short", Text: "```\nnotes\n```"},
		nodelink.AgentEvent{Number: 4, Run: 1, Kind: "result", Call: "long", Text: strings.Join(lines, "\n")},
	)
	written := b.document(id).Text
	_, steps, _ := strings.Cut(written, "- Ran ")
	wanted := "`" + strings.Repeat("x", 199) + "…`\n\n  ```\n  line 1\n  line 2\n  line 3\n  line 4\n  line 5\n  … 85 more lines …\n  " +
		strings.Join(lines[90:], "\n  ") + "\n  ```\n\n- Ran `cat notes`\n\n  ````\n  ```\n  notes\n  ```\n  ````\n\n"
	if steps != wanted {
		t.Fatalf("the steps are\n%s\nwant\n%s", steps, wanted)
	}
}

func TestADocumentLeavesOutWhatLooksLikeAKey(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	key := "ghp_" + strings.Repeat("a1B2", 9)
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+id, map[string]any{"title": "Use " + key}).Code, http.StatusOK)
	b.deliver(id,
		nodelink.AgentEvent{Number: 1, Run: 1, Kind: kindPrompt, Text: "the key is " + key},
		said(2, "SHOP_PASSWORD=horse-battery"),
		nodelink.AgentEvent{Number: 3, Run: 1, Kind: kindTool, Tool: "Bash", Call: "one", Action: "run", About: "login " + key},
		nodelink.AgentEvent{Number: 4, Run: 1, Kind: "result", Call: "one", Text: "logged in with " + key},
	)
	question := b.request(id, kindQuestion, "Which key?", nodelink.AgentQuestion{Text: "Is it " + key + "?", Choices: []nodelink.AgentChoice{{Label: "No, " + key}}})
	coretest.WantStatus(t, b.reply(b.phone, question.id, "allow", picked(0)), http.StatusOK)

	document := b.document(id)
	if strings.Contains(document.Text+document.Name, key) || strings.Contains(document.Text, "horse-battery") {
		t.Errorf("a key is in %s\n%s", document.Name, document.Text)
	}
	if marks := strings.Count(document.Text, "[left out, looks like a key]"); marks != 7 || document.KeysLeftOut != marks {
		t.Errorf("%d marks are in the document and %d are counted:\n%s", marks, document.KeysLeftOut, document.Text)
	}
	if _, written := b.exports(id); written != document.Text {
		t.Errorf("Files gets another document:\n%s", written)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/"+uuid.NewString()+"/markdown").Code, http.StatusNotFound)
}
