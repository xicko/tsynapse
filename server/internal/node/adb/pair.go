package adb

import (
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"regexp"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	pairTimeout  = 8 * time.Second
	knockTimeout = 2 * time.Second

	pairedWords  = "Successfully paired"
	unknownWords = "unknown command"
)

var (
	pairingCode = regexp.MustCompile(`^[0-9]{6}$`)

	errBadPairing = nodelink.Errorf(nodelink.CodeInvalid, "pairing needs an address with a port and 6 digits")
	errNotPairing = nodelink.Errorf(nodelink.CodeUnavailable, "nobody answers on the pairing port")
)

func (e *Executor) pair(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.ADBPair
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errInvalidRequest
	}
	address, err := netip.ParseAddrPort(request.Address)
	if err != nil || address.Port() == 0 || !pairingCode.MatchString(request.Code) {
		return nil, errBadPairing
	}
	result, err := e.controlWith(ctx, true, pairTimeout, request.Code+"\n", "pair", address.String())
	switch {
	case nodelink.IsADBTooOld(err):
		return nodelink.ADBPaired{IsTooOld: true}, nil
	case err != nil:
		return nil, err
	case strings.Contains(result.Output, pairedWords):
		return nodelink.ADBPaired{IsPaired: true}, nil
	case strings.Contains(result.Output, unknownWords):
		return nodelink.ADBPaired{IsTooOld: true}, nil
	case answers(ctx, address):
		return nodelink.ADBPaired{}, nil
	default:
		return nil, errNotPairing
	}
}

func answers(ctx context.Context, address netip.AddrPort) bool {
	connection, err := (&net.Dialer{Timeout: knockTimeout}).DialContext(ctx, "tcp", address.String())
	if err != nil {
		return false
	}
	_ = connection.Close()
	return true
}
