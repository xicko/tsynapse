package adb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	noPort       = "adb:no-port"
	unconfirmed  = "adb:unconfirmed-port"
	noComputer   = "adb:no-computer"
	olderNode    = "adb:older-node"
	offline      = "adb:offline"
	refused      = "adb:refused"
	silent       = "adb:silent"
	unpaired     = "adb:unpaired"
	wrongCode    = "adb:wrong-code"
	notPairing   = "adb:not-pairing"
	otherPort    = "adb:other-port"
	notAllowed   = "adb:not-allowed"
	notReady     = "adb:not-ready"
	unfinished   = "adb:unfinished"
	stillLocked  = "adb:still-locked"
	lockUnknown  = "adb:lock-unknown"
	hiddenScreen = "adb:lock-screen-hidden"
)

const (
	noHandshake   = "the device did not answer"
	didNotFinish  = "adb did not finish within"
	usualPort     = 5555
	refusedDetail = "ADB is closed on this phone. Android closes it when it restarts."
	silentDetail  = "This phone is online, but its ADB port does not answer. The firewall of the phone blocks it, or the phone has a new Tailscale address."
	pairingDetail = "Pair this phone first. It answers on a port of Wireless debugging, which lets in only computers that were paired."
	offlineDetail = "This phone is offline."
	codeDetail    = "The phone did not take this. Either one of the 6 digits is wrong, or the port belongs to another page. Both stand in the window with the code."
	otherDetail   = "This is the port that ADB itself answers on. The window with the code shows another one, also after a colon."
	dialogDetail  = " The window with the code has to stay open on the phone, and its port is another one each time."

	onlyTailnetDetail = "The phone does not answer on this port over Tailscale, and none of your computers is in the same network as the phone to try it there."
	nowhereDetail     = "The phone answers on this port neither over Tailscale nor in its own network."
)

var (
	refusedWords = []string{"refused"}
	silentWords  = []string{"timed out", didNotFinish, "did not properly respond", "no route to host", "host is down", "unreachable"}
)

type weight int

const (
	nobodyTried weight = iota
	computerLeft
	phoneSilent
	phoneUnclear
	phoneRefused
	phoneUnpaired
)

type obstacle struct {
	weight weight
	err    error
}

func (o obstacle) or(other obstacle) obstacle {
	if other.weight >= o.weight {
		return other
	}
	return o
}

func (o obstacle) explain(phone target) error {
	if !phone.online && (o.weight == phoneSilent || o.weight == phoneUnclear) {
		return errOffline()
	}
	return o.err
}

func obstacleTo(phone target, err error) obstacle {
	var refusal *nodelink.Error
	switch {
	case errors.Is(err, nodelink.ErrDisconnected), errors.Is(err, context.Canceled):
		return obstacle{weight: computerLeft, err: core.NodeError(err)}
	case errors.Is(err, context.DeadlineExceeded):
		return obstacle{weight: phoneSilent, err: errSilent()}
	case !errors.As(err, &refusal) || refusal.Code != nodelink.CodeUnavailable:
		return obstacle{weight: phoneUnclear, err: core.NodeError(err)}
	}
	words := strings.ToLower(refusal.Message)
	switch {
	case containsAny(words, refusedWords):
		return obstacle{weight: phoneRefused, err: core.Problem(http.StatusServiceUnavailable, refused, refusedDetail)}
	case containsAny(words, silentWords):
		return obstacle{weight: phoneSilent, err: errSilent()}
	case strings.HasSuffix(words, noHandshake) && phone.mayNeedPairing():
		return obstacle{weight: phoneUnpaired, err: core.Problem(http.StatusConflict, unpaired, pairingDetail)}
	default:
		return obstacle{weight: phoneUnclear, err: core.NodeError(err)}
	}
}

func containsAny(text string, words []string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func errOffline() error {
	return core.Problem(http.StatusServiceUnavailable, offline, offlineDetail)
}

func errSilent() error {
	return core.Problem(http.StatusServiceUnavailable, silent, silentDetail)
}

func errNoNode() error {
	return core.Problem(http.StatusServiceUnavailable, noComputer, "no node that can run ADB is connected")
}

func errNotReady() error {
	return core.Problem(http.StatusServiceUnavailable, notReady, "the device is not ready for ADB yet")
}

func (s *Service) errNotAllowed(ctx context.Context, nodeID string) error {
	detail := fmt.Sprintf("the device has not allowed %s yet, accept the prompt on its screen", s.nameOf(ctx, nodeID))
	return core.Problem(http.StatusConflict, notAllowed, detail)
}

func (s *Service) errOlderNode(ctx context.Context, nodeID string) error {
	detail := fmt.Sprintf("The command was stopped after %d seconds. %s runs an older version of tsyn, which does not keep what was printed until then.", int(commandTimeout.Seconds()), s.nameOf(ctx, nodeID))
	return core.Problem(http.StatusGatewayTimeout, olderNode, detail)
}

func (s *Service) nameOf(ctx context.Context, nodeID string) string {
	if node, err := s.dependencies.Devices.Find(ctx, nodeID); err == nil {
		return node.DisplayName()
	}
	return nodeID
}
