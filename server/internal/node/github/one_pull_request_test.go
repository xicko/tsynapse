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

const wholeOnGitHub = `{"data":{"repository":{"isPrivate":true,"viewerPermission":"WRITE","viewerDefaultMergeMethod":"SQUASH","pullRequest":{"mergeStateStatus":"UNSTABLE","number":12,"title":"Fix the cart","url":"https://github.com/someone/shop/pull/12","state":"OPEN","baseRefName":"main","headRefName":"fix/cart",
"headRefOid":"abcdef","isCrossRepository":true,"updatedAt":"2026-05-01T10:00:00Z","additions":3,"deletions":1,"changedFiles":2,"body":"It was empty.","author":null,
"commits":{"totalCount":140,"nodes":[{"commit":{"abbreviatedOid":"abc","messageHeadline":"Keep it","committedDate":"2026-05-01T09:00:00Z","author":{"name":"Some One","user":null}}}]},
"head":{"nodes":[{"commit":{"statusCheckRollup":{"contexts":{"checkRunCountsByState":[{"state":"SUCCESS","count":1},{"state":"FAILURE","count":1},{"state":"SKIPPED","count":1}],"statusContextCountsByState":[{"state":"PENDING","count":1}],
"nodes":[{"name":"test","status":"COMPLETED","conclusion":"FAILURE","detailsUrl":"https://github.com/run/1","checkSuite":{"workflowRun":{"workflow":{"name":"Server"}}}},
{"name":"build","status":"COMPLETED","conclusion":"SUCCESS","detailsUrl":"","checkSuite":{"workflowRun":null}},{"name":"deploy","status":"COMPLETED","conclusion":"SKIPPED","checkSuite":null},
{"context":"ci/other","state":"PENDING","targetUrl":"https://ci.example.com"}]}}}}]},
"latestOpinionatedReviews":{"nodes":[{"state":"APPROVED"},{"state":"CHANGES_REQUESTED"}]},
"comments":{"totalCount":1,"nodes":[{"author":{"login":"later"},"body":"Thanks","createdAt":"2026-05-03T10:00:00Z","url":"https://github.com/c"}]},
"reviews":{"totalCount":2,"nodes":[{"author":{"login":"first"},"body":"","state":"CHANGES_REQUESTED","submittedAt":"2026-05-02T10:00:00Z","url":"https://github.com/r","comments":{"totalCount":2}},
{"author":{"login":"first"},"body":"not sent yet","state":"PENDING","submittedAt":null,"url":"","comments":{"totalCount":0}}]}}}}}`

func TestAPullRequestIsReadWhole(t *testing.T) {
	t.Parallel()
	found, err := answering(t, wholeOnGitHub, "0").Read(t.Context(), shop, 12)
	if err != nil {
		t.Fatal(err)
	}
	day := func(day, hour int) time.Time { return time.Date(2026, 5, day, hour, 0, 0, 0, time.UTC) }
	wanted := Whole{
		OpenPullRequest: OpenPullRequest{
			PullRequest: PullRequest{Number: 12, Title: "Fix the cart", URL: "https://github.com/someone/shop/pull/12", State: Open, Base: "main", Checks: Checks{Passed: 2, Failed: 1, Running: 1}},
			Branch:      "fix/cart", ChangedAt: day(1, 10), Added: 3, Removed: 1,
		},
		Head: "abcdef", IsFork: true, Files: 2, Body: "It was empty.",
		Runs: []CheckRun{
			{Name: "Server / test", Outcome: Failed, URL: "https://github.com/run/1"}, {Name: "build", Outcome: Passed},
			{Name: "deploy", Outcome: Skipped}, {Name: "ci/other", Outcome: Running, URL: "https://ci.example.com"},
		},
		Commits: []Commit{{ID: "abc", Title: "Keep it", Author: "Some One", At: day(1, 9)}},
		Remarks: []Remark{
			{Author: "first", Review: ChangesWanted, Lines: 2, URL: "https://github.com/r", At: day(2, 10)},
			{Author: "later", Body: "Thanks", URL: "https://github.com/c", At: day(3, 10)},
		},
		CommitsInAll: 140, RemarksInAll: 3, MergesBy: BySquash, ChangesWanted: 1,
	}
	if !reflect.DeepEqual(found, wanted) {
		t.Fatalf("GitHub told\n%+v, want\n%+v", found, wanted)
	}
	none := `{"data":{"repository":{"pullRequest":null}},"errors":[{"type":"NOT_FOUND"}]}`
	if _, err := answering(t, none, "1").Read(t.Context(), shop, 99); !errors.Is(err, ErrNoPullRequest) {
		t.Fatalf("a number that nobody has gives %v", err)
	}
}

func TestTheFilesOfAPullRequest(t *testing.T) {
	t.Parallel()
	files, err := answering(t, `[{"sha":"1","filename":"new.go","previous_filename":"old.go","status":"renamed","additions":1,"deletions":0,"patch":"@@ -1 +1,2 @@\n one\n+two"},
{"sha":"2","filename":"logo.png","status":"added","additions":0,"deletions":0},{"sha":"`+emptyFile+`","filename":"empty","status":"added","additions":0,"deletions":0}]`, "0").Files(t.Context(), shop, 12)
	if err != nil || len(files) != 3 || files[0].From != "old.go" || files[0].IsBinary() || !files[1].IsBinary() || files[2].IsBinary() {
		t.Fatalf("the files are %+v, %v", files, err)
	}
	for answer, wanted := range map[string]error{
		`{"message":"Bad credentials","status":"401"}`: ErrSignedOut,
		`{"message":"Not Found","status":"404"}`:       ErrNoAccess,
		`{"message":"Server Error","status":"502"}`:    ErrUnreachable,
		`<html>`: ErrUnreachable,
	} {
		if _, err := answering(t, answer, "1").Files(t.Context(), shop, 12); !errors.Is(err, wanted) {
			t.Errorf("%s gives %v", answer, err)
		}
	}
}

func TestAnOddNameOfARepositoryStaysOnePartOfTheAddress(t *testing.T) {
	t.Parallel()
	program, folder := standIn(t, `cd "$(dirname "$0")"; echo "$@" > arguments; exit 4`)
	if _, err := program.Files(t.Context(), Repository{Owner: "../user", Name: "shop?x={owner}#"}, 12); !errors.Is(err, ErrSignedOut) {
		t.Fatal(err)
	}
	arguments, err := os.ReadFile(filepath.Join(folder, "arguments"))
	if err != nil || strings.TrimSpace(string(arguments)) != "api repos/..%2Fuser/shop%3Fx=%7Bowner%7D%23/pulls/12/files?per_page=100 --hostname github.com --method GET" {
		t.Fatalf("the arguments are %s, %v", arguments, err)
	}
}
