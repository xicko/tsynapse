package agent

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	textLimit     = nodelink.InstructionsLimit
	newTextMode   = 0o644
	byteOrderMark = "\uFEFF"
	windowsLine   = "\r\n"
)

var (
	errTextLarge     = nodelink.Errorf(nodelink.CodeUnfit, "instructions for agents may have at most %d KB", textLimit>>10)
	errTextElsewhere = nodelink.Errorf(nodelink.CodeForbidden, "this file leads out of the folders where agents may work")
	errTextGone      = nodelink.Errorf(nodelink.CodeNotFound, "this file is no longer on the computer")
	errTextUnfit     = nodelink.Errorf(nodelink.CodeUnfit, "this file cannot be read as text")
	errTextReadOnly  = nodelink.Errorf(nodelink.CodeForbidden, "this file cannot be written on the computer")

	plainTexts = &showable{
		endings: []string{".md"}, atMost: textLimit, check: checkText,
		other: errTextUnfit, elsewhere: errTextElsewhere, gone: errTextGone, large: errTextLarge,
	}
)

type textFile struct {
	path   string
	within []string
}

func homeOfUser() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	resolved, err := filepath.EvalSymlinks(home)
	if err != nil {
		return nil
	}
	return []string{resolved}
}

func checkText(content []byte) error {
	if !utf8.Valid(content) || bytes.ContainsRune(content, 0) {
		return errTextUnfit
	}
	return nil
}

func (f textFile) read() ([]byte, error) {
	content, err := plainTexts.readFrom(f.within, f.path)
	if errors.Is(err, errTextGone) {
		if _, err := os.Lstat(f.path); err == nil {
			return nil, errTextUnfit
		}
	}
	return content, err
}

func (f textFile) save(version, text string) (isSaved bool, err error) {
	before, err := f.read()
	isNew := errors.Is(err, errTextGone)
	if err != nil && !isNew {
		return false, err
	}
	if isNew != (version == "") || !isNew && sumOf(before) != version {
		return false, nil
	}
	content := onDisk(text, before)
	if len(content) > textLimit {
		return false, errTextLarge
	}
	path := whereItIs(f.path)
	folder, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return false, fmt.Errorf("open the folder of a text: %w", withoutPath(err))
	}
	defer func() { _ = folder.Close() }()
	name := filepath.Base(path)
	if isNew {
		err = writeNew(folder, name, content, newTextMode)
		if errors.Is(err, fs.ErrExist) {
			return false, nil
		}
		return err == nil, err
	}
	return f.replace(folder, name, content, version)
}

func (f textFile) replace(folder *os.Root, name string, content []byte, version string) (isSaved bool, err error) {
	writable, err := folder.OpenFile(name, os.O_WRONLY, 0)
	if err != nil {
		return false, notWritten("open a text", err)
	}
	details, err := writable.Stat()
	if err := errors.Join(err, writable.Close()); err != nil {
		return false, fmt.Errorf("look at a text: %w", withoutPath(err))
	}
	unfinished := "." + name + ".tsynapse"
	if err := folder.Remove(unfinished); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("clear the place for a text: %w", withoutPath(err))
	}
	defer func() {
		if !isSaved {
			_ = folder.Remove(unfinished)
		}
	}()
	if err := writeNew(folder, unfinished, content, details.Mode().Perm()); err != nil {
		return false, err
	}
	if now, err := f.read(); err != nil || sumOf(now) != version {
		return false, nil
	}
	if err := folder.Rename(unfinished, name); err != nil {
		return false, fmt.Errorf("put a text in place: %w", withoutPath(err))
	}
	return true, nil
}

func writeNew(folder *os.Root, name string, content []byte, mode fs.FileMode) error {
	file, err := folder.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return notWritten("create a text", err)
	}
	_, err = file.Write(content)
	if err := errors.Join(err, file.Chmod(mode), file.Sync(), file.Close()); err != nil {
		return errors.Join(fmt.Errorf("write a text: %w", withoutPath(err)), folder.Remove(name))
	}
	return nil
}

func notWritten(doing string, err error) error {
	if errors.Is(err, fs.ErrPermission) {
		return errTextReadOnly
	}
	return fmt.Errorf("%s: %w", doing, withoutPath(err))
}

func sumOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func inApp(content []byte) string {
	return strings.ReplaceAll(strings.TrimPrefix(string(content), byteOrderMark), windowsLine, "\n")
}

func onDisk(text string, before []byte) []byte {
	text = strings.ReplaceAll(text, windowsLine, "\n")
	if bytes.Contains(before, []byte(windowsLine)) {
		text = strings.ReplaceAll(text, "\n", windowsLine)
	}
	if bytes.HasPrefix(before, []byte(byteOrderMark)) {
		text = byteOrderMark + text
	}
	return []byte(text)
}
