package backup

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

type Allowed struct {
	Computers []store.ListTrustedRow
	Phones    []string
	Commands  int64
	Rules     int64

	WithoutAccess   []string
	KnowsLostPhones bool
}

func takeBack(ctx context.Context, transaction pgx.Tx, savedAt time.Time) (allowed Allowed, err error) {
	queries, now := store.New(transaction), time.Now()
	for _, step := range []func() error{
		func() error { allowed.Commands, err = queries.TakeBackCommands(ctx); return err },
		func() error { allowed.Rules, err = queries.TurnOffApprovalRules(ctx, now); return err },
		func() error { return queries.ForgetKeptApprovals(ctx) },
		func() error { return queries.LetOnlyPhonesApprove(ctx) },
		func() error { return queries.ForgetConsents(ctx) },
		func() error { return queries.NoteRestore(ctx, store.NoteRestoreParams{Now: now, SavedAt: savedAt}) },
		func() error { allowed.Computers, err = queries.ListTrusted(ctx); return err },
		func() error { allowed.Phones, err = queries.ListPhonesOfAgents(ctx); return err },
	} {
		if err := step(); err != nil {
			return Allowed{}, fmt.Errorf("take back what the backup allows: %w", err)
		}
	}
	return allowed, nil
}
