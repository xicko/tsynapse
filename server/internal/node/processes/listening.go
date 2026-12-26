package processes

import (
	"cmp"
	"context"
	"net/netip"
	"slices"
)

type listeners struct{ own, foreign []netip.AddrPort }

func (l *listeners) add(place netip.AddrPort, isOwn bool) {
	if isOwn {
		l.own = append(l.own, place)
	} else {
		l.foreign = append(l.foreign, place)
	}
}

func (l *listeners) unshared() []netip.AddrPort {
	slices.SortFunc(l.own, func(a, b netip.AddrPort) int {
		return cmp.Or(cmp.Compare(a.Port(), b.Port()), a.Addr().Compare(b.Addr()))
	})
	return slices.DeleteFunc(slices.Compact(l.own), func(own netip.AddrPort) bool {
		return slices.ContainsFunc(l.foreign, func(foreign netip.AddrPort) bool { return mayTakeFrom(foreign, own) })
	})
}

func mayTakeFrom(foreign, own netip.AddrPort) bool {
	isEverywhere := foreign.Addr().IsUnspecified() || own.Addr().IsUnspecified()
	return foreign.Port() == own.Port() && (isEverywhere || foreign.Addr() == own.Addr())
}

func Listening(ctx context.Context, members []Member) ([]netip.AddrPort, error) {
	if len(members) == 0 {
		return nil, nil
	}
	found, err := listening(ctx, members)
	if err != nil {
		return nil, err
	}
	return found.unshared(), ctx.Err()
}
