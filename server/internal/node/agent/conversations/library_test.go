package conversations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudeID = "0c0c0c0c-0000-4000-8000-000000000001"
	codexID1 = "0d0d0d0d-0000-7000-8000-000000000001"
	begun    = "2026-03-05T10:00:00Z"
)

type shelf struct {
	t    *testing.T
	home string
}

func newShelf(t *testing.T) (shelf, *Library) {
	t.Helper()
	home := t.TempDir()
	return shelf{t: t, home: home}, NewLibrary(
		func(provider string) (string, error) { return filepath.Join(home, provider), nil },
		func(folder string) bool { return strings.HasPrefix(folder, "/work/") },
	)
}

func (s shelf) keep(path string, age time.Duration, lines ...any) {
	s.t.Helper()
	path = filepath.Join(s.home, path)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		s.t.Fatal(err)
	}
	var content strings.Builder
	for _, line := range lines {
		if text, isText := line.(string); isText {
			content.WriteString(text)
			continue
		}
		encoder := json.NewEncoder(&content)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(line); err != nil {
			s.t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, []byte(content.String()), 0o600); err != nil {
		s.t.Fatal(err)
	}
	changed := time.Now().Add(-age)
	if err := os.Chtimes(path, changed, changed); err != nil {
		s.t.Fatal(err)
	}
}

func (s shelf) claude(id string, age time.Duration, lines ...any) {
	s.t.Helper()
	s.keep("claude/projects/-work-shop/"+id+suffix, age, lines...)
}

func (s shelf) codex(id string, age time.Duration, lines ...any) {
	s.t.Helper()
	s.keep("codex/sessions/2026/03/05/rollout-2026-03-05T10-00-00-"+id+suffix, age, lines...)
}

type object = map[string]any

func prompt(text string) object {
	return object{"parentUuid": nil, "cwd": "/work/shop", "type": "user", "message": object{"role": "user", "content": text}, "timestamp": begun}
}

func with(line object, more object) object {
	for name, value := range more {
		line[name] = value
	}
	return line
}

func answer(blocks ...object) object {
	return object{"parentUuid": "one", "cwd": "/work/shop", "message": object{"role": "assistant", "content": blocks}, "type": "assistant", "timestamp": begun}
}

func said(text string) object { return object{"type": "text", "text": text} }

func meta(folder string, source any) object {
	return object{"timestamp": begun, "type": "session_meta", "payload": object{"id": codexID1, "cwd": folder, "source": source}}
}

func event(kind, item string, payload object) object {
	return object{"timestamp": begun, "type": kind, "payload": with(payload, object{"type": item})}
}

func find(t *testing.T, library *Library, query string, except ...string) nodelink.AgentFoundConversations {
	t.Helper()
	found, err := library.Find(t.Context(), nodelink.AgentConversationSearch{Query: query, Except: except})
	if err != nil {
		t.Fatalf("search for %q: %v", query, err)
	}
	return found
}

func titles(found nodelink.AgentFoundConversations) []string {
	names := []string{}
	for _, one := range found.Conversations {
		names = append(names, one.Title)
	}
	return names
}

func TestAConversationIsFoundByItsTitleItsFolderAndWhatWasSaid(t *testing.T) {
	t.Parallel()
	shelf, library := newShelf(t)
	shelf.claude(claudeID, time.Hour,
		`{"type":"mode","mode":"default"}`+"\n",
		prompt("Repair the Cart\nand its \"total\""),
		answer(object{"type": "tool_use", "name": "Bash", "input": object{"command": "grep hidden"}}),
		answer(said("The cart was empty, Өдөр сайн")),
		answer(said("Now the CART adds up")),
	)
	shelf.codex(codexID1, 2*time.Hour,
		meta("/work/blog", "cli"),
		event("response_item", "message", object{"role": "user", "content": []object{{"type": "input_text", "text": "injected rules"}}}),
		event("event_msg", "user_message", object{"message": "# Files\n\n## My request for Codex:\nNew colours for the blog"}),
		event("response_item", "function_call", object{"name": "shell", "arguments": "secretly"}),
		event("response_item", "message", object{"role": "assistant", "content": []object{{"type": "output_text", "text": "The header is blue now"}}}),
	)

	cart, blog := "Repair the Cart", "New colours for the blog"
	for query, want := range map[string][]string{
		"REPAIR cart":    {cart},
		"shop":           {cart},
		"work":           {cart, blog},
		"adds up":        {cart},
		"өдөр":           {cart},
		"ӨДӨР сайн":      {cart},
		`"total"`:        {cart},
		"blue header":    {blog},
		"colours":        {blog},
		"hidden":         {},
		"secretly":       {},
		"injected rules": {},
		"blue cart":      {},
	} {
		if got := titles(find(t, library, query)); !slices.Equal(got, want) {
			t.Errorf("%q found %q, want %q", query, got, want)
		}
	}
	hit := find(t, library, "the cart").Conversations[0].Hit
	if hit != nil {
		t.Errorf("a title that holds the words has the hit %+v", hit)
	}
	hit = find(t, library, "cart now").Conversations[0].Hit
	if hit == nil || hit.Kind != nodelink.SaidByAgent || hit.Text != "Now the CART adds up" {
		t.Errorf("the last message with the words is %+v", hit)
	}
	if found := find(t, library, "work", claudeID); !slices.Equal(titles(found), []string{blog}) {
		t.Errorf("without the known one there is %q", titles(found))
	}
}

func TestATitleOfAPersonWinsOverTheOneOfTheAgent(t *testing.T) {
	t.Parallel()
	shelf, library := newShelf(t)
	own := object{"type": "ai-title", "aiTitle": "Cart arithmetic"}
	shelf.claude(claudeID, 0, prompt("fix it"),
		`{"type":"custom-title","customTitle":"The big sale"}`+"\n", `{"type":"ai-title","aiTitle":"Cart arithmetic"}`+"\n")
	shelf.claude("0c0c0c0c-0000-4000-8000-000000000002", time.Hour, prompt("fix it"), own, `{"type":"ai-title","aiTitle":"Blog arithmetic"}`+"\n")
	shelf.codex(codexID1, 2*time.Hour, meta("/work/blog", "cli"), event("event_msg", "user_message", object{"message": "fix it"}))
	shelf.keep("codex/session_index.jsonl", 0, object{"id": codexID1, "thread_name": "old"}, object{"id": codexID1, "thread_name": "Colours of spring"})
	if got, want := titles(find(t, library, "work")), []string{"The big sale", "Blog arithmetic", "Colours of spring"}; !slices.Equal(got, want) {
		t.Errorf("the titles are %q, want %q", got, want)
	}
}

func TestWhatIsNoConversationOfAPersonIsLeftOut(t *testing.T) {
	t.Parallel()
	shelf, library := newShelf(t)
	shelf.claude(claudeID, 0,
		with(prompt("cart of a rule"), object{"isMeta": true}),
		with(prompt("cart of a summary"), object{"isCompactSummary": true}),
		with(prompt("cart of a helper"), object{"isSidechain": true}),
		prompt("<command-name>/review</command-name><command-message>cart is running</command-message><command-args>the shop</command-args>"),
		prompt("<system-reminder>cart</system-reminder>"),
		`{"type":"user","cwd":"/work/shop","message":{"role":"user","content":"cart that is still being writ`,
	)
	shelf.keep("claude/projects/-work-shop/"+claudeID+"/subagents/agent-1.jsonl", 0, prompt("cart"))
	shelf.codex(codexID1, 0, meta("/work/blog", object{"subagent": "review"}), event("event_msg", "user_message", object{"message": "cart"}))
	shelf.keep("claude/projects/-srv-diary/0c0c0c0c-0000-4000-8000-000000000003.jsonl", 0, with(prompt("cart"), object{"cwd": "/srv/diary"}))

	found := find(t, library, "cart")
	if len(found.Conversations) != 0 || found.Elsewhere != 1 || !found.Complete {
		t.Errorf("found %+v", found)
	}
	if got := titles(find(t, library, "review")); !slices.Equal(got, []string{"/review the shop"}) {
		t.Errorf("the command is called %q", got)
	}
	_, err := library.Read(t.Context(), nodelink.AgentConversationWanted{Provider: "claude", Conversation: "0c0c0c0c-0000-4000-8000-000000000003", Limit: 5})
	if !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Errorf("a conversation in a folder that is not for agents answers %v", err)
	}
}

func longConversation(count int) []any {
	lines := []any{prompt("message 0")}
	for index := 1; index < count; index++ {
		output := strings.Repeat("x", index%7*90_000)
		if index == count/2 {
			output = strings.Repeat("y", longestLine)
		}
		lines = append(lines,
			answer(object{"type": "tool_use", "name": "Read"}),
			object{"parentUuid": "one", "type": "user", "message": object{"role": "user", "content": []object{{"type": "tool_result", "content": output}}}},
			answer(said(fmt.Sprintf("message %d", index))),
		)
	}
	return lines
}

func TestReadingInBothDirectionsMeetsEveryMessageOnce(t *testing.T) {
	t.Parallel()
	const count = 60
	shelf, library := newShelf(t)
	shelf.claude(claudeID, 0, longConversation(count)...)
	want := make([]string, count)
	for index := range want {
		want[index] = fmt.Sprintf("message %d", index)
	}
	read := func(wanted nodelink.AgentConversationWanted) nodelink.AgentConversationPart {
		t.Helper()
		wanted.Provider, wanted.Conversation, wanted.Limit = "claude", claudeID, 7
		part, err := library.Read(t.Context(), wanted)
		if err != nil {
			t.Fatal(err)
		}
		return part
	}

	backward, part := []string{}, read(nodelink.AgentConversationWanted{})
	if part.Title != "message 0" || part.Directory != "/work/shop" || part.From != nil {
		t.Errorf("the newest part is described as %+v", part.AgentKeptConversation)
	}
	for {
		texts := []string{}
		for _, one := range part.Said {
			texts = append(texts, one.Text)
			if wantSteps := min(1, one.Position); one.Steps != wantSteps {
				t.Errorf("before %q were %d steps, want %d", one.Text, one.Steps, wantSteps)
			}
		}
		backward = append(texts, backward...)
		if part.Before == nil {
			break
		}
		part = read(nodelink.AgentConversationWanted{Before: *part.Before})
	}
	if !slices.Equal(backward, want) {
		t.Errorf("backward there is %q", backward)
	}

	forward, from := []string{}, new(int64)
	for from != nil {
		part = read(nodelink.AgentConversationWanted{From: from})
		for _, one := range part.Said {
			forward = append(forward, one.Text)
		}
		from = part.From
	}
	if !slices.Equal(forward, want) {
		t.Errorf("forward there is %q", forward)
	}

	hit := find(t, library, "message 41").Conversations[0].Hit
	if part = read(nodelink.AgentConversationWanted{From: &hit.Position}); part.Said[0].Text != "message 41" {
		t.Errorf("a hit opens at %q", part.Said[0].Text)
	}
}

func TestASearchEndsWhenNobodyWaitsForIt(t *testing.T) {
	t.Parallel()
	shelf, library := newShelf(t)
	shelf.claude(claudeID, 0, prompt("cart"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := library.Find(ctx, nodelink.AgentConversationSearch{Query: "cart"}); !errors.Is(err, context.Canceled) {
		t.Errorf("a search that was given up answers %v", err)
	}
}

func TestAComputerWithoutAnyConversationFindsNone(t *testing.T) {
	t.Parallel()
	_, library := newShelf(t)
	if found := find(t, library, "cart"); len(found.Conversations) != 0 || !found.Complete {
		t.Errorf("found %+v", found)
	}
	for _, query := range []string{" ", "a", strings.Repeat("a", nodelink.LongestConversationSearch+1), "a\x00b"} {
		if _, err := library.Find(t.Context(), nodelink.AgentConversationSearch{Query: query}); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%q answers %v", query, err)
		}
	}
}
