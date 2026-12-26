package usual

import (
	"context"
	"fmt"
	"math"
	"net/netip"
	"os/user"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	connections "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

const (
	listens       = "LISTEN"
	isEstablished = "ESTABLISHED"
	everyAddress  = "*"

	startTolerance = 5 * time.Second
)

type program struct {
	ID      int32         `json:"id"`
	Started time.Duration `json:"started"`
}

func (p program) isSameAs(other program) bool {
	return p.ID == other.ID && (p.Started-other.Started).Abs() < startTolerance
}

func (s Server) place() (at netip.AddrPort, isHere bool) {
	at, err := netip.ParseAddrPort(s.address)
	return at, s.network != socketFile && err == nil && at.Addr().IsLoopback()
}

func (s Server) IsOwn(ctx context.Context) (bool, error) {
	_, _, isFound, err := s.ownProgram(ctx)
	return isFound, err
}

func (s Server) ownProgram(ctx context.Context) (found program, clients []uint32, isFound bool, err error) {
	at, isHere := s.place()
	if !isHere {
		return program{}, nil, false, nil
	}
	open, err := connections.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return program{}, nil, false, fmt.Errorf("look who listens on %s: %w", at, err)
	}
	id := listenerAt(at, open)
	if id == 0 {
		return program{}, nil, false, ctx.Err()
	}
	started, isOwn := startOfOwn(ctx, id)
	return program{ID: id, Started: started}, clientsOf(id, at, open), isOwn, ctx.Err()
}

func clientsOf(id int32, at netip.AddrPort, open []connections.ConnectionStat) []uint32 {
	var ports []uint32
	for _, one := range open {
		if one.Status != isEstablished {
			continue
		}
		if one.Pid == id && one.Laddr.Port == uint32(at.Port()) {
			ports = append(ports, one.Raddr.Port)
		}
		if one.Raddr.Port == uint32(at.Port()) && isLoopback(one.Raddr.IP) {
			ports = append(ports, one.Laddr.Port)
		}
	}
	return ports
}

func isLoopback(host string) bool {
	address, err := netip.ParseAddr(host)
	return err == nil && address.Unmap().IsLoopback()
}

func listenerAt(at netip.AddrPort, open []connections.ConnectionStat) (id int32) {
	for _, one := range open {
		if one.Status != listens || one.Laddr.Port != uint32(at.Port()) {
			continue
		}
		listened, err := netip.ParseAddr(one.Laddr.IP)
		switch {
		case err == nil && listened.Unmap() == at.Addr():
			return one.Pid
		case one.Laddr.IP == everyAddress, err == nil && listened.IsUnspecified():
			id = one.Pid
		}
	}
	return id
}

func startOfOwn(ctx context.Context, id int32) (started time.Duration, isOwn bool) {
	other := &process.Process{Pid: id}
	account, err := other.UsernameWithContext(ctx)
	if err != nil {
		return 0, false
	}
	own, err := user.Current()
	if err != nil || own.Username != account {
		return 0, false
	}
	started, err = startOf(ctx, other)
	return started, err == nil
}

func startOf(ctx context.Context, running *process.Process) (time.Duration, error) {
	milliseconds, err := running.CreateTimeWithContext(ctx)
	started := time.Duration(milliseconds) * time.Millisecond
	if err != nil || runtime.GOOS != "linux" {
		return started, err
	}
	boot, err := host.BootTimeWithContext(ctx)
	return started - time.Duration(min(boot, math.MaxUint32))*time.Second, err
}
