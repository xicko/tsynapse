package logins

import (
	"context"
	"encoding/json"
	"net/netip"
	"regexp"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const logTime = "2006-01-02 15:04:05.999999-0700"

var viewerCame = regexp.MustCompile(`^Authentication: SUCCEEDED :: .* :: Viewer Address: (\S+) :: Type: [^:]*$`)

type sharedScreen struct {
	follow func(ctx context.Context, each func(line []byte)) error
}

type logEntry struct {
	Message string `json:"eventMessage"`
	At      string `json:"timestamp"`
}

func (s *sharedScreen) watch(ctx context.Context, began func(), tell func(session)) error {
	hasBegun := false
	return s.follow(ctx, func(line []byte) {
		if !hasBegun {
			hasBegun = true
			began()
		}
		if login, isLogin := viewerIn(line); isLogin {
			tell(session{login: login})
		}
	})
}

func viewerIn(line []byte) (nodelink.Login, bool) {
	var read logEntry
	if err := json.Unmarshal(line, &read); err != nil {
		return nodelink.Login{}, false
	}
	found := viewerCame.FindStringSubmatch(read.Message)
	at, err := time.Parse(logTime, read.At)
	if found == nil || err != nil {
		return nodelink.Login{}, false
	}
	login := nodelink.Login{Service: nodelink.LoginScreen, At: at.UTC()}
	if address, err := netip.ParseAddr(found[1]); err == nil {
		login.Address = address.Unmap().WithZone("")
	}
	return login, true
}
