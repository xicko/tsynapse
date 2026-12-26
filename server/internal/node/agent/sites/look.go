package sites

import (
	"context"
	"io"
	"maps"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/pagetitle"
)

const (
	lookPatience = 4 * time.Second
	lookAgain    = 30 * time.Second
	readAtMost   = 256 << 10
	mostLooked   = 20
	htmlType     = "text/html"
)

type Site struct {
	Port   uint16
	Title  string
	IsOpen bool

	isPage   bool
	lookedAt time.Time
}

func (k *Keeper) Look(ctx context.Context, sessionID, deviceID string, places []netip.AddrPort) []Site {
	k.mutex.Lock()
	before := k.known[sessionID]
	k.mutex.Unlock()
	places = places[:min(len(places), mostLooked)]
	seen := make([]Site, len(places))
	var group sync.WaitGroup
	for index, place := range places {
		if known, isKnown := before[place]; isKnown && (known.isPage || time.Since(known.lookedAt) < lookAgain) {
			seen[index] = known
			continue
		}
		group.Go(func() { seen[index] = lookAt(ctx, place) })
	}
	group.Wait()
	now := make(map[netip.AddrPort]Site, len(places))
	pages := map[uint16]Site{}
	open := k.openPorts(sessionID, deviceID)
	for index, place := range places {
		now[place] = seen[index]
		if _, isListed := pages[place.Port()]; seen[index].isPage && !isListed {
			listed := seen[index]
			listed.IsOpen = open[listed.Port]
			pages[place.Port()] = listed
		}
	}
	k.mutex.Lock()
	k.known[sessionID] = now
	k.mutex.Unlock()
	return slices.SortedFunc(maps.Values(pages), func(a, b Site) int { return int(a.Port) - int(b.Port) })
}

func lookAt(ctx context.Context, place netip.AddrPort) Site {
	found := Site{Port: place.Port(), lookedAt: time.Now()}
	ctx, cancel := context.WithTimeout(ctx, lookPatience)
	defer cancel()
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp", reachable(place).String())
		}},
	}
	address := url.URL{Scheme: "http", Host: net.JoinHostPort(usualHostName, strconv.Itoa(int(place.Port()))), Path: "/"}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), http.NoBody)
	if err != nil {
		return found
	}
	request.Header.Set("Accept", htmlType)
	response, err := client.Do(request)
	if err != nil {
		return found
	}
	defer func() { _ = response.Body.Close() }()
	mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	found.isPage = mediaType == htmlType || response.StatusCode/100 == 3 && response.Header.Get("Location") != ""
	if mediaType == htmlType {
		found.Title = pagetitle.In(io.LimitReader(response.Body, readAtMost))
	}
	return found
}
