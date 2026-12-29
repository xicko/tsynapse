package tokens

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	conversation = "11111111-1111-4111-8111-111111111111"
	helper       = "22222222-2222-4222-8222-222222222222"
	elsewhere    = "33333333-3333-4333-8333-333333333333"
)

var noon = time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)

type computer struct {
	t    *testing.T
	home string
	book *Book
}

func newComputer(t *testing.T) *computer {
	t.Helper()
	home := t.TempDir()
	return &computer{t: t, home: home, book: NewBook(func(string) (string, error) { return home, nil })}
}

func (c *computer) add(name string, texts ...string) {
	c.t.Helper()
	path := filepath.Join(c.home, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		c.t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		c.t.Fatal(err)
	}
	for _, text := range texts {
		if _, err := file.WriteString(text); err != nil {
			c.t.Fatal(err)
		}
	}
	if err := file.Close(); err != nil {
		c.t.Fatal(err)
	}
}

func (c *computer) want(wanted nodelink.AgentConversation, spans ...nodelink.AgentTokensInSpan) {
	c.t.Helper()
	told, isKept, err := c.book.Count(c.t.Context(), wanted)
	if err != nil || !isKept || !slices.Equal(told, spans) {
		c.t.Fatalf("the book tells %+v (kept %t, %v), want %+v", told, isKept, err, spans)
	}
}

func in(at time.Time, input, cacheWrite, cacheRead, output int64) nodelink.AgentTokensInSpan {
	return nodelink.AgentTokensInSpan{At: at, AgentTokens: nodelink.AgentTokens{Input: input, CacheWrite: cacheWrite, CacheRead: cacheRead, Output: output}}
}

func answered(id string, at time.Time, output int) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"id":%q,"content":[],"usage":{"input_tokens":2,"cache_creation_input_tokens":30,"cache_read_input_tokens":400,"output_tokens":%d}}}`+"\n",
		at.Format(time.RFC3339Nano), id, output)
}

func responded(thread, id string, at time.Time) string {
	return fmt.Sprintf(`{"timestamp":%q,"type":"token_usage_record","payload":{"thread_id":%q,"response_id":%q,"usage":{"input_tokens":1000,"cached_input_tokens":700,"cache_write_input_tokens":100,"output_tokens":50}}}`+"\n",
		at.Format(time.RFC3339Nano), thread, id)
}

func TestClaudeCountsEachRequestOnceWithHelpersAndSummaries(t *testing.T) {
	t.Parallel()
	c := newComputer(t)
	main, wanted := "projects/-work-app/"+conversation+".jsonl", nodelink.AgentConversation{Provider: "claude", Conversation: conversation}
	if _, isKept, err := c.book.Count(t.Context(), wanted); isKept || err != nil {
		t.Fatalf("a conversation without a file is kept %t, %v", isKept, err)
	}
	c.add(main,
		`{"type":"user","timestamp":"2026-12-25T12:00:00Z","message":{"content":"tell me about \"usage\""}}`+"\n",
		answered("one", noon.Add(time.Minute), 1), answered("one", noon.Add(time.Minute), 5),
		answered("two", noon.Add(20*time.Minute), 7),
	)
	c.add("projects/-work-app/"+conversation+"/subagents/agent-a.jsonl", answered("three", noon.Add(21*time.Minute), 9))
	c.add("projects/-work-app/"+conversation+"/subagents/model-calls/calls.jsonl.record",
		`{"type":"attachment","timestamp":"2026-12-25T12:46:00Z","attachment":{"came":{"requestId":"four","usage":{"input_tokens":1,"cache_creation_input_tokens":0,"cache_read_input_tokens":90,"output_tokens":8}}}}`+"\n")
	c.add("projects/-work-app/"+elsewhere+".jsonl", answered("five", noon, 1000))
	c.want(wanted, in(noon, 2, 30, 400, 5), in(noon.Add(15*time.Minute), 4, 60, 800, 16), in(noon.Add(45*time.Minute), 1, 0, 90, 8))

	next := answered("six", noon.Add(time.Hour), 3)
	c.add(main, next[:40])
	c.want(wanted, in(noon, 2, 30, 400, 5), in(noon.Add(15*time.Minute), 4, 60, 800, 16), in(noon.Add(45*time.Minute), 1, 0, 90, 8))
	c.add(main, next[40:])
	c.want(wanted, in(noon, 2, 30, 400, 5), in(noon.Add(15*time.Minute), 4, 60, 800, 16), in(noon.Add(45*time.Minute), 1, 0, 90, 8), in(noon.Add(time.Hour), 2, 30, 400, 3))
}

func TestAForkOfClaudeDoesNotCountWhatItCopied(t *testing.T) {
	t.Parallel()
	c := newComputer(t)
	forkedAt := noon.Add(3 * time.Minute)
	c.add("projects/-work-app/"+conversation+".jsonl", answered("copied", noon, 5), answered("own", noon.Add(4*time.Minute), 6))
	c.want(nodelink.AgentConversation{Provider: "claude", Conversation: conversation, Since: &forkedAt}, in(noon, 2, 30, 400, 6))
}

func TestAConversationThatWasWrittenAnewIsReadAnew(t *testing.T) {
	t.Parallel()
	c := newComputer(t)
	main, wanted := "projects/-work-app/"+conversation+".jsonl", nodelink.AgentConversation{Provider: "claude", Conversation: conversation}
	c.add(main, answered("one", noon, 5), answered("two", noon, 5))
	c.want(wanted, in(noon, 4, 60, 800, 10))
	if err := os.Truncate(filepath.Join(c.home, filepath.FromSlash(main)), 0); err != nil {
		t.Fatal(err)
	}
	c.add(main, answered("two", noon, 5))
	c.want(wanted, in(noon, 2, 30, 400, 5))
}

func TestCodexCountsItsThreadAndItsHelpersAndNoCopies(t *testing.T) {
	t.Parallel()
	c := newComputer(t)
	c.add("sessions/2026/12/25/rollout-2026-12-25T12-00-00-"+conversation+".jsonl",
		responded(elsewhere, "copied", noon), `{"timestamp":"2026-12-25T12:01:00Z","type":"event_msg","payload":{"type":"token_count"}}`+"\n", responded(conversation, "own", noon))
	c.add("sessions/2026/12/25/rollout-2026-12-25T12-05-00-"+helper+".jsonl", responded(conversation, "own", noon), responded(helper, "helped", noon))
	c.add("sessions/2026/12/25/rollout-2026-12-25T12-00-00-"+elsewhere+".jsonl", responded(elsewhere, "copied", noon))
	c.want(nodelink.AgentConversation{Provider: "codex", Conversation: conversation, Helpers: []string{helper}}, in(noon, 400, 200, 1400, 100))
}

func TestCodexCountsAConversationThatWentBack(t *testing.T) {
	t.Parallel()
	c := newComputer(t)
	c.add("sessions/2026/12/25/rollout-2026-12-25T12-00-00-"+conversation+".jsonl", responded(conversation, "one", noon), responded(conversation, "taken out", noon))
	c.add("sessions/2026/12/25/rollout-2026-12-25T12-05-00-"+conversation+"_"+elsewhere+".jsonl", responded(conversation, "one", noon), responded(conversation, "after it", noon))
	c.want(nodelink.AgentConversation{Provider: "codex", Conversation: conversation}, in(noon, 600, 300, 2100, 150))
}
