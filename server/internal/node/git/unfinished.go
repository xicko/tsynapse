package git

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	emptyTree       = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
	emptyLongerTree = "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321"

	tipFields = "--format=%(refname)%00%(objectname)%00%(committerdate:unix)%00%(upstream)"
)

type Tip struct {
	Name        string
	Commit      string
	CommittedAt time.Time
	WasPushed   bool
}

type Tips struct {
	HasRemote bool
	Unpushed  []Tip
}

type Uncommitted struct {
	Files     int64
	ChangedAt time.Time
	Mark      string
}

func (p Program) Tips(ctx context.Context, folder string) (Tips, error) {
	remotes, err := p.remotes(ctx, folder)
	if err != nil {
		return Tips{}, err
	}
	tips := Tips{HasRemote: len(remotes) > 0}
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"for-each-ref", "--sort=-committerdate", tipFields, localBranches, remoteBranches}})
	if err != nil {
		return Tips{}, unreadable(err)
	}
	branches := parseTips(string(output))
	if !tips.HasRemote {
		tips.Unpushed = branches
		return tips, nil
	}
	output, err = p.read(ctx, call{folder: folder, arguments: []string{"rev-list", "--branches", "--not", "--remotes"}})
	if err != nil {
		return Tips{}, fmt.Errorf("look for commits that are not pushed: %w", err)
	}
	unpushed := map[string]bool{}
	for commit := range strings.Lines(string(output)) {
		unpushed[strings.TrimSpace(commit)] = true
	}
	for _, branch := range branches {
		if unpushed[branch.Commit] {
			tips.Unpushed = append(tips.Unpushed, branch)
		}
	}
	return tips, nil
}

func parseTips(output string) []Tip {
	var tips []Tip
	var followed []string
	remote := map[string]bool{}
	for line := range strings.Lines(output) {
		fields := strings.Split(strings.TrimRight(line, "\r\n"), "\x00")
		if len(fields) != 4 {
			continue
		}
		name, isLocal := strings.CutPrefix(fields[0], localBranches)
		if !isLocal {
			remote[fields[0]] = true
			continue
		}
		tips = append(tips, Tip{Name: name, Commit: fields[1], CommittedAt: asTime(fields[2])})
		followed = append(followed, fields[3])
	}
	for index, name := range followed {
		tips[index].WasPushed = strings.HasPrefix(name, remoteBranches) && !remote[name]
	}
	return tips
}

func (p Program) CommittedAt(ctx context.Context, folder, commit string) (time.Time, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"rev-list", "--max-count=1", "--timestamp", commit}})
	if err != nil {
		return time.Time{}, fmt.Errorf("find when a commit was made: %w", err)
	}
	seconds, _, _ := strings.Cut(string(output), " ")
	return asTime(seconds), nil
}

func asTime(seconds string) time.Time {
	unix, _ := strconv.ParseInt(seconds, 10, 64)
	return time.Unix(unix, 0).UTC()
}

func (p Program) LookForUncommitted(ctx context.Context, directory, folder string) (Uncommitted, error) {
	place, err := p.Locate(ctx, folder)
	if err != nil {
		return Uncommitted{}, err
	}
	commit, err := p.commitIn(ctx, folder)
	if err != nil {
		return Uncommitted{}, err
	}
	inside, err := p.prepare(place, directory)
	if err != nil {
		return Uncommitted{}, err
	}
	changed, err := inside.fromTop().changedFiles(ctx, place, cmp.Or(commit, place.nothing()))
	if err != nil {
		return Uncommitted{}, err
	}
	found := Uncommitted{Files: int64(len(changed)), Mark: commit}
	seen := []string{commit}
	for _, name := range changed {
		if ctx.Err() != nil {
			return Uncommitted{}, ctx.Err()
		}
		path := filepath.Join(place.Top, filepath.FromSlash(name))
		if changedAt := lastTouched(path); changedAt.After(found.ChangedAt) {
			found.ChangedAt = changedAt
		}
		seen = append(seen, name, stateOf(path))
	}
	if len(changed) > 0 {
		found.Mark = sealOf(seen)
	}
	return found, nil
}

func stateOf(path string) string {
	details, err := os.Lstat(path)
	if err != nil {
		return ""
	}
	mark := markOf(details)
	return fmt.Sprint(mark.Size, mark.Changed, details.Mode())
}

func sealOf(content []string) string {
	sum := sha256.Sum256(joined(content))
	return hex.EncodeToString(sum[:])
}

func (p Place) nothing() string {
	if p.format == longerFormat {
		return emptyLongerTree
	}
	return emptyTree
}

func lastTouched(path string) time.Time {
	details, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		details, err = os.Lstat(filepath.Dir(path))
	}
	if err != nil {
		return time.Time{}
	}
	return details.ModTime().UTC()
}
