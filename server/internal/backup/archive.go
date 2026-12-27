package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"time"
)

const (
	manifestName  = "backup.json"
	contentsName  = "contents.json"
	checksumsName = "checksums.json"
	databasePart  = "database/"
	filesPart     = "files/"

	plainFormat     = 1
	formatVersion   = 2
	largestManifest = 1 << 20
	largestList     = 256 << 20
	entryMode       = 0o600
)

var (
	ErrDamaged    = errors.New("the backup is damaged")
	ErrTooNew     = errors.New("a newer version of tsynapse saved this backup, and this one cannot read it")
	errIncomplete = fmt.Errorf("%w: it is not complete and ends too early", ErrDamaged)
	errForeign    = errors.New("this is not a backup of tsynapse")
)

type table struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
}

type manifest struct {
	Format      int       `json:"format"`
	Version     string    `json:"version"`
	CreatedAt   time.Time `json:"createdAt"`
	Migrations  []int64   `json:"migrations"`
	Breaking    []int64   `json:"breaking,omitempty"`
	FileStoreID string    `json:"fileStoreId"`
	Tables      []table   `json:"tables"`
	Contents    string    `json:"contents,omitempty"`
	Unsaved     []string  `json:"unsaved,omitempty"`
}

func (m manifest) tooNew() error {
	return fmt.Errorf("%w: it is from version %s", ErrTooNew, m.Version)
}

func (m manifest) isPacked() bool {
	return m.Format > plainFormat
}

type archiveWriter struct {
	output    *tar.Writer
	checksums map[string]string
	createdAt time.Time
}

func newArchiveWriter(output io.Writer, described manifest) (*archiveWriter, error) {
	archive := &archiveWriter{output: tar.NewWriter(output), checksums: map[string]string{}, createdAt: described.CreatedAt}
	return archive, archive.addJSON(manifestName, described)
}

func (a *archiveWriter) addJSON(name string, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("describe %s: %w", name, err)
	}
	return a.addBytes(name, encoded)
}

func (a *archiveWriter) addBytes(name string, content []byte) error {
	return a.add(name, int64(len(content)), bytes.NewReader(content))
}

func (a *archiveWriter) addStream(name string, content io.Reader) error {
	buffered, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	return a.addBytes(name, buffered)
}

func (a *archiveWriter) add(name string, size int64, content io.Reader) error {
	header := &tar.Header{Name: name, Size: size, Mode: entryMode, ModTime: a.createdAt, Typeflag: tar.TypeReg}
	if err := a.output.WriteHeader(header); err != nil {
		return fmt.Errorf("start %s: %w", name, err)
	}
	digest := sha256.New()
	if _, err := io.CopyN(io.MultiWriter(a.output, digest), content, size); err != nil {
		return fmt.Errorf("save %s: %w", name, err)
	}
	a.checksums[name] = hex.EncodeToString(digest.Sum(nil))
	return nil
}

func (a *archiveWriter) finish() error {
	if err := a.addJSON(checksumsName, maps.Clone(a.checksums)); err != nil {
		return err
	}
	if err := a.output.Close(); err != nil {
		return fmt.Errorf("finish the backup: %w", err)
	}
	return nil
}

type archiveReader struct {
	input     *tar.Reader
	checksums map[string]string
	current   string
	digest    hash.Hash
}

func openArchive(input io.Reader) (*archiveReader, manifest, error) {
	archive := &archiveReader{input: tar.NewReader(input), checksums: map[string]string{}}
	var described manifest
	name, content, err := archive.next()
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, ErrDamaged) {
		return nil, described, err
	}
	if err != nil || name != manifestName {
		return nil, described, errForeign
	}
	if err := json.NewDecoder(io.LimitReader(content, largestManifest)).Decode(&described); err != nil {
		return nil, described, fmt.Errorf("%w: what it contains cannot be read: %w", ErrDamaged, err)
	}
	if described.Format > formatVersion {
		return nil, described, described.tooNew()
	}
	if described.Format < plainFormat {
		return nil, described, fmt.Errorf("%w: it names the format %d, which never was", ErrDamaged, described.Format)
	}
	return archive, described, nil
}

func (a *archiveReader) next() (string, io.Reader, error) {
	if err := a.closeCurrent(); err != nil {
		return "", nil, err
	}
	header, err := a.input.Next()
	if err != nil {
		return "", nil, unreadable(err)
	}
	if header.Name == checksumsName {
		return "", nil, a.verify()
	}
	if _, repeated := a.checksums[header.Name]; repeated || header.Typeflag != tar.TypeReg {
		return "", nil, stray(header.Name)
	}
	a.current, a.digest = header.Name, sha256.New()
	return header.Name, io.TeeReader(checkedReader{a.input}, a.digest), nil
}

func (a *archiveReader) closeCurrent() error {
	if a.digest == nil {
		return nil
	}
	if _, err := io.Copy(a.digest, a.input); err != nil {
		return unreadable(err)
	}
	a.checksums[a.current] = hex.EncodeToString(a.digest.Sum(nil))
	a.digest = nil
	return nil
}

func (a *archiveReader) verify() error {
	var expected map[string]string
	if err := json.NewDecoder(io.LimitReader(a.input, largestList)).Decode(&expected); err != nil {
		return unreadable(err)
	}
	for name := range a.checksums {
		if _, isKnown := expected[name]; !isKnown {
			return stray(name)
		}
	}
	var files []string
	for name, checksum := range expected {
		switch {
		case a.checksums[name] == checksum:
		case strings.HasPrefix(name, filesPart):
			files = append(files, name)
		default:
			return fmt.Errorf("%w: %s is not what was saved", ErrDamaged, name)
		}
	}
	if len(files) > 0 {
		return &damagedFilesError{parts: slices.Sorted(slices.Values(files))}
	}
	return io.EOF
}

func stray(name string) error {
	return fmt.Errorf("%w: %q does not belong in it", ErrDamaged, name)
}

func unpacked(content io.Reader) (io.Reader, error) {
	unzipped, err := gzip.NewReader(content)
	if err != nil {
		return nil, unreadable(err)
	}
	return checkedReader{unzipped}, nil
}

type checkedReader struct {
	input io.Reader
}

func (r checkedReader) Read(target []byte) (int, error) {
	count, err := r.input.Read(target)
	if err != nil && !errors.Is(err, io.EOF) {
		err = unreadable(err)
	}
	return count, err
}

func unreadable(err error) error {
	var disk *fs.PathError
	switch {
	case errors.Is(err, ErrDamaged):
		return err
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return errIncomplete
	case errors.As(err, &disk), errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("read the backup: %w", err)
	default:
		return fmt.Errorf("%w: %w", ErrDamaged, err)
	}
}
