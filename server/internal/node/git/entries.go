package git

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	noMode     = "000000"
	moduleKind = "160000"
	partsOfRaw = 5
)

var errListing = errors.New("git listed files in an unknown way")

type Reason int

const (
	TooLarge Reason = iota
	LooksSecret
	NeedsFilter
	OwnRepository
	ChangedLater
	InTheWay
)

type Omitted struct {
	Path string
	Why  Reason
}

func byPath(one, other Omitted) int { return strings.Compare(one.Path, other.Path) }

type version struct {
	mode    string
	content string
}

func (v version) isThere() bool { return v.mode != noMode }

func (v version) isModule() bool { return v.mode == moduleKind }

type entry struct {
	path string
	was  version
	is   version
}

func (e entry) isGone() bool { return !e.is.isThere() }

func (e entry) isNew() bool { return !e.was.isThere() }

func (e entry) reversed() entry { return entry{path: e.path, was: e.is, is: e.was} }

func (p private) between(ctx context.Context, from, to string) ([]entry, error) {
	if from == to {
		return nil, nil
	}
	output, err := p.run(ctx, nil, "diff-tree", "-r", "-z", "--raw", "--no-abbrev", "--no-renames", "--no-ext-diff", from, to, "--")
	if err != nil {
		return nil, fmt.Errorf("compare two states of a folder: %w", err)
	}
	return entriesOf(records(output))
}

func entriesOf(listed []string) ([]entry, error) {
	var entries []entry
	for pair := range slices.Chunk(listed, 2) {
		details := strings.Fields(strings.TrimPrefix(pair[0], ":"))
		if len(pair) != 2 || len(details) != partsOfRaw {
			return nil, errListing
		}
		entries = append(entries, entry{
			path: pair[1], was: version{mode: details[0], content: details[2]}, is: version{mode: details[1], content: details[3]},
		})
	}
	return entries, nil
}

func (p private) enter(ctx context.Context, entries []entry) error {
	if len(entries) == 0 {
		return nil
	}
	var gone, there []string
	for _, one := range entries {
		line := one.is.mode + " " + one.is.content + "\t" + one.path
		if one.isGone() {
			gone = append(gone, line)
		} else {
			there = append(there, line)
		}
	}
	if _, err := p.run(ctx, joined(slices.Concat(gone, there)), "update-index", "-z", "--add", "--replace", "--index-info"); err != nil {
		return fmt.Errorf("put a state of a folder together: %w", err)
	}
	return nil
}
