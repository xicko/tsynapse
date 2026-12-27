//go:build darwin || linux

package github

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const onceAsked = `cd "$(dirname "$0")"; case "$2" in graphql) cat >/dev/null; cat question;; *) echo "$@" > arguments; cat > sent; cat answer;; esac`

func ready(rights, pullRequest string) string {
	return `{"data":{"repository":{` + rights + `,"pullRequest":{"number":12,"state":"OPEN","headRefOid":"abc",` + pullRequest + `}}}}`
}

func writing(t *testing.T, question, answer string) (program Program, sent func() string) {
	t.Helper()
	program, folder := standIn(t, onceAsked)
	for name, content := range map[string]string{"question": question, "answer": answer} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return program, func() string {
		arguments, _ := os.ReadFile(filepath.Join(folder, "arguments"))
		body, _ := os.ReadFile(filepath.Join(folder, "sent"))
		return strings.TrimSpace(string(arguments)) + string(body)
	}
}

const (
	writer = `"viewerPermission":"WRITE"`
	clean  = `"mergeStateStatus":"CLEAN"`
)

func TestAMergeNamesTheCommitThatWasRead(t *testing.T) {
	t.Parallel()
	program, sent := writing(t, ready(writer, clean), `{"sha":"def","merged":true,"message":"Pull Request successfully merged"}`)
	if err := program.Merge(t.Context(), shop, 12, "abc", BySquash); err != nil {
		t.Fatal(err)
	}
	if wanted := `api repos/someone/shop/pulls/12/merge --hostname github.com --method PUT --input -{"merge_method":"squash","sha":"abc"}`; sent() != wanted {
		t.Fatalf("GitHub received %s", sent())
	}
}

func TestNothingIsMergedAgainstARule(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		question string
		wanted   Hindrance
	}{
		"a rule that an admin could pass over": {ready(`"viewerPermission":"ADMIN"`, `"mergeStateStatus":"BLOCKED"`), Blocked},
		"a branch that is behind":              {ready(writer, `"mergeStateStatus":"BEHIND"`), Behind},
		"a conflict":                           {ready(writer, `"mergeStateStatus":"DIRTY"`), Conflicts},
		"GitHub is not sure yet":               {ready(writer, `"mergeStateStatus":"UNKNOWN"`), Unknown},
		"a state of tomorrow":                  {ready(writer, `"mergeStateStatus":"NEW"`), Unknown},
		"a draft":                              {ready(writer, clean+`,"isDraft":true`), Draft},
		"a queue":                              {ready(writer, clean+`,"isMergeQueueEnabled":true`), Queue},
		"a login that only reads":              {ready(`"viewerPermission":"READ"`, clean), NoRight},
		"an archive":                           {ready(writer+`,"isArchived":true`, clean), NoRight},
		"a push in between":                    {ready(writer, clean+`,"headRefOid":"new"`), Moved},
		"it is merged already":                 {ready(writer, clean+`,"state":"MERGED"`), Ended},
	} {
		program, sent := writing(t, one.question, `{}`)
		err := program.Merge(t.Context(), shop, 12, "abc", ByCommit)
		if held, isHeld := errors.AsType[*NotDoneError](err); !isHeld || held.Hindrance != one.wanted || sent() != "" {
			t.Errorf("%s gives %v, and GitHub received %q", name, err, sent())
		}
	}
}

func TestARefusalIsToldApartFromSilence(t *testing.T) {
	t.Parallel()
	for answer, wanted := range map[string]NotDoneError{
		`{"message":"Head branch was modified","status":"409"}`:         {Hindrance: Moved},
		`{"message":"Required status check is failing","status":"405"}`: {Hindrance: Refused, Said: "Required status check is failing"},
	} {
		program, _ := writing(t, ready(writer, clean), answer)
		if held, isHeld := errors.AsType[*NotDoneError](program.Merge(t.Context(), shop, 12, "abc", ByCommit)); !isHeld || *held != wanted {
			t.Errorf("%s gives %+v", answer, held)
		}
	}
	for answer, wanted := range map[string]error{
		``: ErrUnreachable,
		`{"message":"Server Error","status":"502"}`:    ErrUnreachable,
		`{"message":"Bad credentials","status":"401"}`: ErrSignedOut,
	} {
		program, _ := writing(t, ready(writer, clean), answer)
		if err := program.Comment(t.Context(), shop, 12, "Thanks"); !errors.Is(err, wanted) {
			t.Errorf("%q gives %v", answer, err)
		}
	}
}

func TestACommentIsSentAsItIs(t *testing.T) {
	t.Parallel()
	program, sent := writing(t, "", `{"id":1,"html_url":"https://github.com/c"}`)
	if err := program.Comment(t.Context(), shop, 12, "--method DELETE\n`$(reboot)` \"yes\""); err != nil {
		t.Fatal(err)
	}
	if wanted := `api repos/someone/shop/issues/12/comments --hostname github.com --method POST --input -{"body":"--method DELETE\n` + "`$(reboot)`" + ` \"yes\""}`; sent() != wanted {
		t.Fatalf("GitHub received %s", sent())
	}
}
