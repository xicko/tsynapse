//go:build darwin || linux

package github

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/executabletest"
)

var shop = Repository{Owner: "someone", Name: "shop"}

func standIn(t *testing.T, script string) (Program, string) {
	t.Helper()
	folder := t.TempDir()
	path := filepath.Join(folder, "gh")
	if err := executabletest.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return New(path, []string{"PATH=/usr/bin:/bin", "TSYN_SECRET=only-for-the-node", "GH_DEBUG=api"}), folder
}

func answering(t *testing.T, answer string, code string) Program {
	t.Helper()
	program, folder := standIn(t, `cat >/dev/null; cat "$(dirname "$0")/answer"; exit `+code)
	if err := os.WriteFile(filepath.Join(folder, "answer"), []byte(answer), 0o600); err != nil {
		t.Fatal(err)
	}
	return program
}

func inRepository(own, parent string) string {
	return `{"data":{"repository":{"owner":{"login":"Someone"},"defaultBranchRef":{"name":"main"},"pullRequests":{"nodes":[` + own + `]},"parent":` + parent + `}}}`
}

func pullRequest(number, state, owner string) string {
	return `{"number":` + number + `,"title":"Fix the cart","url":"https://github.com/someone/shop/pull/` + number + `","state":"` + state + `","isDraft":true,"reviewDecision":null,"mergeable":"CONFLICTING","baseRefName":"main","headRepositoryOwner":` + owner + `,"commits":{"nodes":[{"commit":{"statusCheckRollup":null}}]}}`
}

const (
	mine     = `{"login":"someone"}`
	stranger = `{"login":"stranger"}`
)

func TestAPullRequestComesWithItsChecks(t *testing.T) {
	t.Parallel()
	counted := strings.Replace(pullRequest("12", "OPEN", mine), `"statusCheckRollup":null`, `"statusCheckRollup":{"contexts":{
		"checkRunCountsByState":[{"state":"SUCCESS","count":4},{"state":"SKIPPED","count":1},{"state":"TIMED_OUT","count":2},{"state":"IN_PROGRESS","count":1},{"state":"FAILURE","count":0}],
		"statusContextCountsByState":[{"state":"PENDING","count":1},{"state":"ERROR","count":1}]}}`, 1)
	found, err := answering(t, inRepository(counted, "null"), "0").Look(t.Context(), shop, "fix")
	if err != nil {
		t.Fatal(err)
	}
	wanted := PullRequest{
		Number: 12, Title: "Fix the cart", URL: "https://github.com/someone/shop/pull/12", State: Open, Draft: true, Conflicts: true, Base: "main",
		Checks: Checks{Passed: 5, Failed: 3, Running: 2},
	}
	if found.Main != "main" || found.PullRequest == nil || *found.PullRequest != wanted {
		t.Fatalf("GitHub told %+v with %+v", found, found.PullRequest)
	}
}

func TestOnlyThePullRequestOfThisBranchIsShown(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		own, parent string
		number      int64
	}{
		"none":                              {"", "null", 0},
		"a stranger uses the same name":     {pullRequest("3", "OPEN", stranger), "null", 0},
		"the fork of a stranger is gone":    {pullRequest("3", "CLOSED", "null"), "null", 0},
		"the open one before a newer one":   {pullRequest("9", "CLOSED", mine) + "," + pullRequest("7", "OPEN", mine), "null", 7},
		"the last one when none is open":    {pullRequest("9", "MERGED", mine) + "," + pullRequest("7", "CLOSED", mine), "null", 9},
		"from a fork into where it is from": {"", `{"pullRequests":{"nodes":[` + pullRequest("5", "OPEN", stranger) + "," + pullRequest("4", "OPEN", mine) + `]}}`, 4},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			found, err := answering(t, inRepository(one.own, one.parent), "0").Look(t.Context(), shop, "fix")
			if err != nil {
				t.Fatal(err)
			}
			if one.number == 0 && found.PullRequest != nil || one.number != 0 && (found.PullRequest == nil || found.PullRequest.Number != one.number) {
				t.Fatalf("shown is %+v", found.PullRequest)
			}
		})
	}
}

func TestWhyAPullRequestIsNotKnown(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		answer, code string
		wanted       error
	}{
		"nobody signed in":       {"", "4", ErrSignedOut},
		"the login ran out":      {`{"message":"Bad credentials","status":"401"}`, "1", ErrSignedOut},
		"another login":          {`{"data":{"repository":null},"errors":[{"type":"NOT_FOUND"}]}`, "1", ErrNoAccess},
		"too many questions":     {`{"errors":[{"type":"RATE_LIMITED"}]}`, "1", ErrUnreachable},
		"no network":             {"", "1", ErrUnreachable},
		"a page instead of data": {"<html>", "0", ErrUnreachable},
		"a login without checks": {strings.TrimSuffix(inRepository("", "null"), "}") + `,"errors":[{"type":"FORBIDDEN"}]}`, "1", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := answering(t, one.answer, one.code).Look(t.Context(), shop, "fix"); !errors.Is(err, one.wanted) {
				t.Fatalf("the reason is %v", err)
			}
		})
	}
}

func TestANetworkThatHangsIsGivenUp(t *testing.T) {
	t.Parallel()
	program, _ := standIn(t, "exec sleep 60")
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := program.Look(ctx, shop, "fix"); !errors.Is(err, ErrUnreachable) {
		t.Fatalf("the reason is %v", err)
	}
}

func TestTheNameOfABranchIsNeverAnArgument(t *testing.T) {
	t.Parallel()
	program, folder := standIn(t, `cd "$(dirname "$0")"; echo "$@" > arguments; cat > asked; env > environment; exit 4`)
	if _, err := program.Look(t.Context(), shop, "--hostname=evil.example.com"); !errors.Is(err, ErrSignedOut) {
		t.Fatal(err)
	}
	for name, wanted := range map[string]string{"arguments": "api graphql --hostname github.com --input -\n", "asked": `"branch":"--hostname=evil.example.com"`} {
		content, err := os.ReadFile(filepath.Join(folder, name))
		if err != nil || !strings.Contains(string(content), wanted) {
			t.Errorf("the %s are %s, %v", name, content, err)
		}
	}
	environment, err := os.ReadFile(filepath.Join(folder, "environment"))
	if err != nil || strings.Contains(string(environment), "only-for-the-node") || strings.Contains(string(environment), "GH_DEBUG=api") {
		t.Errorf("the environment is %s, %v", environment, err)
	}
}

func TestOnlyRepositoriesOnGitHub(t *testing.T) {
	t.Parallel()
	for address, wanted := range map[string]Repository{
		"github.com/someone/shop":      shop,
		"ssh.github.com/someone/shop":  shop,
		"github.com/someone":           {},
		"github.com/someone/shop/more": {},
		"github.example.com/a/b":       {},
		"":                             {},
	} {
		if found, isThere := RepositoryAt(address); found != wanted || isThere != (wanted != Repository{}) {
			t.Errorf("%q is %+v, %v", address, found, isThere)
		}
	}
}
