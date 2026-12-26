package usual

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os/user"
	"slices"
	"strconv"
	"time"

	connections "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

const (
	listens       = "LISTEN"
	isEstablished = "ESTABLISHED"

	startTolerance = time.Minute
)

type program struct {
	ID      int32     `json:"id"`
	Started time.Time `json:"started"`
}

func (p program) isSameAs(other program) bool {
	return p.ID == other.ID && p.Started.Sub(other.Started).Abs() < startTolerance
}

func (s Server) port() (uint32, bool) {
	host, written, err := net.SplitHostPort(s.address)
	if err != nil || s.network == socketFile {
		return 0, false
	}
	address, err := netip.ParseAddr(host)
	isHere := host == "localhost" || err == nil && address.IsLoopback()
	port, err := strconv.ParseUint(written, 10, 16)
	return uint32(port), isHere && err == nil
}

func (s Server) ownProgram(ctx context.Context) (found program, clients int, isFound bool, err error) {
	port, isHere := s.port()
	if !isHere {
		return program{}, 0, false, nil
	}
	open, err := connections.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return program{}, 0, false, fmt.Errorf("look who listens on port %d: %w", port, err)
	}
	open = slices.DeleteFunc(open, func(one connections.ConnectionStat) bool { return one.Laddr.Port != port })
	for _, one := range open {
		switch {
		case one.Status == isEstablished:
			clients++
		case one.Status == listens && one.Pid != 0:
			found.ID = one.Pid
		}
	}
	if found.ID == 0 {
		return program{}, 0, false, nil
	}
	started, isOwn := startOfOwn(ctx, found.ID)
	found.Started = started
	return found, clients, isOwn, ctx.Err()
}

func startOfOwn(ctx context.Context, id int32) (started time.Time, isOwn bool) {
	other := &process.Process{Pid: id}
	account, err := other.UsernameWithContext(ctx)
	if err != nil {
		return time.Time{}, false
	}
	own, err := user.Current()
	if err != nil || own.Username != account {
		return time.Time{}, false
	}
	milliseconds, err := other.CreateTimeWithContext(ctx)
	return time.UnixMilli(milliseconds), err == nil
}
