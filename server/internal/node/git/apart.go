package git

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

const (
	anyDate     = "@0 +0000"
	partsOfTree = 3
)

var errMerging = errors.New("git merged two states in an unknown way")

func (p Program) tipsFromElsewhere(ctx context.Context, folder, from, now string, isHere func(commit string) bool) ([]string, error) {
	lines, err := p.lines(ctx, call{folder: folder, arguments: []string{"rev-list", "--topo-order", "--parents", now, "--not", from}})
	if err != nil {
		return nil, err
	}
	var tips []string
	isCovered := map[string]bool{}
	for _, line := range lines {
		commits := strings.Fields(line)
		isElsewhere := !isHere(commits[0])
		if isElsewhere && !isCovered[commits[0]] {
			tips = append(tips, commits[0])
		}
		if isElsewhere || isCovered[commits[0]] {
			for _, parent := range commits[1:] {
				isCovered[parent] = true
			}
		}
	}
	slices.Reverse(tips)
	return tips, nil
}

func (p Program) HeadOf(ctx context.Context, baseline Baseline) (string, error) {
	return p.commitIn(ctx, baseline.Folder)
}

func (p Program) WithoutTheSession(ctx context.Context, directory string, baseline Baseline, from Snapshot, now string) (tree string, err error) {
	if from.Commit == "" || now == "" || from.Commit == now {
		return from.Tree, nil
	}
	moves, err := p.journal(ctx, baseline.Folder)
	if err != nil {
		return "", err
	}
	tips, err := p.tipsFromElsewhere(ctx, baseline.Folder, from.Commit, now, moves.made())
	if err != nil || len(tips) == 0 {
		return from.Tree, err
	}
	inside := p.following(directory, baseline).fromTop()
	theirs, err := inside.withoutRuns(ctx, tips, moves.runsSince(from))
	if err != nil {
		return "", err
	}
	other, err := inside.commitOf(ctx, theirs, tips...)
	if err != nil {
		return "", err
	}
	beginning, err := inside.commitOf(ctx, from.Tree, from.Commit)
	if err != nil {
		return "", err
	}
	return inside.merged(ctx, beginning, other, theirs)
}

func (p private) commitWith(ctx context.Context, tree string, entries []entry, parents ...string) (string, error) {
	changed, err := p.treeWith(ctx, tree, entries)
	if err != nil {
		return "", err
	}
	return p.commitOf(ctx, changed, parents...)
}

func (p private) commitOf(ctx context.Context, tree string, parents ...string) (string, error) {
	arguments := []string{"commit-tree", tree}
	for _, parent := range parents {
		arguments = append(arguments, "-p", parent)
	}
	output, err := p.runWith(ctx, signedBy(unknownName, unknownEmail, anyDate), nil, arguments...)
	if err != nil {
		return "", fmt.Errorf("give a state of a folder a beginning: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func (p private) merged(ctx context.Context, one, other, whenBoth string) (string, error) {
	output := &limitedBuffer{limit: outputLimit}
	merging := call{folder: p.folder, variables: p.variables(), arguments: []string{"merge-tree", "--write-tree", "--name-only", "--no-messages", "-z", one, other}}
	if err := p.program.run(ctx, merging, output); err != nil && !isRefusal(err) {
		return "", fmt.Errorf("merge two states of a folder: %w", err)
	}
	found := records(output.text.Bytes())
	if len(found) == 0 {
		return "", errMerging
	}
	return p.withVersionsOf(ctx, found[0], whenBoth, found[1:])
}

func (p private) withVersionsOf(ctx context.Context, tree, other string, paths []string) (string, error) {
	if len(paths) == 0 {
		return tree, nil
	}
	known, err := p.versionsIn(ctx, other)
	if err != nil {
		return "", err
	}
	entries := make([]entry, 0, len(paths))
	for _, path := range paths {
		entries = append(entries, entry{path: path, is: known.of(path)})
	}
	return p.treeWith(ctx, tree, entries)
}

type versions struct {
	tree  string
	known map[string]version
}

func (v versions) of(path string) version {
	if is, isThere := v.known[path]; isThere {
		return is
	}
	return version{mode: noMode, content: strings.Repeat("0", len(v.tree))}
}

func (p private) versionsIn(ctx context.Context, tree string) (versions, error) {
	output, err := p.run(ctx, nil, "ls-tree", "-r", "-z", "--full-tree", tree)
	if err != nil {
		return versions{}, fmt.Errorf("list a state of a folder: %w", err)
	}
	found := versions{tree: tree, known: map[string]version{}}
	for _, record := range records(output) {
		details, path, _ := strings.Cut(record, "\t")
		parts := strings.Fields(details)
		if len(parts) != partsOfTree {
			return versions{}, errListing
		}
		found.known[path] = version{mode: parts[0], content: parts[2]}
	}
	return found, nil
}

func (p Program) Apart(ctx context.Context, directory string, baseline Baseline, from Snapshot, tree string, to Snapshot) (apart Snapshot, leftOut int64, err error) {
	if tree == from.Tree {
		return from, 0, nil
	}
	inside := p.following(directory, baseline).fromTop()
	theirs, err := inside.pathsBetween(ctx, from.Tree, tree)
	if err != nil {
		return from, 0, err
	}
	apart = from
	apart.Large = maps.Clone(from.Large)
	maps.DeleteFunc(apart.Large, func(path string, _ Mark) bool { return theirs[baseline.Prefix+path] })
	var large []string
	for path, mark := range to.Large {
		if !theirs[baseline.Prefix+path] {
			continue
		}
		if apart.Large == nil {
			apart.Large = map[string]Mark{}
		}
		apart.Large[path] = mark
		large = append(large, baseline.Prefix+path)
	}
	if apart.Tree, err = inside.withVersionsOf(ctx, tree, to.Tree, large); err != nil {
		return from, 0, err
	}
	before, err := inside.pathsBetween(ctx, from.Tree, to.Tree)
	if err != nil {
		return from, 0, err
	}
	now, err := inside.pathsBetween(ctx, apart.Tree, to.Tree)
	if err != nil {
		return from, 0, err
	}
	for path := range before {
		if strings.HasPrefix(path, baseline.Prefix) && !now[path] {
			leftOut++
		}
	}
	return apart, leftOut, nil
}

func (p private) pathsBetween(ctx context.Context, from, to string) (map[string]bool, error) {
	entries, err := p.between(ctx, from, to)
	if err != nil {
		return nil, err
	}
	paths := make(map[string]bool, len(entries))
	for _, one := range entries {
		paths[one.path] = true
	}
	return paths, nil
}
