package backup

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/backup/store"
	"github.com/xicko/tsynapse/server/internal/database"
)

type Options struct {
	Replace        bool
	WithoutMissing bool
}

func Restore(ctx context.Context, into Place, input io.Reader, options Options) (Summary, error) {
	target, err := openTarget(ctx, into.DatabaseURL, options.Replace)
	if err != nil {
		return Summary{}, err
	}
	defer target.close()
	archive, described, err := openArchive(untilCancelled{ctx, input})
	if err != nil {
		return Summary{}, err
	}
	summary := Summary{CreatedAt: described.CreatedAt, Version: described.Version, Unsaved: described.Unsaved}
	storeID, err := uuid.Parse(described.FileStoreID)
	if err != nil {
		return summary, fmt.Errorf("%w: it does not name its files folder", ErrDamaged)
	}
	err = database.CheckVersions(described.Migrations, described.Breaking)
	if errors.Is(err, database.ErrNewer) {
		return summary, described.tooNew()
	}
	if err != nil {
		return summary, err
	}
	staged, err := stageFiles(into.FilesDir)
	if err != nil {
		return summary, err
	}
	defer staged.discard()
	if err := target.prepare(ctx, described.Migrations); err != nil {
		return summary, err
	}
	defer target.discard()
	loaded := loader{archive: archive, described: described, files: staged, options: options, summary: &summary}
	if err := target.load(ctx, loaded.run); err != nil {
		return summary, err
	}
	if err := target.migrate(ctx); err != nil {
		return summary, err
	}
	if err := target.checkUnused(ctx); err != nil {
		return summary, err
	}
	if err := staged.publish(ctx); err != nil {
		return summary, err
	}
	if err := target.swap(ctx); err != nil {
		return summary, err
	}
	if err := staged.mark(storeID); err != nil {
		return summary, err
	}
	return summary, target.dropReplaced(ctx)
}

type loader struct {
	archive   *archiveReader
	described manifest
	files     *stagedFiles
	options   Options
	summary   *Summary
	previews  map[uuid.UUID]struct{}
}

func (l *loader) run(ctx context.Context, transaction pgx.Tx) error {
	queries := store.New(transaction)
	present, err := tablesInOrder(ctx, queries)
	if err != nil {
		return err
	}
	newer, err := findNewerParts(present, l.described)
	if err != nil {
		return err
	}
	if err := newer.add(ctx, transaction); err != nil {
		return err
	}
	if present, err = tablesInOrder(ctx, queries); err != nil {
		return err
	}
	if err := sameTables(present, l.described.Tables); err != nil {
		return err
	}
	if err := empty(ctx, transaction, present); err != nil {
		return err
	}
	for {
		name, content, err := l.archive.next()
		if errors.Is(err, io.EOF) {
			if err := newer.drop(ctx, transaction); err != nil {
				return err
			}
			l.summary.LeftOut = newer.names()
			return l.finish(ctx, queries)
		}
		if err != nil {
			return err
		}
		if err := l.accept(ctx, transaction, name, content); err != nil {
			return err
		}
	}
}

func (l *loader) finish(ctx context.Context, queries *store.Queries) error {
	if l.files == nil {
		return nil
	}
	if len(l.summary.Lost) > 0 && !l.options.WithoutMissing {
		names, err := listNames(ctx, queries, l.described.Tables, l.summary.Lost)
		if err != nil {
			return err
		}
		return &MissingError{Names: names, Count: len(l.summary.Lost)}
	}
	unfinished, err := queries.ListUnfinished(ctx)
	if err != nil {
		return fmt.Errorf("list the unfinished uploads: %w", err)
	}
	l.files.unfinished = unfinished
	return nil
}

func (l *loader) accept(ctx context.Context, transaction pgx.Tx, name string, content io.Reader) error {
	if id, isFile := strings.CutPrefix(name, filesPart); isFile && l.files != nil {
		fileID, err := uuid.Parse(id)
		if err != nil {
			return stray(name)
		}
		stored, isPreview, err := l.nameOf(ctx, store.New(transaction), fileID)
		if err != nil {
			return err
		}
		if !isPreview {
			l.summary.Files++
		}
		return l.files.add(stored, content)
	}
	if name == contentsName && l.described.isPacked() {
		return l.takeBack(ctx, content)
	}
	tableName, _, _ := strings.Cut(strings.TrimPrefix(name, databasePart), "/")
	index := slices.IndexFunc(l.described.Tables, func(candidate table) bool { return candidate.Name == tableName })
	if !strings.HasPrefix(name, databasePart) || index < 0 {
		return stray(name)
	}
	if l.described.isPacked() {
		var err error
		if content, err = unpacked(content); err != nil {
			return err
		}
	}
	tag, err := transaction.Conn().PgConn().CopyFrom(ctx, content, "COPY "+l.described.Tables[index].identifier()+" FROM STDIN")
	if err != nil {
		return fmt.Errorf("restore the table %s: %w", tableName, cmp.Or(ctx.Err(), err))
	}
	l.summary.Rows += tag.RowsAffected()
	return nil
}

func (l *loader) takeBack(ctx context.Context, list io.Reader) error {
	contents, err := readContents(l.described, list)
	if err != nil || l.files == nil {
		return err
	}
	for _, content := range contents {
		found, err := l.files.takeBack(ctx, content)
		if content.IsPreview && ctx.Err() == nil {
			continue
		}
		if err != nil {
			return err
		}
		if found {
			l.summary.Files++
		} else {
			l.summary.Lost = append(l.summary.Lost, content.ID)
		}
	}
	return nil
}

const mostNames = 10

type MissingError struct {
	Names []string
	Count int
}

func (e *MissingError) Error() string {
	named := e.Names[:min(len(e.Names), mostNames)]
	more := ""
	if e.Count > len(named) {
		more = ", …"
	}
	return fmt.Sprintf("the content of %d files of this backup is not here or damaged: %s%s", e.Count, strings.Join(named, ", "), more)
}

func sameTables(present, saved []table) error {
	present, saved = byName(present), byName(saved)
	if len(present) != len(saved) {
		return fmt.Errorf("%w: its tables are not those of its version", ErrDamaged)
	}
	for index, candidate := range present {
		if candidate.Name != saved[index].Name || !sameColumns(candidate, saved[index]) {
			return fmt.Errorf("%w: the table %s is not that of its version", ErrDamaged, saved[index].Name)
		}
	}
	return nil
}

func byName(tables []table) []table {
	return slices.SortedFunc(slices.Values(tables), func(one, other table) int { return strings.Compare(one.Name, other.Name) })
}

func sameColumns(present, saved table) bool {
	return slices.Equal(slices.Sorted(slices.Values(present.Columns)), slices.Sorted(slices.Values(saved.Columns)))
}

func empty(ctx context.Context, transaction pgx.Tx, tables []table) error {
	names := make([]string, 0, len(tables))
	for _, present := range tables {
		names = append(names, pgx.Identifier{"public", present.Name}.Sanitize())
	}
	if _, err := transaction.Exec(ctx, "TRUNCATE "+strings.Join(names, ", ")); err != nil {
		return fmt.Errorf("empty the new tables: %w", err)
	}
	return nil
}
