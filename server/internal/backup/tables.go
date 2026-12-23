package backup

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

func (t table) identifier() string {
	columns := make([]string, 0, len(t.Columns))
	for _, column := range t.Columns {
		columns = append(columns, pgx.Identifier{column}.Sanitize())
	}
	return pgx.Identifier{"public", t.Name}.Sanitize() + " (" + strings.Join(columns, ", ") + ")"
}

func connectionSettings(url string) (*pgx.ConnConfig, error) {
	settings, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("read the database address: %w", err)
	}
	settings.RuntimeParams["datestyle"] = "ISO, YMD"
	settings.RuntimeParams["intervalstyle"] = "postgres"
	settings.RuntimeParams["timezone"] = "UTC"
	return settings, nil
}

func tablesInOrder(ctx context.Context, queries *store.Queries) ([]table, error) {
	columns, err := queries.ListColumns(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the tables: %w", err)
	}
	references, err := queries.ListReferences(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the references between tables: %w", err)
	}
	var tables []table
	for _, column := range columns {
		if last := len(tables) - 1; last >= 0 && tables[last].Name == column.TableName {
			tables[last].Columns = append(tables[last].Columns, column.ColumnName)
			continue
		}
		tables = append(tables, table{Name: column.TableName, Columns: []string{column.ColumnName}})
	}
	return referredFirst(tables, references)
}

func referredFirst(tables []table, references []store.ListReferencesRow) ([]table, error) {
	ordered := make([]table, 0, len(tables))
	waiting := slices.Clone(tables)
	for len(waiting) > 0 {
		next := slices.IndexFunc(waiting, func(candidate table) bool {
			return !slices.ContainsFunc(references, func(reference store.ListReferencesRow) bool {
				return reference.Source == candidate.Name && slices.ContainsFunc(waiting, func(other table) bool {
					return other.Name == reference.Target
				})
			})
		})
		if next < 0 {
			return nil, fmt.Errorf("the table %s refers to itself through others, so no order can restore it", waiting[0].Name)
		}
		ordered = append(ordered, waiting[next])
		waiting = slices.Delete(waiting, next, next+1)
	}
	return ordered, nil
}
