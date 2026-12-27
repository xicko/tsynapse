package git

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

const (
	mostRuns   = 100
	mostRounds = 8
)

type run struct {
	last   string
	before string
}

func (j journal) runsSince(from Snapshot) []run {
	var runs []run
	began := from.Taken.Unix()
	for _, move := range j {
		if move.at < began || move.at == began && move.commit == from.Commit {
			break
		}
		if !move.isMade || len(move.parents) != 1 {
			continue
		}
		if last := len(runs) - 1; last >= 0 && runs[last].before == move.commit {
			runs[last].before = move.parents[0]
			continue
		}
		runs = append(runs, run{last: move.commit, before: move.parents[0]})
	}
	return runs[:min(len(runs), mostRuns)]
}

func (p private) withoutRuns(ctx context.Context, tips []string, runs []run) (tree string, err error) {
	if tree, err = p.program.answers(ctx, p.top, "rev-parse", "--verify", tips[0]+"^{tree}"); err != nil {
		return "", fmt.Errorf("find the files of a commit: %w", err)
	}
	for index, tip := range tips[1:] {
		joined, err := p.commitOf(ctx, tree, tips[:index+1]...)
		if err != nil {
			return "", err
		}
		if tree, err = p.merged(ctx, joined, tip, tip); err != nil {
			return "", err
		}
	}
	steps, err := p.stepsOf(ctx, runs)
	if err != nil {
		return "", err
	}
	for range mostRounds {
		if len(steps) == 0 {
			break
		}
		if tree, err = p.takeOut(ctx, tree, steps); err != nil {
			return "", err
		}
	}
	return tree, nil
}

type step struct {
	last   version
	before version
}

func (p private) stepsOf(ctx context.Context, runs []run) (map[string][]step, error) {
	steps := map[string][]step{}
	if len(runs) == 0 {
		return steps, nil
	}
	var commits, pairs strings.Builder
	for _, run := range runs {
		fmt.Fprintf(&commits, "%s^{tree}\n%s^{tree}\n", run.last, run.before)
	}
	trees, err := p.program.lines(ctx, call{folder: p.folder, variables: p.variables(), input: []byte(commits.String()), arguments: []string{"cat-file", "--batch-check=%(objectname)"}})
	if err != nil {
		return nil, err
	}
	for pair := range slices.Chunk(trees, 2) {
		pairs.WriteString(strings.Join(pair, " ") + "\n")
	}
	output, err := p.run(ctx, []byte(pairs.String()), "diff-tree", "--stdin", "-r", "-z", "--raw", "--no-abbrev", "--no-renames", "--no-ext-diff")
	if err != nil {
		return nil, fmt.Errorf("list what a session changed: %w", err)
	}
	entries, err := entriesOf(withoutHeads(records(output)))
	for _, one := range entries {
		steps[one.path] = append(steps[one.path], step{last: one.was, before: one.is})
	}
	return steps, err
}

func withoutHeads(listed []string) []string {
	listed = listed[:len(listed)/2*2]
	for index := 0; index < len(listed); index += 2 {
		listed[index] = listed[index][strings.LastIndexByte(listed[index], '\n')+1:]
	}
	return listed
}

func (p private) takeOut(ctx context.Context, tree string, steps map[string][]step) (string, error) {
	known, err := p.versionsIn(ctx, tree)
	if err != nil {
		return "", err
	}
	var clear, last, before []entry
	for path, left := range steps {
		now := known.of(path)
		is := now
		for len(left) > 0 && left[0].last == is {
			is, left = left[0].before, left[1:]
		}
		if is != now {
			clear = append(clear, entry{path: path, is: is})
		}
		for len(left) > 1 && left[0].before == left[1].last {
			left[1].last, left = left[0].last, left[1:]
		}
		if len(left) == 0 {
			delete(steps, path)
			continue
		}
		last = append(last, entry{path: path, is: left[0].last})
		before = append(before, entry{path: path, is: left[0].before})
		steps[path] = left[1:]
	}
	if len(clear) > 0 {
		if tree, err = p.treeWith(ctx, tree, clear); err != nil {
			return "", err
		}
	}
	if len(last) == 0 {
		return tree, nil
	}
	return p.threeWay(ctx, tree, last, before)
}

func (p private) threeWay(ctx context.Context, tree string, last, before []entry) (string, error) {
	beginning, err := p.commitWith(ctx, tree, last)
	if err != nil {
		return "", err
	}
	other, err := p.commitWith(ctx, tree, before, beginning)
	if err != nil {
		return "", err
	}
	one, err := p.commitOf(ctx, tree, beginning)
	if err != nil {
		return "", err
	}
	return p.merged(ctx, one, other, tree)
}
