package importer

import (
	"crypto/rand"
	"encoding/binary"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/text/encoding/charmap"
)

const (
	timeBytes   = 6
	latestStamp = 1<<48 - 1
)

func clean(text string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", ""))
}

func cut(text string, limit int) string {
	characters := []rune(text)
	if len(characters) <= limit {
		return text
	}
	return string(characters[:limit-1]) + "…"
}

func firstText(limit int, texts ...string) string {
	for _, text := range texts {
		if text = clean(text); text != "" {
			return cut(text, limit)
		}
	}
	return ""
}

func unmangled(name string) string {
	bytes, err := charmap.ISO8859_1.NewEncoder().Bytes([]byte(name))
	if err != nil || !utf8.Valid(bytes) {
		return name
	}
	return string(bytes)
}

func idAt(moment time.Time) uuid.UUID {
	id := uuid.UUID{}
	_, _ = rand.Read(id[timeBytes:])
	stamp := min(max(moment.UnixMilli(), 0), latestStamp)
	whole := binary.BigEndian.AppendUint64(nil, uint64(stamp))
	copy(id[:timeBytes], whole[len(whole)-timeBytes:])
	id[6] = id[6]&0x0f | 0x70
	id[8] = id[8]&0x3f | 0x80
	return id
}

func notAfter(moment *time.Time, now time.Time) time.Time {
	if moment == nil || moment.After(now) {
		return now
	}
	return *moment
}
