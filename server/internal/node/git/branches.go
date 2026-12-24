package git

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	branchesListed = "--count=200"
	localBranches  = "refs/heads/"
	remoteBranches = "refs/remotes/"
	branchFields   = "--format=%(refname)%00%(HEAD)%00%(committerdate:unix)%00%(objectname)"
)

var ErrNoBranch = errors.New("the branch does not exist")

type Branch struct {
	Name    string
	Current bool
	Changed time.Time

	commit string
}

func (p Program) Branches(ctx context.Context, folder string) ([]Branch, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{
		"for-each-ref", "--sort=-committerdate", branchesListed, branchFields, localBranches, remoteBranches,
	}})
	if err != nil {
		return nil, unreadable(err)
	}
	return parseBranches(string(output)), nil
}

func parseBranches(output string) []Branch {
	var branches []Branch
	for line := range strings.Lines(output) {
		fields := strings.Split(strings.TrimRight(line, "\r\n"), "\x00")
		if len(fields) != 4 {
			continue
		}
		name, isLocal := strings.CutPrefix(fields[0], localBranches)
		if !isLocal {
			name = strings.TrimPrefix(fields[0], remoteBranches)
			if strings.HasSuffix(name, "/HEAD") {
				continue
			}
		}
		seconds, _ := strconv.ParseInt(fields[2], 10, 64)
		branches = append(branches, Branch{Name: name, Current: isLocal && fields[1] == "*", Changed: time.Unix(seconds, 0).UTC(), commit: fields[3]})
	}
	return branches
}

func (p Program) commitOf(ctx context.Context, folder, name string) (string, error) {
	for _, space := range []string{localBranches, remoteBranches} {
		output, err := p.read(ctx, call{folder: folder, arguments: []string{"for-each-ref", branchFields, space}})
		if err != nil {
			return "", unreadable(err)
		}
		branches := parseBranches(string(output))
		if index := slices.IndexFunc(branches, func(branch Branch) bool { return branch.Name == name }); index >= 0 {
			return branches[index].commit, nil
		}
	}
	return "", fmt.Errorf("%w in this repository", ErrNoBranch)
}
