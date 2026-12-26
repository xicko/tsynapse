package sites

import (
	"net/http"
	"slices"
	"strings"
	"sync"
)

const (
	mostCookies   = 200
	longestCookie = 4096
)

type cookies struct {
	mutex sync.Mutex
	set   []string
}

func (c *cookies) note(header http.Header) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	for _, line := range header.Values("Set-Cookie") {
		written, _, _ := strings.Cut(line, ";")
		if cookie := strings.TrimSpace(written); len(cookie) <= longestCookie {
			c.set = append(slices.DeleteFunc(c.set, func(known string) bool { return known == cookie }), cookie)
		}
	}
	c.set = slices.Delete(c.set, 0, max(0, len(c.set)-mostCookies))
}

func (c *cookies) keepOwn(header http.Header) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	var own []string
	for _, line := range header.Values("Cookie") {
		for sent := range strings.SplitSeq(line, ";") {
			if cookie := strings.TrimSpace(sent); slices.Contains(c.set, cookie) {
				own = append(own, cookie)
			}
		}
	}
	header.Del("Cookie")
	if len(own) > 0 {
		header.Set("Cookie", strings.Join(own, "; "))
	}
}
