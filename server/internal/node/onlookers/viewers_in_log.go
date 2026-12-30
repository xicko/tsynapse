package onlookers

import (
	"context"
	"encoding/json"
	"net/netip"
	"regexp"
)

var viewerCame = regexp.MustCompile(`^Authentication: SUCCEEDED :: .* :: Viewer Address: (\S+) :: Type: [^:]*$`)

type logEntry struct {
	Message string `json:"eventMessage"`
}

type followLog func(ctx context.Context, each func(line []byte)) error

func (f followLog) viewers(ctx context.Context, came func(netip.Addr)) error {
	return f(ctx, func(line []byte) {
		if address, isViewer := viewerIn(line); isViewer {
			came(address)
		}
	})
}

func viewerIn(line []byte) (netip.Addr, bool) {
	var read logEntry
	if err := json.Unmarshal(line, &read); err != nil {
		return netip.Addr{}, false
	}
	found := viewerCame.FindStringSubmatch(read.Message)
	if found == nil {
		return netip.Addr{}, false
	}
	address, err := netip.ParseAddr(found[1])
	return address.Unmap().WithZone(""), err == nil
}
