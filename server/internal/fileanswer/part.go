package fileanswer

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

var errUnsatisfiable = errors.New("the range lies outside the file")

type Asked struct {
	Range   string
	IfRange string
	ETag    string
}

type Part struct {
	Start  int64
	Length int64

	etag    string
	size    int64
	isWhole bool
}

func PartOf(asked Asked, size int64) (Part, error) {
	requested := asked.Range
	if asked.IfRange != "" && asked.IfRange != asked.ETag {
		requested = ""
	}
	part, err := selectPart(requested, size)
	if err != nil {
		problem := huma.NewError(http.StatusRequestedRangeNotSatisfiable, err.Error())
		return Part{}, huma.ErrorWithHeaders(problem, http.Header{"Content-Range": {fmt.Sprintf("bytes */%d", size)}})
	}
	part.etag = asked.ETag
	return part, nil
}

func (p Part) Begin(response huma.Context, header http.Header) {
	for name, values := range header {
		response.SetHeader(name, values[0])
	}
	response.SetHeader("Accept-Ranges", "bytes")
	response.SetHeader("Content-Length", strconv.FormatInt(p.Length, 10))
	response.SetHeader("ETag", p.etag)
	response.SetHeader("X-Content-Type-Options", "nosniff")
	if p.isWhole {
		response.SetStatus(http.StatusOK)
		return
	}
	response.SetHeader("Content-Range", fmt.Sprintf("bytes %d-%d/%d", p.Start, p.Start+p.Length-1, p.size))
	response.SetStatus(http.StatusPartialContent)
}

func Unchanged(etag string) *huma.StreamResponse {
	return &huma.StreamResponse{Body: func(response huma.Context) {
		response.SetHeader("Cache-Control", askAgain)
		response.SetHeader("ETag", etag)
		response.SetStatus(http.StatusNotModified)
	}}
}

func selectPart(header string, size int64) (Part, error) {
	whole := Part{Length: size, size: size, isWhole: true}
	unit, spec, found := strings.Cut(header, "=")
	if !found || !strings.EqualFold(strings.TrimSpace(unit), "bytes") || size == 0 {
		return whole, nil
	}
	firstText, lastText, found := strings.Cut(strings.TrimSpace(spec), "-")
	if !found {
		return whole, nil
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
			return Part{}, errUnsatisfiable
		}
		first, last = max(size-last, 0), size-1
	default:
		return whole, nil
	}
	if first >= size {
		return Part{}, errUnsatisfiable
	}
	return Part{Start: first, Length: last - first + 1, size: size}, nil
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
