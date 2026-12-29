package backup

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

type present struct {
	storeID       uuid.UUID
	withoutAccess []store.ListWithoutAccessRow
}

func whatIsThere(ctx context.Context, queries *store.Queries, columns []store.ListColumnsRow) (found present) {
	knowsAccess := slices.Contains(columns, store.ListColumnsRow{TableName: "devices", ColumnName: "access_taken_at"})
	if !knowsAccess {
		return present{}
	}
	without, err := queries.ListWithoutAccess(ctx)
	if err != nil {
		return present{}
	}
	storeID, err := queries.GetFileStoreID(ctx)
	if err != nil {
		storeID = uuid.Nil
	}
	return present{storeID: storeID, withoutAccess: without}
}

func (p present) keepAccessTaken(ctx context.Context, transaction pgx.Tx) (names []string, err error) {
	queries := store.New(transaction)
	for _, device := range p.withoutAccess {
		if err := queries.KeepAccessTaken(ctx, store.KeepAccessTakenParams(device)); err != nil {
			return nil, fmt.Errorf("keep the access of a device taken away: %w", err)
		}
		names = append(names, device.Name)
	}
	return names, nil
}
