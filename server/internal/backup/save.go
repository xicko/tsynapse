package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/backup/store"
	"github.com/xicko/tsynapse/server/internal/database"
)

const (
	markerName = ".tsynapse"
	chunkSize  = 4 << 20
)

type Place struct {
	DatabaseURL string
	FilesDir    string
}

type Summary struct {
	CreatedAt time.Time
	Version   string
	Rows      int64
	Files     int
	Lost      []uuid.UUID
}

func Save(ctx context.Context, from Place, output io.Writer, version string, now time.Time) (Summary, error) {
	summary := Summary{CreatedAt: now.UTC().Truncate(time.Second), Version: version}
	settings, err := connectionSettings(from.DatabaseURL)
	if err != nil {
		return summary, err
	}
	connection, err := pgx.ConnectConfig(ctx, settings)
	if err != nil {
		return summary, fmt.Errorf("reach the database: %w", err)
	}
	defer func() { _ = connection.Close(context.WithoutCancel(ctx)) }()
	snapshot, err := connection.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return summary, fmt.Errorf("take a snapshot of the database: %w", err)
	}
	defer func() { _ = snapshot.Rollback(context.WithoutCancel(ctx)) }()
	err = save(ctx, snapshot, from.FilesDir, output, &summary)
	return summary, err
}

func save(ctx context.Context, snapshot pgx.Tx, filesDir string, output io.Writer, summary *Summary) error {
	queries := store.New(snapshot)
	described, err := describe(ctx, snapshot, summary)
	if err != nil {
		return err
	}
	contents, err := queries.ListContents(ctx)
	if err != nil {
		return fmt.Errorf("list the files: %w", err)
	}
	folder, err := openFiles(filesDir, described.FileStoreID, len(contents) > 0)
	if err != nil {
		return err
	}
	if folder != nil {
		defer func() { _ = folder.Close() }()
	}
	archive, err := newArchiveWriter(output, described)
	if err != nil {
		return err
	}
	for _, table := range described.Tables {
		rows, err := saveTable(ctx, snapshot, archive, table)
		if err != nil {
			return err
		}
		summary.Rows += rows
	}
	for _, content := range contents {
		saved, err := saveContent(ctx, folder, archive, content)
		if err != nil {
			return err
		}
		if saved {
			summary.Files++
		} else {
			summary.Lost = append(summary.Lost, content.ID)
		}
	}
	return archive.finish()
}

func describe(ctx context.Context, snapshot pgx.Tx, summary *Summary) (manifest, error) {
	described := manifest{Format: formatVersion, Version: summary.Version, CreatedAt: summary.CreatedAt}
	applied, err := database.AppliedVersions(ctx, snapshot)
	if err != nil {
		return described, err
	}
	if len(applied) == 0 {
		return described, errors.New("the database is empty, start the hub once before the first backup")
	}
	if err := database.CheckVersions(applied); err != nil {
		return described, err
	}
	described.Migrations = applied
	queries := store.New(snapshot)
	storeID, err := queries.GetFileStoreID(ctx)
	if err != nil {
		return described, fmt.Errorf("read the file store id: %w", err)
	}
	described.FileStoreID = storeID.String()
	described.Tables, err = tablesInOrder(ctx, queries)
	return described, err
}

func saveTable(ctx context.Context, snapshot pgx.Tx, archive *archiveWriter, saved table) (int64, error) {
	chunks := &chunkWriter{archive: archive, table: saved.Name}
	tag, err := snapshot.Conn().PgConn().CopyTo(ctx, chunks, "COPY "+saved.identifier()+" TO STDOUT")
	if err != nil {
		return 0, fmt.Errorf("save the table %s: %w", saved.Name, err)
	}
	return tag.RowsAffected(), chunks.flush()
}

type chunkWriter struct {
	archive *archiveWriter
	table   string
	buffer  bytes.Buffer
	number  int
}

func (w *chunkWriter) Write(row []byte) (int, error) {
	if w.buffer.Len() > 0 && w.buffer.Len()+len(row) > chunkSize {
		if err := w.flush(); err != nil {
			return 0, err
		}
	}
	return w.buffer.Write(row)
}

func (w *chunkWriter) flush() error {
	if w.buffer.Len() == 0 {
		return nil
	}
	w.number++
	name := databasePart + w.table + "/" + strconv.Itoa(w.number)
	err := w.archive.add(name, int64(w.buffer.Len()), &w.buffer)
	w.buffer.Reset()
	return err
}

func openFiles(directory, storeID string, needed bool) (*os.Root, error) {
	folder, err := os.OpenRoot(directory)
	if err != nil {
		if !needed && errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("open the files folder: %w", err)
	}
	marker, err := folder.ReadFile(markerName)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, errors.Join(fmt.Errorf("read the mark of the files folder: %w", err), folder.Close())
	}
	if needed && strings.TrimSpace(string(marker)) != storeID {
		return nil, errors.Join(errors.New("the files folder does not belong to this database, is its disk mounted?"), folder.Close())
	}
	return folder, nil
}

func saveContent(ctx context.Context, folder *os.Root, archive *archiveWriter, content store.ListContentsRow) (bool, error) {
	file, err := folder.Open(content.ID.String())
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("open a file: %w", err)
	}
	defer func() { _ = file.Close() }()
	information, err := file.Stat()
	if err != nil {
		return false, fmt.Errorf("measure a file: %w", err)
	}
	if information.Size() < content.ReceivedBytes {
		return false, nil
	}
	return true, archive.add(filesPart+content.ID.String(), content.ReceivedBytes, untilCancelled{ctx, file})
}

type untilCancelled struct {
	ctx   context.Context
	input io.Reader
}

func (r untilCancelled) Read(target []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.input.Read(target)
}
