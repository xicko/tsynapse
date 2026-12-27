package httpx

import (
	"net/http"
	"strconv"
	"strings"
)

func Takes(request *http.Request, wanted string) bool {
	for offer := range strings.SplitSeq(strings.Join(request.Header.Values("Accept-Encoding"), ","), ",") {
		coding, quality, _ := strings.Cut(offer, ";")
		if !strings.EqualFold(strings.TrimSpace(coding), wanted) {
			continue
		}
		value, weighted := strings.CutPrefix(strings.ReplaceAll(quality, " ", ""), "q=")
		if !weighted {
			return true
		}
		weight, err := strconv.ParseFloat(value, 64)
		return err == nil && weight > 0
	}
	return false
}
