package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

const (
	notNullViolation = "23502"
	brokenRule       = "23"
)

func (l *loader) fillTable(ctx context.Context, transaction pgx.Tx, filled table, content io.Reader) (int64, error) {
	if !l.described.isPacked() {
		return copyInto(ctx, transaction, filled, content)
	}
	packed, err := io.ReadAll(content)
	if err != nil {
		return 0, err
	}
	for {
		rows, err := tryToFill(ctx, transaction, filled, packed)
		if err == nil {
			return rows, nil
		}
		if err := checkPacked(packed); err != nil {
			return 0, err
		}
		var refused *pgconn.PgError
		if !errors.As(err, &refused) || !strings.HasPrefix(refused.Code, brokenRule) {
			return 0, err
		}
		if err := loosen(ctx, transaction, filled, refused); err != nil {
			return 0, errors.Join(refused, err)
		}
	}
}

func checkPacked(packed []byte) error {
	content, err := unpacked(bytes.NewReader(packed))
	if err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, content)
	return err
}

func tryToFill(ctx context.Context, transaction pgx.Tx, filled table, packed []byte) (rows int64, err error) {
	content, err := unpacked(bytes.NewReader(packed))
	if err != nil {
		return 0, err
	}
	err = pgx.BeginFunc(ctx, transaction, func(attempt pgx.Tx) error {
		rows, err = copyInto(ctx, attempt, filled, content)
		return err
	})
	return rows, err
}

func copyInto(ctx context.Context, transaction pgx.Tx, filled table, content io.Reader) (int64, error) {
	tag, err := transaction.Conn().PgConn().CopyFrom(ctx, content, "COPY "+filled.identifier()+" FROM STDIN")
	return tag.RowsAffected(), err
}

func loosen(ctx context.Context, transaction pgx.Tx, filled table, refused *pgconn.PgError) error {
	change := "ALTER TABLE " + filled.sanitized()
	if refused.Code == notNullViolation {
		column := pgx.Identifier{refused.ColumnName}.Sanitize()
		return execute(ctx, transaction, "allow an empty "+refused.ColumnName, []string{change + " ALTER COLUMN " + column + " DROP NOT NULL"})
	}
	rule := pgx.Identifier{refused.ConstraintName}.Sanitize()
	index := pgx.Identifier{"public", refused.ConstraintName}.Sanitize()
	indexes, err := store.New(transaction).ListLooseIndexes(ctx, index)
	if err != nil {
		return fmt.Errorf("look for the index %s: %w", refused.ConstraintName, err)
	}
	statements := []string{change + " DROP CONSTRAINT " + rule + ", ADD CONSTRAINT " + rule + " CHECK (true)"}
	if len(indexes) > 0 {
		statements = []string{"DROP INDEX " + index, strings.Replace(indexes[0], "CREATE UNIQUE INDEX", "CREATE INDEX", 1)}
	}
	return execute(ctx, transaction, "loosen "+refused.ConstraintName, statements)
}
