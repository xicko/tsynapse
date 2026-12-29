package backup

import (
	"bytes"
	"compress/gzip"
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
	Unsaved     []string
}

type Summary struct {
	CreatedAt time.Time
	Version   string
	Rows      int64
	Files     int
	Lost      []uuid.UUID
	Unsaved   []string
	LeftOut   []string
	Allowed   Allowed
}

type snapshot struct {
	pgx.Tx

	files     *os.Root
	described manifest
	contents  []store.ListContentsRow
	summary   Summary
}

func Save(ctx context.Context, from Place, output io.Writer, version string, now time.Time) (Summary, error) {
	return withSnapshot(ctx, from, version, now, func(taken *snapshot) error {
		folder, err := openFiles(from.FilesDir, taken.described.FileStoreID, len(taken.contents) > 0)
		if err != nil {
			return err
		}
		if folder != nil {
			defer func() { _ = folder.Close() }()
		}
		taken.files = folder
		return taken.saveEverything(ctx, output)
	})
}

func Measure(ctx context.Context, from Place) (int64, error) {
	var total int64
	_, err := withSnapshot(ctx, from, "", time.Now(), func(taken *snapshot) error {
		size, err := store.New(taken).MeasureDatabase(ctx)
		if err != nil {
			return fmt.Errorf("measure the database: %w", err)
		}
		total = size / 2
		for _, content := range taken.contents {
			total += content.ReceivedBytes
		}
		return nil
	})
	return total, err
}

func withSnapshot(ctx context.Context, from Place, version string, now time.Time, use func(taken *snapshot) error) (Summary, error) {
	summary := Summary{CreatedAt: now.UTC().Truncate(time.Second), Version: version, Unsaved: from.Unsaved}
	settings, err := connectionSettings(from.DatabaseURL)
	if err != nil {
		return summary, err
	}
	connection, err := pgx.ConnectConfig(ctx, settings)
	if err != nil {
		return summary, fmt.Errorf("reach the database: %w", err)
	}
	defer func() { _ = connection.Close(context.WithoutCancel(ctx)) }()
	transaction, err := connection.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return summary, fmt.Errorf("take a snapshot of the database: %w", err)
	}
	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()
	taken := &snapshot{Tx: transaction, summary: summary}
	if err := taken.describe(ctx); err != nil {
		return summary, err
	}
	err = use(taken)
	return taken.summary, err
}

func (s *snapshot) saveEverything(ctx context.Context, output io.Writer) error {
	archive, err := newArchiveWriter(output, s.described)
	if err != nil {
		return err
	}
	if err := s.saveTables(ctx, archive); err != nil {
		return err
	}
	for _, content := range s.contents {
		saved, err := saveContent(ctx, s.files, archive, content)
		if err != nil {
			return err
		}
		switch {
		case content.IsPreview:
		case saved:
			s.summary.Files++
		default:
			s.summary.Lost = append(s.summary.Lost, content.ID)
		}
	}
	return archive.finish()
}

func (s *snapshot) saveTables(ctx context.Context, archive *archiveWriter) error {
	for _, table := range s.described.Tables {
		rows, err := saveTable(ctx, s, archive, table)
		if err != nil {
			return err
		}
		s.summary.Rows += rows
	}
	return nil
}

func (s *snapshot) describe(ctx context.Context) error {
	applied, err := database.AppliedVersions(ctx, s)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		return errors.New("the database is empty, start the hub once before the first backup")
	}
	breaking, err := database.BreakingVersions(ctx, s)
	if err != nil {
		return err
	}
	if err := database.CheckVersions(applied, breaking); err != nil {
		return err
	}
	queries := store.New(s)
	storeID, err := queries.GetFileStoreID(ctx)
	if err != nil {
		return fmt.Errorf("read the file store id: %w", err)
	}
	tables, err := tablesInOrder(ctx, queries)
	if err != nil {
		return err
	}
	if s.contents, err = listContents(ctx, queries, tables); err != nil {
		return err
	}
	s.described = manifest{
		Format:      formatVersion,
		Version:     s.summary.Version,
		CreatedAt:   s.summary.CreatedAt,
		Migrations:  applied,
		Breaking:    breaking,
		FileStoreID: storeID.String(),
		Tables:      tables,
		Unsaved:     s.summary.Unsaved,
	}
	return nil
}

func saveTable(ctx context.Context, from pgx.Tx, archive *archiveWriter, saved table) (int64, error) {
	chunks := &chunkWriter{archive: archive, table: saved.Name}
	tag, err := from.Conn().PgConn().CopyTo(ctx, chunks, "COPY "+saved.identifier()+" TO STDOUT")
	if err != nil {
		return 0, fmt.Errorf("save the table %s: %w", saved.Name, err)
	}
	return tag.RowsAffected(), chunks.flush()
}

type chunkWriter struct {
	archive *archiveWriter
	table   string
	buffer  bytes.Buffer
	packed  bytes.Buffer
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
	w.packed.Reset()
	packer, err := gzip.NewWriterLevel(&w.packed, gzip.BestSpeed)
	if err != nil {
		return fmt.Errorf("pack the table %s: %w", w.table, err)
	}
	if _, err := w.buffer.WriteTo(packer); err != nil {
		return fmt.Errorf("pack the table %s: %w", w.table, err)
	}
	if err := packer.Close(); err != nil {
		return fmt.Errorf("pack the table %s: %w", w.table, err)
	}
	w.number++
	return w.archive.addBytes(databasePart+w.table+"/"+strconv.Itoa(w.number), w.packed.Bytes())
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
	if content.IsPreview {
		preview, isWhole := readPreview(folder, previewName(content.ID), describe(content))
		if !isWhole {
			return false, nil
		}
		return true, archive.addBytes(filesPart+content.ID.String(), preview)
	}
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
