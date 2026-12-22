package files

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var errUnsatisfiable = errors.New("the range lies outside the file")

type section struct {
	start  int64
	length int64
	size   int64
}

func (s section) contentRange() string {
	return fmt.Sprintf("bytes %d-%d/%d", s.start, s.start+s.length-1, s.size)
}

func selectSection(header string, size int64) (section, bool, error) {
	whole := section{length: size, size: size}
	unit, spec, found := strings.Cut(header, "=")
	if !found || !strings.EqualFold(strings.TrimSpace(unit), "bytes") || size == 0 {
		return whole, false, nil
	}
	firstText, lastText, found := strings.Cut(strings.TrimSpace(spec), "-")
	if !found {
		return whole, false, nil
	}
	first, hasFirst := position(firstText)
	last, hasLast := position(lastText)
	switch {
	case hasFirst && lastText == "":
		last = size - 1
	case hasFirst && hasLast && first <= last:
		last = min(last, size-1)
	case firstText == "" && hasLast:
		if last == 0 {
			return section{}, false, errUnsatisfiable
		}
		first, last = max(size-last, 0), size-1
	default:
		return whole, false, nil
	}
	if first >= size {
		return section{}, false, errUnsatisfiable
	}
	return section{start: first, length: last - first + 1, size: size}, true, nil
}

func position(text string) (int64, bool) {
	if text == "" || strings.Trim(text, "0123456789") != "" {
		return 0, false
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return math.MaxInt64, true
	}
	return value, true
}
