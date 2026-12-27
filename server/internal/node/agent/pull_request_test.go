//go:build darwin || linux

package agent

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/github"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheLinesOfAPullRequestComeWithinLimits(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := cloneOf(b.computer, "git@github.com:someone/shop.git")
	long := `@@ -0,0 +1,2000 @@` + strings.Repeat(`\n+`+strings.Repeat("a", 200), 2000)
	b.computer.GitHub(`[{"sha":"1","filename":"new.go","previous_filename":"old.go","status":"renamed","additions":1,"deletions":0,"patch":"@@ -1 +1,2 @@\n one\n+two"},
{"sha":"2","filename":"logo.png","status":"added","additions":0,"deletions":0},{"sha":"3","filename":"huge.json","status":"modified","additions":90000,"deletions":0},
{"sha":"4","filename":"long.txt","status":"added","additions":2000,"deletions":0,"patch":"`+long+`"}]`, 0)
	var found nodelink.AgentPullRequestFiles
	if err := b.call(nodelink.MethodAgentPullRequestFiles, nodelink.AgentPullRequestAsk{Directory: folder, Number: 12}, &found); err != nil {
		t.Fatal(err)
	}
	if len(found.Items) != 4 {
		t.Fatalf("the files are %+v", found)
	}
	moved, picture, huge, cutOff := found.Items[0], found.Items[1], found.Items[2], found.Items[3]
	if moved.Kind != "move" || moved.From != "old.go" || moved.Diff != "@@ -1 +1,2 @@\n one\n+two" {
		t.Errorf("the moved file is %+v", moved)
	}
	if picture.Hidden != nodelink.HiddenBinary || huge.Hidden != nodelink.HiddenLarge {
		t.Errorf("without lines are %q and %q", picture.Hidden, huge.Hidden)
	}
	if shown := int64(strings.Count(cutOff.Diff, "\n")) + 1; len(cutOff.Diff) > fileDiffLimit || cutOff.Omitted == 0 || shown+cutOff.Omitted != 2001 {
		t.Errorf("of the long file %d lines came and %d are left out", shown, cutOff.Omitted)
	}
	if err := b.call(nodelink.MethodAgentPullRequest, nodelink.AgentPullRequestAsk{Directory: folder}, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("without a number the answer is %v", err)
	}
	b.computer.GitHub(`{"data":{"repository":{"pullRequest":null}},"errors":[{"type":"NOT_FOUND"}]}`, 1)
	if err := b.call(nodelink.MethodAgentPullRequest, nodelink.AgentPullRequestAsk{Directory: folder, Number: 99}, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Errorf("a number that nobody has gives %v", err)
	}
}

func TestTheNewestCommentsAreKept(t *testing.T) {
	t.Parallel()
	var found github.Whole
	for range 20 {
		found.Remarks = append(found.Remarks, github.Remark{Author: "early", Body: strings.Repeat("a", remarkLimit)})
	}
	found.Remarks = append(found.Remarks, github.Remark{Author: "last", Body: "Thanks\r\n"})
	remarks := toWholePullRequest(found).Remarks
	if last := remarks[len(remarks)-1]; len(remarks) >= 20 || last.Author != "last" || last.Body != "Thanks" {
		t.Fatalf("%d comments are kept, the last is %+v", len(remarks), last)
	}
}
