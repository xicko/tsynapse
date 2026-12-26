package notifications

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	spoolName        = "notifications.jsonl"
	replacementName  = spoolName + ".new"
	longestSpoolLine = 1 << 20

	folderOfTheNode = "tsynapse-node"
	folderOfTheApp  = "tsynapse-app"
)

type spoolLine struct {
	Hub      string                         `json:"hub,omitempty"`
	Queue    string                         `json:"queue"`
	Sequence int64                          `json:"sequence"`
	StoredAt time.Time                      `json:"storedAt"`
	Content  *nodelink.MirroredNotification `json:"content"`
}

type spool struct {
	folder string
}

func spoolFolder(settings config.Node) func() (string, error) {
	name := folderOfTheNode
	if hasOwnFolder(settings) {
		name = folderOfTheApp
	}
	return func() (string, error) { return cacheFolder(name) }
}

func hasOwnFolder(settings config.Node) bool {
	return OnlyTheAppReads && settings.StopWithInput
}

func cacheFolder(name string) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find the folder for waiting notifications: %w", err)
	}
	return filepath.Join(base, name), nil
}

func TakeOver(settings config.Node, logger *slog.Logger) {
	if !hasOwnFolder(settings) {
		return
	}
	earlier, err := cacheFolder(folderOfTheNode)
	if err == nil {
		own := filepath.Join(filepath.Dir(earlier), folderOfTheApp)
		err = (&spool{folder: earlier}).moveTo(&spool{folder: own})
	}
	if err != nil {
		logger.Warn("notifications that waited before an update stay on the disk", "error", err)
	}
}

func (s *spool) moveTo(next *spool) error {
	entries, _, err := s.load()
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		later, _, err := next.load()
		if err != nil {
			return err
		}
		if err := next.write(append(entries, later...), true); err != nil {
			return err
		}
	}
	return s.remove()
}

func (s *spool) load() (entries []*waiting, complete bool, err error) {
	file, err := os.Open(filepath.Join(s.folder, spoolName))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, true, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("open the waiting notifications: %w", err)
	}
	defer func() { _ = file.Close() }()

	complete = true
	lines := bufio.NewReader(file)
	for {
		line, err := lines.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return entries, false, fmt.Errorf("read the waiting notifications: %w", err)
		}
		entry := parseSpoolLine(line)
		if entry != nil {
			entries = append(entries, entry)
		}
		if err != nil {
			return entries, complete && len(line) == 0, nil
		}
		complete = complete && entry != nil
	}
}

func parseSpoolLine(line []byte) *waiting {
	if len(line) > longestSpoolLine {
		return nil
	}
	opened, err := unseal(bytes.TrimSpace(line))
	if err != nil {
		return nil
	}
	var read spoolLine
	if json.Unmarshal(opened, &read) != nil || read.Content == nil || read.Queue == "" || read.Sequence < 1 {
		return nil
	}
	entry, err := newWaiting(*read.Content, read.StoredAt)
	if err != nil {
		return nil
	}
	entry.hub, entry.queue, entry.sequence, entry.saved = read.Hub, read.Queue, read.Sequence, true
	return entry
}

func (s *spool) write(entries []*waiting, replace bool) error {
	if err := os.MkdirAll(s.folder, 0o700); err != nil {
		return fmt.Errorf("create the folder for waiting notifications: %w", err)
	}
	folder, err := os.OpenRoot(s.folder)
	if err != nil {
		return fmt.Errorf("open the folder for waiting notifications: %w", err)
	}
	defer func() { _ = folder.Close() }()
	if !replace {
		return writeSpool(folder, spoolName, os.O_APPEND, entries)
	}
	if err := writeSpool(folder, replacementName, os.O_TRUNC, entries); err != nil {
		return errors.Join(err, folder.Remove(replacementName))
	}
	if err := folder.Rename(replacementName, spoolName); err != nil {
		return fmt.Errorf("replace the waiting notifications: %w", err)
	}
	return nil
}

func writeSpool(folder *os.Root, name string, how int, entries []*waiting) error {
	file, err := folder.OpenFile(name, os.O_CREATE|os.O_WRONLY|how, 0o600)
	if err != nil {
		return fmt.Errorf("open the file for waiting notifications: %w", err)
	}
	if err := errors.Join(writeSpoolLines(file, entries), file.Close()); err != nil {
		return fmt.Errorf("write the waiting notifications: %w", err)
	}
	return nil
}

func writeSpoolLines(file *os.File, entries []*waiting) error {
	writer := bufio.NewWriter(file)
	for _, entry := range entries {
		encoded, err := json.Marshal(spoolLine{
			Hub: entry.hub, Queue: entry.queue, Sequence: entry.sequence, StoredAt: entry.storedAt, Content: &entry.content,
		})
		if err != nil {
			return fmt.Errorf("encode a waiting notification: %w", err)
		}
		sealed, err := seal(encoded)
		if err != nil {
			return err
		}
		if _, err := writer.Write(append(sealed, '\n')); err != nil {
			return err
		}
	}
	return errors.Join(writer.Flush(), file.Sync())
}

func (s *spool) remove() error {
	for _, name := range []string{replacementName, spoolName} {
		if err := os.Remove(filepath.Join(s.folder, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove the waiting notifications: %w", err)
		}
	}
	return nil
}

func (s *spool) removeIfOld(now time.Time) error {
	details, err := os.Stat(filepath.Join(s.folder, spoolName))
	if errors.Is(err, fs.ErrNotExist) || (err == nil && now.Sub(details.ModTime()) < longestWait) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("look at the waiting notifications: %w", err)
	}
	return s.remove()
}
