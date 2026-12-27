package git

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	noMode    = "000000"
	gitlink   = "160000"
	isMissing = " missing"
)

var (
	ErrChangedSince = errors.New("the folder has changed in the meantime")
	ErrStateGone    = errors.New("an old state of the folder is no longer complete")
)

type Reason int

const (
	StaysLarge Reason = iota
	StaysNested
	StaysChangedLater
	StaysInTheWay
)

type Staying struct {
	Path   string
	Reason Reason
}

type Return struct {
	Now    Snapshot
	Wanted Snapshot
	Stays  []Staying
}

func (r Return) IsNothing() bool {
	return r.Now.Tree == r.Wanted.Tree
}

type entry struct {
	mode    string
	content string
}

func (e entry) isThere() bool {
	return e.mode != noMode
}

type step struct {
	path string
	was  entry
	is   entry
}

func (p Program) PlanReturn(ctx context.Context, directory string, baseline Baseline, from Snapshot, to *Snapshot) (Return, error) {
	now, err := p.Snapshot(ctx, directory, baseline)
	if err != nil {
		return Return{}, err
	}
	inside := p.following(directory, baseline).fromTop()
	reached := cmp.Or(to, &now)
	turned, err := inside.steps(ctx, from.Tree, reached.Tree)
	if err != nil {
		return Return{}, asGone(err)
	}
	later, err := inside.steps(ctx, reached.Tree, now.Tree)
	if err != nil {
		return Return{}, asGone(err)
	}
	plan := Return{Now: now, Stays: largeOnes(from.Large, reached.Large, now.Large)}
	back := slices.DeleteFunc(backwards(turned, later), func(one step) bool {
		reason, stays := reasonToStay(one, baseline.Prefix, later, from.Large, reached.Large, now.Large)
		if stays {
			plan.stay(strings.TrimPrefix(one.path, baseline.Prefix), reason)
		}
		return stays
	})
	ground := newGround(baseline.Top, back)
	back = slices.DeleteFunc(back, func(one step) bool {
		isTaken := one.is.isThere() && !one.was.isThere() && ground.isTaken(one.path)
		if isTaken {
			plan.stay(strings.TrimPrefix(one.path, baseline.Prefix), StaysInTheWay)
		}
		return isTaken
	})
	slices.SortFunc(plan.Stays, func(one, other Staying) int { return strings.Compare(one.Path, other.Path) })
	plan.Wanted = Snapshot{Tree: now.Tree, Taken: time.Now().UTC(), Large: now.Large, Nested: now.Nested}
	if len(back) == 0 {
		return plan, nil
	}
	if err := inside.has(ctx, back); err != nil {
		return Return{}, err
	}
	plan.Wanted.Tree, err = inside.treeWith(ctx, now.Tree, back)
	return plan, err
}

func asGone(err error) error {
	var failed *failure
	return errors.Join(err, onlyIf(errors.As(err, &failed), ErrStateGone))
}

func (r *Return) stay(path string, reason Reason) {
	if !slices.ContainsFunc(r.Stays, func(known Staying) bool { return known.Path == path }) {
		r.Stays = append(r.Stays, Staying{Path: path, Reason: reason})
	}
}

func largeOnes(before, after, now map[string]Mark) []Staying {
	var stays []Staying
	for _, file := range withLarge(nil, before, after) {
		was, wasLarge := before[file.Path]
		is, isLarge := now[file.Path]
		if wasLarge != isLarge || !was.isSame(is) {
			stays = append(stays, Staying{Path: file.Path, Reason: StaysLarge})
		}
	}
	return stays
}

func backwards(turned, later []step) []step {
	since := map[string]entry{}
	for _, one := range later {
		since[one.path] = one.is
	}
	var back []step
	for _, one := range turned {
		now, isLater := since[one.path]
		if !isLater {
			now = one.is
		}
		if now != one.was {
			back = append(back, step{path: one.path, was: now, is: one.was})
		}
	}
	return back
}

func reasonToStay(one step, prefix string, later []step, large ...map[string]Mark) (Reason, bool) {
	path := strings.TrimPrefix(one.path, prefix)
	switch {
	case slices.ContainsFunc(large, func(marks map[string]Mark) bool { _, isLarge := marks[path]; return isLarge }):
		return StaysLarge, true
	case one.was.mode == gitlink || one.is.mode == gitlink:
		return StaysNested, true
	case slices.ContainsFunc(later, func(other step) bool { return other.path == one.path }):
		return StaysChangedLater, true
	default:
		return 0, false
	}
}

func (p private) steps(ctx context.Context, from, to string) ([]step, error) {
	if from == to {
		return nil, nil
	}
	output, err := p.run(ctx, nil, "diff-tree", "-r", "-z", "--raw", "--no-renames", "--no-abbrev", from, to)
	if err != nil {
		return nil, fmt.Errorf("compare two states of a folder: %w", err)
	}
	fields := records(output)
	var found []step
	for index := 0; index+1 < len(fields); index += 2 {
		parts := strings.Fields(strings.TrimPrefix(fields[index], ":"))
		if len(parts) != 5 {
			return nil, errors.New("git listed changes in an unknown way")
		}
		found = append(found, step{
			path: fields[index+1], was: entry{mode: parts[0], content: parts[2]}, is: entry{mode: parts[1], content: parts[3]},
		})
	}
	return found, nil
}

func (p private) has(ctx context.Context, back []step) error {
	var wanted strings.Builder
	for _, one := range back {
		if one.is.isThere() {
			wanted.WriteString(one.is.content + "\n")
		}
	}
	output, err := p.run(ctx, []byte(wanted.String()), "cat-file", "--batch-check")
	if err != nil {
		return fmt.Errorf("look for the old content of files: %w", err)
	}
	if strings.Contains(string(output), isMissing) {
		return ErrStateGone
	}
	return nil
}

func (p private) treeWith(ctx context.Context, tree string, steps []step) (string, error) {
	draft := p.viewing()
	draft.leave()
	defer draft.leave()
	if _, err := draft.run(ctx, nil, "read-tree", tree); err != nil {
		return "", fmt.Errorf("read a state of a folder: %w", err)
	}
	var gone, there []string
	for _, one := range steps {
		line := one.is.mode + " " + one.is.content + "\t" + one.path
		if one.is.isThere() {
			there = append(there, line)
		} else {
			gone = append(gone, "0"+strings.TrimPrefix(line, noMode))
		}
	}
	if _, err := draft.run(ctx, joined(slices.Concat(gone, there)), "update-index", "-z", "--index-info"); err != nil {
		return "", fmt.Errorf("put a state of a folder together: %w", err)
	}
	return draft.writeTree(ctx)
}

func (p Program) Return(ctx context.Context, directory string, baseline Baseline, plan Return) error {
	inside := p.following(directory, baseline).fromTop()
	if _, err := inside.run(ctx, nil, "update-index", "-q", "--refresh", "--ignore-submodules"); err != nil && !isRefusal(err) {
		return fmt.Errorf("compare a folder with its index: %w", err)
	}
	_, err := inside.run(ctx, nil, "read-tree", "-m", "-u", plan.Now.Tree, plan.Wanted.Tree)
	var failed *failure
	if errors.As(err, &failed) {
		return errors.Join(ErrChangedSince, err)
	}
	return err
}

type ground struct {
	top     string
	leaving map[string]bool
}

func newGround(top string, back []step) ground {
	leaving := map[string]bool{}
	for _, one := range back {
		if one.was.isThere() && !one.is.isThere() {
			leaving[one.path] = true
		}
	}
	return ground{top: top, leaving: leaving}
}

func (g ground) isTaken(path string) bool {
	parts := strings.Split(path, "/")
	for count := 1; count <= len(parts); count++ {
		place := strings.Join(parts[:count], "/")
		details, err := os.Lstat(filepath.Join(g.top, filepath.FromSlash(place)))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return false
		case err != nil:
			return true
		case details.IsDir() && count < len(parts):
			continue
		case details.IsDir():
			return !g.willBeEmpty(place)
		default:
			return !g.leaves(place, details)
		}
	}
	return false
}

func (g ground) leaves(place string, details fs.FileInfo) bool {
	if g.leaving[place] {
		return true
	}
	for path := range g.leaving {
		if !strings.EqualFold(path, place) {
			continue
		}
		other, err := os.Lstat(filepath.Join(g.top, filepath.FromSlash(path)))
		if err == nil && os.SameFile(details, other) {
			return true
		}
	}
	return false
}

func (g ground) willBeEmpty(folder string) bool {
	err := fs.WalkDir(os.DirFS(g.top), folder, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && !g.leaving[path] {
			return fs.ErrExist
		}
		return err
	})
	return err == nil
}

type Commits struct {
	Made   int64
	Pushed int64
}

func (p Program) CommitsSince(ctx context.Context, baseline Baseline, from Snapshot) (Commits, error) {
	if from.Commit == "" {
		return Commits{}, nil
	}
	made, err := p.countAfter(ctx, baseline.Folder, from.Commit)
	if err != nil || made == 0 {
		return Commits{}, err
	}
	loose, err := p.countAfter(ctx, baseline.Folder, from.Commit, "--remotes")
	return Commits{Made: made, Pushed: made - loose}, err
}

func (p Program) countAfter(ctx context.Context, folder, commit string, excluding ...string) (int64, error) {
	arguments := append([]string{"rev-list", "--count", "--first-parent", "HEAD", "--not", commit}, excluding...)
	output, err := p.read(ctx, call{folder: folder, arguments: arguments})
	if err != nil {
		return 0, fmt.Errorf("count the commits of a turn: %w", err)
	}
	return strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
}
