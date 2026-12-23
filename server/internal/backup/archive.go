package backup

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"maps"
	"time"
)

const (
	manifestName  = "backup.json"
	checksumsName = "checksums.json"
	databasePart  = "database/"
	filesPart     = "files/"

	formatVersion    = 1
	largestManifest  = 1 << 20
	largestChecksums = 256 << 20
	entryMode        = 0o600
)

var errIncomplete = errors.New("the backup is not complete, it ends too early")

type table struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
}

type manifest struct {
	Format      int       `json:"format"`
	Version     string    `json:"version"`
	CreatedAt   time.Time `json:"createdAt"`
	Migrations  []int64   `json:"migrations"`
	FileStoreID string    `json:"fileStoreId"`
	Tables      []table   `json:"tables"`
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
	return a.add(name, int64(len(encoded)), bytes.NewReader(encoded))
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
	if err != nil || name != manifestName {
		return nil, described, errors.New("this is not a backup of tsynapse")
	}
	if err := json.NewDecoder(io.LimitReader(content, largestManifest)).Decode(&described); err != nil {
		return nil, described, fmt.Errorf("read what the backup contains: %w", err)
	}
	if described.Format != formatVersion {
		return nil, described, fmt.Errorf("the backup has format %d, this version reads format %d", described.Format, formatVersion)
	}
	return archive, described, nil
}

func (a *archiveReader) next() (string, io.Reader, error) {
	if err := a.closeCurrent(); err != nil {
		return "", nil, err
	}
	header, err := a.input.Next()
	if err != nil {
		return "", nil, incomplete(err)
	}
	if header.Name == checksumsName {
		return "", nil, a.verify()
	}
	if _, repeated := a.checksums[header.Name]; repeated || header.Typeflag != tar.TypeReg {
		return "", nil, fmt.Errorf("%q does not belong in a backup", header.Name)
	}
	a.current, a.digest = header.Name, sha256.New()
	return header.Name, io.TeeReader(completeReader{a.input}, a.digest), nil
}

func (a *archiveReader) closeCurrent() error {
	if a.digest == nil {
		return nil
	}
	if _, err := io.Copy(a.digest, a.input); err != nil {
		return incomplete(err)
	}
	a.checksums[a.current] = hex.EncodeToString(a.digest.Sum(nil))
	a.digest = nil
	return nil
}

func (a *archiveReader) verify() error {
	var expected map[string]string
	if err := json.NewDecoder(io.LimitReader(a.input, largestChecksums)).Decode(&expected); err != nil {
		return incomplete(err)
	}
	for name, checksum := range a.checksums {
		if expected[name] != checksum {
			return fmt.Errorf("the backup is damaged: %s is not what was saved", name)
		}
	}
	if len(expected) != len(a.checksums) {
		return errors.New("the backup is damaged: a part is missing")
	}
	return io.EOF
}

type completeReader struct {
	input io.Reader
}

func (r completeReader) Read(target []byte) (int, error) {
	count, err := r.input.Read(target)
	if err != nil && !errors.Is(err, io.EOF) {
		err = incomplete(err)
	}
	return count, err
}

func incomplete(err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return errIncomplete
	}
	return fmt.Errorf("read the backup: %w", err)
}
