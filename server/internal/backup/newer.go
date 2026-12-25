package backup

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/database"
)

type newerParts struct {
	tables  []table
	columns []table
}

func findNewerParts(present []table, described manifest) (newerParts, error) {
	unknown, err := database.UnknownVersions(described.Migrations)
	if err != nil || len(unknown) == 0 {
		return newerParts{}, err
	}
	var found newerParts
	for _, saved := range described.Tables {
		index := slices.IndexFunc(present, func(candidate table) bool { return candidate.Name == saved.Name })
		if index < 0 {
			found.tables = append(found.tables, saved)
			continue
		}
		isKnown := func(column string) bool { return slices.Contains(present[index].Columns, column) }
		if columns := slices.DeleteFunc(slices.Clone(saved.Columns), isKnown); len(columns) > 0 {
			found.columns = append(found.columns, table{Name: saved.Name, Columns: columns})
		}
	}
	return found, nil
}

func (p newerParts) add(ctx context.Context, transaction pgx.Tx) error {
	var statements []string
	for _, added := range p.tables {
		statements = append(statements, "CREATE TABLE "+added.sanitized()+" ("+added.eachColumn("", " text")+")")
	}
	for _, widened := range p.columns {
		statements = append(statements, "ALTER TABLE "+widened.sanitized()+" "+widened.eachColumn("ADD COLUMN ", " text"))
	}
	return execute(ctx, transaction, "make room for what a newer version added", statements)
}

func (p newerParts) drop(ctx context.Context, transaction pgx.Tx) error {
	var statements []string
	for _, widened := range p.columns {
		statements = append(statements, "ALTER TABLE "+widened.sanitized()+" "+widened.eachColumn("DROP COLUMN ", ""))
	}
	for _, added := range p.tables {
		statements = append(statements, "DROP TABLE "+added.sanitized())
	}
	return execute(ctx, transaction, "leave out what a newer version added", statements)
}

func (p newerParts) names() []string {
	var names []string
	for _, added := range p.tables {
		names = append(names, added.Name)
	}
	for _, widened := range p.columns {
		for _, column := range widened.Columns {
			names = append(names, widened.Name+"."+column)
		}
	}
	return names
}

func (t table) sanitized() string {
	return pgx.Identifier{"public", t.Name}.Sanitize()
}

func (t table) eachColumn(before, after string) string {
	columns := make([]string, 0, len(t.Columns))
	for _, column := range t.Columns {
		columns = append(columns, before+pgx.Identifier{column}.Sanitize()+after)
	}
	return strings.Join(columns, ", ")
}

func execute(ctx context.Context, transaction pgx.Tx, purpose string, statements []string) error {
	for _, statement := range statements {
		if _, err := transaction.Exec(ctx, statement); err != nil {
			return fmt.Errorf("%s: %w", purpose, err)
		}
	}
	return nil
}
