//go:build darwin || linux

package github

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const firstAskedThenChanged = `cd "$(dirname "$0")"; cat > received; case "$(cat received)" in *mutation*) mv received sent; cat answer;; *) cat question;; esac`

func changing(t *testing.T, question, answer string) (program Program, sent func() string) {
	t.Helper()
	program, folder := standIn(t, firstAskedThenChanged)
	for name, content := range map[string]string{"question": question, "answer": answer} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return program, func() string {
		body, _ := os.ReadFile(filepath.Join(folder, "sent"))
		return string(body)
	}
}

const (
	blocked = `"mergeStateStatus":"BLOCKED"`
	offered = `,"id":"PR_1","viewerCanEnableAutoMerge":true`
	changed = `{"data":{"change":{"clientMutationId":null}}}`
)

func TestGitHubMergesTheCommitThatWasReadLater(t *testing.T) {
	t.Parallel()
	program, sent := changing(t, ready(writer, blocked+offered), changed)
	if err := program.MergeLater(t.Context(), shop, 12, "abc", BySquash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(sent(), `"variables":{"input":{"pullRequestId":"PR_1","expectedHeadOid":"abc","mergeMethod":"SQUASH"}}}`) || !strings.Contains(sent(), " enablePullRequestAutoMerge(") {
		t.Fatalf("GitHub received %s", sent())
	}
}

func TestGitHubIsNotAskedToMergeLaterWhatItMayNot(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		question string
		wanted   Hindrance
	}{
		"nothing holds it back":           {ready(writer, clean+offered), Unknown},
		"a draft":                         {ready(writer, blocked+offered+`,"isDraft":true`), Draft},
		"a push in between":               {ready(writer, blocked+offered+`,"headRefOid":"new"`), Moved},
		"a repository that has it off":    {ready(writer, blocked), Refused},
		"a login that only reads":         {ready(`"viewerPermission":"READ"`, blocked+offered), NoRight},
		"it was merged in the meantime":   {ready(writer, blocked+offered+`,"state":"MERGED"`), Ended},
		"a conflict that nobody solves":   {ready(writer, `"mergeStateStatus":"DIRTY"`+offered), Conflicts},
		"a queue that GitHub alone fills": {ready(writer, blocked+offered+`,"isMergeQueueEnabled":true`), Queue},
	} {
		program, sent := changing(t, one.question, changed)
		err := program.MergeLater(t.Context(), shop, 12, "abc", ByCommit)
		if held, isHeld := errors.AsType[*NotDoneError](err); !isHeld || held.Hindrance != one.wanted || sent() != "" {
			t.Errorf("%s gives %v, and GitHub received %q", name, err, sent())
		}
	}
}

func TestAMergeForLaterIsTakenBack(t *testing.T) {
	t.Parallel()
	waiting := offered + `,"autoMergeRequest":{"enabledAt":"2026-05-01T10:00:00Z"}`
	program, sent := changing(t, ready(writer, blocked+waiting), changed)
	if err := program.MergeNever(t.Context(), shop, 12); err != nil || !strings.HasSuffix(sent(), `"variables":{"input":{"pullRequestId":"PR_1"}}}`) {
		t.Fatalf("GitHub received %s, %v", sent(), err)
	}
	for name, question := range map[string]string{
		"GitHub has none":      ready(writer, blocked+offered),
		"it is already merged": ready(writer, blocked+waiting+`,"state":"MERGED"`),
	} {
		program, sent := changing(t, question, changed)
		if err := program.MergeNever(t.Context(), shop, 12); err != nil || sent() != "" {
			t.Errorf("when %s, GitHub received %q, %v", name, sent(), err)
		}
	}
}

func TestWhatGitHubSaysToAChangeIsKept(t *testing.T) {
	t.Parallel()
	refused := `{"data":{"change":null},"errors":[{"type":"UNPROCESSABLE","message":"Pull request is in clean status"}]}`
	program, _ := changing(t, ready(writer, blocked+offered), refused)
	held, isHeld := errors.AsType[*NotDoneError](program.MergeLater(t.Context(), shop, 12, "abc", ByCommit))
	if !isHeld || *held != (NotDoneError{Hindrance: Refused, Said: "Pull request is in clean status"}) {
		t.Errorf("a refusal gives %+v", held)
	}
	for answer, wanted := range map[string]error{
		``:   ErrUnreachable,
		`{}`: ErrUnreachable,
		`{"message":"Bad credentials","status":"401"}`: ErrSignedOut,
	} {
		program, _ := changing(t, ready(writer, blocked+offered), answer)
		if err := program.MergeLater(t.Context(), shop, 12, "abc", ByCommit); !errors.Is(err, wanted) {
			t.Errorf("%q gives %v", answer, err)
		}
	}
}
