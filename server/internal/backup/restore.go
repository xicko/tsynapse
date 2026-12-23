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

func Restore(ctx context.Context, into Place, input io.Reader, replace bool) (Summary, error) {
	target, err := openTarget(ctx, into.DatabaseURL, replace)
	if err != nil {
		return Summary{}, err
	}
	defer target.close()
	archive, described, err := openArchive(untilCancelled{ctx, input})
	if err != nil {
		return Summary{}, err
	}
	summary := Summary{CreatedAt: described.CreatedAt, Version: described.Version}
	storeID, err := uuid.Parse(described.FileStoreID)
	if err != nil {
		return summary, errors.New("the backup is damaged: it does not name its files folder")
	}
	if err := database.CheckVersions(described.Migrations); err != nil {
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
	loaded := loader{archive: archive, tables: described.Tables, files: staged, summary: &summary}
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
	archive *archiveReader
	tables  []table
	files   *stagedFiles
	summary *Summary
}

func (l *loader) run(ctx context.Context, transaction pgx.Tx) error {
	present, err := tablesInOrder(ctx, store.New(transaction))
	if err != nil {
		return err
	}
	if err := sameTables(present, l.tables); err != nil {
		return err
	}
	if err := empty(ctx, transaction, present); err != nil {
		return err
	}
	for {
		name, content, err := l.archive.next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := l.accept(ctx, transaction, name, content); err != nil {
			return err
		}
	}
}

func (l *loader) accept(ctx context.Context, transaction pgx.Tx, name string, content io.Reader) error {
	if id, isFile := strings.CutPrefix(name, filesPart); isFile {
		fileID, err := uuid.Parse(id)
		if err != nil {
			return fmt.Errorf("%q does not belong in a backup", name)
		}
		l.summary.Files++
		return l.files.add(fileID, content)
	}
	tableName, _, _ := strings.Cut(strings.TrimPrefix(name, databasePart), "/")
	index := slices.IndexFunc(l.tables, func(candidate table) bool { return candidate.Name == tableName })
	if !strings.HasPrefix(name, databasePart) || index < 0 {
		return fmt.Errorf("%q does not belong in a backup", name)
	}
	tag, err := transaction.Conn().PgConn().CopyFrom(ctx, content, "COPY "+l.tables[index].identifier()+" FROM STDIN")
	if err != nil {
		return fmt.Errorf("restore the table %s: %w", tableName, cmp.Or(ctx.Err(), err))
	}
	l.summary.Rows += tag.RowsAffected()
	return nil
}

func sameTables(present, saved []table) error {
	if len(present) != len(saved) {
		return errors.New("the backup is damaged: its tables are not those of its version")
	}
	for index, candidate := range present {
		if candidate.Name != saved[index].Name || !sameColumns(candidate, saved[index]) {
			return fmt.Errorf("the backup is damaged: the table %s is not that of its version", saved[index].Name)
		}
	}
	return nil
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
