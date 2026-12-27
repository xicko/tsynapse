package git

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/secrecy"
)

type Reason int

const (
	TooLarge Reason = iota
	LooksSecret
	NeedsFilter
	OwnRepository
)

const (
	noMode     = "000000"
	moduleKind = "160000"
	partsOfRaw = 5
	unset      = "unset"
	unknown    = "unspecified"
)

var errListing = errors.New("git listed files in an unknown way")

type Omitted struct {
	Path string
	Why  Reason
}

type gathered struct {
	tree    string
	files   []string
	omitted []Omitted
}

type entry struct {
	path     string
	mode     string
	content  string
	oldMode  string
	previous string
}

func (e entry) isGone() bool { return e.mode == noMode }

func (e entry) isNew() bool { return e.oldMode == noMode }

func (e entry) isModule() bool { return e.mode == moduleKind }

func (p private) gather(ctx context.Context, place Place, commit string) (gathered, error) {
	if err := copyIndex(place.index, p.indexPath()); err != nil {
		return gathered{}, err
	}
	if err := p.checkIndex(ctx); err != nil {
		return gathered{}, err
	}
	left, err := p.store(ctx)
	if err != nil {
		return gathered{}, err
	}
	if err := p.settle(ctx); err != nil {
		return gathered{}, err
	}
	entries, err := p.different(ctx, place, commit)
	if err != nil {
		return gathered{}, err
	}
	why, err := p.keptBack(ctx, entries)
	if err != nil {
		return gathered{}, err
	}
	if err := p.undo(ctx, entries, why); err != nil {
		return gathered{}, err
	}
	var found gathered
	if found.tree, err = p.writeTree(ctx); err != nil {
		return gathered{}, err
	}
	for path := range left.large {
		found.omitted = append(found.omitted, Omitted{Path: path, Why: TooLarge})
	}
	for _, path := range left.nested {
		found.omitted = append(found.omitted, Omitted{Path: path, Why: OwnRepository})
	}
	for _, one := range entries {
		if reason, isKept := why[one.path]; isKept {
			found.omitted = append(found.omitted, Omitted{Path: one.path, Why: reason})
		} else {
			found.files = append(found.files, one.path)
		}
	}
	slices.SortFunc(found.omitted, func(one, other Omitted) int { return strings.Compare(one.Path, other.Path) })
	return found, nil
}

func (p private) different(ctx context.Context, place Place, commit string) ([]entry, error) {
	tree, err := p.writeTree(ctx)
	if err != nil {
		return nil, err
	}
	output, err := p.run(ctx, nil, "diff-tree", "-r", "-z", "--raw", "--no-abbrev", "--no-renames", "--no-ext-diff", cmp.Or(commit, place.nothing()), tree, "--")
	if err != nil {
		return nil, fmt.Errorf("compare a folder with its commit: %w", err)
	}
	var entries []entry
	for pair := range slices.Chunk(records(output), 2) {
		details := strings.Fields(strings.TrimPrefix(pair[0], ":"))
		if len(pair) != 2 || len(details) != partsOfRaw {
			return nil, errListing
		}
		entries = append(entries, entry{path: pair[1], oldMode: details[0], mode: details[1], previous: details[2], content: details[3]})
	}
	return entries, nil
}

func (p private) keptBack(ctx context.Context, entries []entry) (map[string]Reason, error) {
	why := map[string]Reason{}
	if err := p.findFiltered(ctx, entries, why); err != nil {
		return nil, err
	}
	var unsure []string
	for _, one := range entries {
		switch _, isKept := why[one.path]; {
		case isKept, one.isGone(), one.isModule():
		case one.isNew() && secrecy.IsSecretFile(one.path):
			why[one.path] = LooksSecret
		default:
			unsure = append(unsure, one.content)
			if !one.isNew() {
				unsure = append(unsure, one.previous)
			}
		}
	}
	withKey := map[string]bool{}
	err := p.eachContent(ctx, distinct(unsure), func(id string, content []byte) {
		if secrecy.HasKey(content) {
			withKey[id] = true
		}
	})
	if err != nil {
		return nil, err
	}
	for _, one := range entries {
		if withKey[one.content] && !withKey[one.previous] && !one.isGone() {
			why[one.path] = LooksSecret
		}
	}
	return why, nil
}

func (p private) findFiltered(ctx context.Context, entries []entry, why map[string]Reason) error {
	var paths []string
	for _, one := range entries {
		if !one.isGone() && !one.isModule() {
			paths = append(paths, one.path)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	output, err := p.program.read(ctx, call{folder: p.top, arguments: []string{"check-attr", "-z", "--stdin", "filter"}, input: joined(paths)})
	if err != nil {
		return fmt.Errorf("look for files with a filter: %w", err)
	}
	for told := range slices.Chunk(records(output), 3) {
		if len(told) != 3 {
			return errListing
		}
		if told[2] != unknown && told[2] != unset {
			why[told[0]] = NeedsFilter
		}
	}
	return nil
}

func (p private) undo(ctx context.Context, entries []entry, why map[string]Reason) error {
	var lines []string
	for _, one := range entries {
		if _, isKept := why[one.path]; isKept {
			lines = append(lines, one.oldMode+" "+one.previous+"\t"+one.path)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	if _, err := p.run(ctx, joined(lines), "update-index", "-z", "--add", "--replace", "--index-info"); err != nil {
		return fmt.Errorf("leave files out: %w", err)
	}
	return nil
}

func (p private) eachContent(ctx context.Context, ids []string, look func(id string, content []byte)) error {
	if len(ids) == 0 {
		return nil
	}
	reading, writing := io.Pipe()
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		err := p.program.run(ctx, call{
			folder: p.top, arguments: []string{"cat-file", "--batch"}, input: []byte(strings.Join(ids, "\n") + "\n"),
			variables: p.variables(),
		}, writing)
		return errors.Join(err, writing.CloseWithError(err))
	})
	group.Go(func() error {
		err := readContents(reading, look)
		return errors.Join(err, reading.CloseWithError(err))
	})
	if err := group.Wait(); err != nil {
		return fmt.Errorf("read changed files: %w", err)
	}
	return nil
}

func readContents(from io.Reader, look func(id string, content []byte)) error {
	reader := bufio.NewReader(from)
	for {
		header, err := reader.ReadString('\n')
		if errors.Is(err, io.EOF) && header == "" {
			return nil
		}
		if err != nil {
			return err
		}
		parts := strings.Fields(header)
		if len(parts) != 3 {
			continue
		}
		size, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil {
			return errListing
		}
		content := make([]byte, min(size, FileLimit))
		if _, err := io.ReadFull(reader, content); err != nil {
			return err
		}
		if _, err := io.CopyN(io.Discard, reader, size-int64(len(content))+1); err != nil {
			return err
		}
		look(parts[0], content)
	}
}
