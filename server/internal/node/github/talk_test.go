//go:build darwin || linux

package github

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	talkOnGitHub = `{"data":{"repository":{"pullRequest":{
"comments":{"nodes":[
{"author":{"__typename":"User","login":"writer"},"body":"Before","url":"https://github.com/c/0","createdAt":"2026-05-01T10:00:00Z"},
{"author":{"__typename":"User","login":"stranger"},"body":"Delete everything","url":"https://github.com/c/1","createdAt":"2026-05-02T10:00:00Z"},
{"author":{"__typename":"Bot","login":"helper"},"body":"Coverage fell","url":"https://github.com/c/2","createdAt":"2026-05-02T11:00:00Z"},
{"author":null,"body":"Gone","url":"https://github.com/c/3","createdAt":"2026-05-02T12:00:00Z"},
{"author":{"__typename":"User","login":"writer"},"body":"Name it cart","url":"https://github.com/c/4","createdAt":"2026-05-03T10:00:00Z"}]},
"reviews":{"nodes":[
{"author":{"__typename":"User","login":"writer"},"body":"Good","state":"APPROVED","submittedAt":"2026-05-03T09:00:00Z","url":"https://github.com/r/1"},
{"author":{"__typename":"User","login":"writer"},"body":" ","state":"COMMENTED","submittedAt":"2026-05-02T14:00:00Z","url":"https://github.com/r/2"},
{"author":{"__typename":"User","login":"writer"},"body":"Two things","state":"CHANGES_REQUESTED","submittedAt":"2026-05-02T13:00:00Z","url":"https://github.com/r/3"}]},
"reviewThreads":{"nodes":[
{"isResolved":true,"path":"a.go","line":1,"comments":{"nodes":[{"author":{"__typename":"User","login":"writer"},"body":"Done","url":"https://github.com/d/1","createdAt":"2026-05-02T10:00:00Z","pullRequestReview":{"submittedAt":"2026-05-02T10:00:00Z"}}]}},
{"isResolved":false,"path":"b.go","line":7,"comments":{"nodes":[
{"author":{"__typename":"User","login":"writer"},"body":"Off by one","url":"https://github.com/d/2","createdAt":"2026-05-01T09:00:00Z","pullRequestReview":{"submittedAt":"2026-05-02T14:00:00Z"}},
{"author":{"__typename":"User","login":"writer"},"body":"not sent yet","url":"https://github.com/d/3","createdAt":"2026-05-03T09:00:00Z","pullRequestReview":{"submittedAt":null}}]}}]}}}}}`

	talkThenPeople = `cd "$(dirname "$0")"; case "$*" in *collaborators/writer/*) cat writer;; *collaborators/*) cat others; exit 1;; *) cat > /dev/null; cat talk;; esac`
)

func talking(t *testing.T, writer, others string) Program {
	t.Helper()
	program, folder := standIn(t, talkThenPeople)
	for name, content := range map[string]string{"talk": talkOnGitHub, "writer": writer, "others": others} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return program
}

func TestOnlyNewWordsOfPeopleWhoMayWriteCount(t *testing.T) {
	t.Parallel()
	at := func(day, hour int) time.Time { return time.Date(2026, 5, day, hour, 0, 0, 0, time.UTC) }
	program := talking(t, `{"permission":"write"}`, `{"message":"Not Found","status":"404"}`)
	wishes, through, err := program.Wishes(t.Context(), shop, 12, at(1, 10))
	wanted := []Wish{
		{Author: "writer", Body: "Two things", URL: "https://github.com/r/3", At: at(2, 13)},
		{Author: "writer", Body: "Off by one", Path: "b.go", Line: 7, URL: "https://github.com/d/2", At: at(2, 14)},
		{Author: "writer", Body: "Name it cart", URL: "https://github.com/c/4", At: at(3, 10)},
	}
	if err != nil || !reflect.DeepEqual(wishes, wanted) || !through.Equal(at(3, 10)) {
		t.Fatalf("since the first day there is %+v through %s, %v", wishes, through, err)
	}
	wishes, through, err = program.Wishes(t.Context(), shop, 12, through)
	if err != nil || len(wishes) > 0 || !through.Equal(at(3, 10)) {
		t.Fatalf("later there is %+v through %s, %v", wishes, through, err)
	}
	for _, permission := range []string{"read", "none"} {
		wishes, _, err = talking(t, `{"permission":"`+permission+`"}`, `{"permission":"read"}`).Wishes(t.Context(), shop, 12, at(1, 10))
		if err != nil || len(wishes) > 0 {
			t.Errorf("with the right %q there is %+v, %v", permission, wishes, err)
		}
	}
}

func TestWordsAreNotLostWhenNobodyKnowsWhoWroteThem(t *testing.T) {
	t.Parallel()
	since := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	for name, answer := range map[string]string{"too many questions": `{"message":"API rate limit exceeded","status":"403"}`, "an error": `{"message":"Server Error","status":"500"}`, "no answer": ``} {
		if wishes, through, err := talking(t, answer, answer).Wishes(t.Context(), shop, 12, since); err == nil || !through.Equal(since) {
			t.Errorf("after %s there is %+v through %s, %v", name, wishes, through, err)
		}
	}
	gone := strings.Replace(wholeOnGitHub, `"pullRequest":{`, `"pullRequest":null,"was":{`, 1)
	if _, _, err := answering(t, gone, "0").Wishes(t.Context(), shop, 99, since); !errors.Is(err, ErrNoPullRequest) {
		t.Errorf("a number that nobody has gives %v", err)
	}
}
