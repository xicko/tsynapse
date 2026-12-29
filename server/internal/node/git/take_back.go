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
	"strings"
	"time"
)

const isMissing = " missing"

var (
	ErrChangedSince = errors.New("the folder has changed in the meantime")
	ErrStateGone    = errors.New("an old state of the folder is no longer complete")

	errNothingTurned = errors.New("no turn was named")
)

type Return struct {
	Now     Snapshot
	Wanted  Snapshot
	Stays   []Omitted
	Arrived int64
	Commits Commits
}

func (r *Return) IsNothing() bool {
	return r.Now.Tree == r.Wanted.Tree
}

type Turned struct {
	From Snapshot
	To   *Snapshot
}

func (p Program) PlanReturn(ctx context.Context, directory string, baseline Baseline, turns ...Turned) (Return, error) {
	if len(turns) == 0 {
		return Return{}, errNothingTurned
	}
	now, err := p.Snapshot(ctx, directory, baseline)
	if err != nil {
		return Return{}, err
	}
	inside := p.following(directory, baseline).fromTop()
	from, reached := turns[0].From, cmp.Or(turns[len(turns)-1].To, &now)
	turned, between, err := inside.turned(ctx, turns, reached)
	if err != nil {
		return Return{}, asGone(err)
	}
	later, err := inside.between(ctx, reached.Tree, now.Tree)
	if err != nil {
		return Return{}, asGone(err)
	}
	commits, err := p.commitsBetween(ctx, baseline.Folder, from, now)
	if err != nil {
		return Return{}, asGone(err)
	}
	arrived, err := p.touchedBy(ctx, baseline.Folder, commits.elsewhere)
	if err != nil {
		return Return{}, asGone(err)
	}
	plan := Return{Now: now, Commits: commits}
	for _, large := range largeOnes(turns, now) {
		if arrived[baseline.Prefix+large.Path] {
			plan.Arrived++
		} else {
			plan.Stays = append(plan.Stays, large)
		}
	}
	back := slices.DeleteFunc(backwards(turned, later), func(one entry) bool {
		if arrived[one.path] {
			plan.Arrived++
			return true
		}
		reason, stays := reasonToStay(one, baseline.Prefix, slices.Concat(later, between), from.Large, reached.Large, now.Large)
		if stays {
			plan.stay(strings.TrimPrefix(one.path, baseline.Prefix), reason)
		}
		return stays
	})
	ground := newGround(baseline.Top, back)
	back = slices.DeleteFunc(back, func(one entry) bool {
		isTaken := one.isNew() && !one.isGone() && ground.isTaken(one.path)
		if isTaken {
			plan.stay(strings.TrimPrefix(one.path, baseline.Prefix), InTheWay)
		}
		return isTaken
	})
	slices.SortFunc(plan.Stays, byPath)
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
	if !slices.ContainsFunc(r.Stays, func(known Omitted) bool { return known.Path == path }) {
		r.Stays = append(r.Stays, Omitted{Path: path, Why: reason})
	}
}

func (p private) turned(ctx context.Context, turns []Turned, reached *Snapshot) (turned, between []entry, err error) {
	turned, err = p.between(ctx, turns[0].From.Tree, reached.Tree)
	if err != nil || len(turns) == 1 {
		return turned, nil, err
	}
	isTouched := map[string]bool{}
	for index, turn := range turns {
		touched, err := p.between(ctx, turn.From.Tree, cmp.Or(turn.To, reached).Tree)
		if err != nil {
			return nil, nil, err
		}
		for _, one := range touched {
			isTouched[one.path] = true
		}
		if index == 0 || turns[index-1].To == nil {
			continue
		}
		others, err := p.between(ctx, turns[index-1].To.Tree, turn.From.Tree)
		if err != nil {
			return nil, nil, err
		}
		between = append(between, others...)
	}
	return slices.DeleteFunc(turned, func(one entry) bool { return !isTouched[one.path] }), between, nil
}

func largeOnes(turns []Turned, now Snapshot) []Omitted {
	before := turns[0].From.Large
	var stays []Omitted
	for _, turn := range turns {
		for _, file := range withLarge(nil, turn.From.Large, cmp.Or(turn.To, &now).Large) {
			was, wasLarge := before[file.Path]
			is, isLarge := now.Large[file.Path]
			isKnown := slices.ContainsFunc(stays, func(known Omitted) bool { return known.Path == file.Path })
			if !isKnown && (wasLarge != isLarge || !was.isSame(is)) {
				stays = append(stays, Omitted{Path: file.Path, Why: TooLarge})
			}
		}
	}
	return stays
}

func backwards(turned, later []entry) []entry {
	since := map[string]version{}
	for _, one := range later {
		since[one.path] = one.is
	}
	var back []entry
	for _, one := range turned {
		now, isLater := since[one.path]
		if !isLater {
			now = one.is
		}
		if now != one.was {
			back = append(back, entry{path: one.path, was: now, is: one.was})
		}
	}
	return back
}

func reasonToStay(one entry, prefix string, later []entry, large ...map[string]Mark) (Reason, bool) {
	path := strings.TrimPrefix(one.path, prefix)
	switch {
	case slices.ContainsFunc(large, func(marks map[string]Mark) bool { _, isLarge := marks[path]; return isLarge }):
		return TooLarge, true
	case one.was.isModule() || one.is.isModule():
		return OwnRepository, true
	case slices.ContainsFunc(later, func(other entry) bool { return other.path == one.path }):
		return ChangedLater, true
	default:
		return 0, false
	}
}

func (p private) has(ctx context.Context, back []entry) error {
	var wanted strings.Builder
	for _, one := range back {
		if !one.isGone() {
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

func (p private) treeWith(ctx context.Context, tree string, back []entry) (string, error) {
	draft := p.viewing()
	draft.leave()
	defer draft.leave()
	if _, err := draft.run(ctx, nil, "read-tree", tree); err != nil {
		return "", fmt.Errorf("read a state of a folder: %w", err)
	}
	if err := draft.enter(ctx, back); err != nil {
		return "", err
	}
	return draft.writeTree(ctx)
}

func (p Program) Return(ctx context.Context, directory string, baseline Baseline, plan Return) error {
	inside := p.following(directory, baseline).fromTop()
	if _, err := inside.run(ctx, nil, "update-index", "-q", "--refresh", "--ignore-submodules"); err != nil && !isRefusal(err) {
		return fmt.Errorf("compare a folder with its index: %w", err)
	}
	_, err := inside.run(ctx, nil, "read-tree", "-m", "-u", plan.Now.Tree, plan.Wanted.Tree)
	if _, ok := errors.AsType[*failure](err); ok {
		return errors.Join(ErrChangedSince, err)
	}
	return err
}

type ground struct {
	top     string
	leaving map[string]bool
}

func newGround(top string, back []entry) ground {
	leaving := map[string]bool{}
	for _, one := range back {
		if one.isGone() && !one.isNew() {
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
