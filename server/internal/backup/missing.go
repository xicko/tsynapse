package backup

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

const mostNames = 10

type MissingError struct {
	Names []string
	Count int
}

func (e *MissingError) Error() string {
	text := fmt.Sprintf("the content of %d files of this backup is not here or damaged", e.Count)
	if len(e.Names) == 0 {
		return text
	}
	named := e.Names[:min(len(e.Names), mostNames)]
	if e.Count > len(named) {
		return text + ": " + strings.Join(named, ", ") + ", …"
	}
	return text + ": " + strings.Join(named, ", ")
}

type damagedFilesError struct {
	parts []string
}

func (e *damagedFilesError) Error() string {
	return fmt.Sprintf("%v: %s is not what was saved", ErrDamaged, strings.Join(e.parts, ", "))
}

func (e *damagedFilesError) Unwrap() error {
	return ErrDamaged
}

func (l *loader) goOnWithoutFiles(ctx context.Context, queries *store.Queries, cause error) error {
	var damaged *damagedFilesError
	isCut := l.endsInsideTheFiles(cause)
	if l.files == nil || !isCut && !errors.As(cause, &damaged) {
		return cause
	}
	if damaged != nil {
		for _, part := range damaged.parts {
			delete(l.archive.checksums, part)
		}
	}
	rows, err := listContents(ctx, queries, l.described.Tables)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := l.replaceUnlessWhole(ctx, describe(row)); err != nil {
			return err
		}
	}
	if isCut && len(l.summary.Lost) == 0 && !l.options.WithoutMissing {
		return cause
	}
	return nil
}

func (l *loader) endsInsideTheFiles(cause error) bool {
	isCut := errors.Is(cause, errIncomplete) || errors.Is(cause, tar.ErrHeader)
	return isCut && l.described.isPacked() && strings.HasPrefix(l.archive.current, filesPart)
}

func (l *loader) replaceUnlessWhole(ctx context.Context, content Content) error {
	checksum, came := l.archive.checksums[filesPart+content.ID.String()]
	if came && (content.SHA256 == "" || content.SHA256 == checksum) {
		return nil
	}
	wasStaged, err := l.files.forget(content.storedName())
	if err != nil {
		return err
	}
	if wasStaged && !content.IsPreview {
		l.summary.Files--
	}
	return l.takeBackOne(ctx, content)
}

func (l *loader) takeBackOne(ctx context.Context, content Content) error {
	found, err := l.files.takeBack(ctx, content)
	switch {
	case content.IsPreview && ctx.Err() == nil:
	case err != nil:
		return err
	case found:
		l.summary.Files++
	default:
		l.summary.Lost = append(l.summary.Lost, content.ID)
	}
	return nil
}
