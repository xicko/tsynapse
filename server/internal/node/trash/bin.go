//go:build !darwin

package trash

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io/fs"
	"path/filepath"
	"time"
	"unicode/utf16"

	"github.com/xicko/tsynapse/server/internal/node/freename"
)

const (
	noteVersion     = 2
	randomLetters   = 6
	longestPath     = 1 << 15
	notePrefix      = "$I"
	contentPrefix   = "$R"
	from1601To1970  = 11_644_473_600
	ticksEachSecond = 10_000_000
)

func throwIntoBin(path, bin string, size int64, now time.Time) (Thrown, error) {
	into, err := freename.Open(bin)
	if err != nil {
		return Thrown{}, errors.Join(ErrNone, err)
	}
	defer func() { _ = into.Close() }()
	note, err := binNote(path, size, now)
	if err != nil {
		return Thrown{}, err
	}
	for range mostNames {
		name := rand.Text()[:randomLetters] + filepath.Ext(path)
		if err := writeNote(into.Root, notePrefix+name, note); errors.Is(err, fs.ErrExist) {
			continue
		} else if err != nil {
			return Thrown{}, err
		}
		err := put(path, into, contentPrefix+name)
		if err == nil {
			return Thrown{From: path, Kept: filepath.Join(bin, contentPrefix+name), Note: filepath.Join(bin, notePrefix+name)}, nil
		}
		if err = errors.Join(err, into.Root.Remove(notePrefix+name)); !errors.Is(err, fs.ErrExist) {
			return Thrown{}, err
		}
	}
	return Thrown{}, fs.ErrExist
}

func binNote(path string, size int64, now time.Time) ([]byte, error) {
	letters := append(utf16.Encode([]rune(path)), 0)
	if len(letters) > longestPath {
		return nil, fs.ErrInvalid
	}
	var count uint32
	for range letters {
		count++
	}
	var note bytes.Buffer
	for _, part := range []any{int64(noteVersion), size, (now.Unix()+from1601To1970)*ticksEachSecond + int64(now.Nanosecond())/100, count, letters} {
		if err := binary.Write(&note, binary.LittleEndian, part); err != nil {
			return nil, err
		}
	}
	return note.Bytes(), nil
}
