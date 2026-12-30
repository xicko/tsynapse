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
	olderADB     = "adb:older-adb"
	offline      = "adb:offline"
	refused      = "adb:refused"
	debuggingOff = "adb:wireless-debugging-off"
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
	noHandshake          = "the device did not answer"
	didNotFinish         = "adb did not finish within"
	usualPort            = 5555
	noPortDetail         = "no ADB port of this device is known. Open wireless ADB on it, or type the port. A phone with Android 10 or newer needs none while it is on the cable of one of your computers"
	refusedDetail        = "ADB is closed on this phone. Android closes it when it restarts."
	debuggingOffDetail   = "Wireless debugging is off on this phone."
	debuggingMovedDetail = "Wireless debugging is off on this phone, or it has a new port."
	silentDetail         = "This phone is online, but its ADB port does not answer. The firewall of the phone blocks it, or the phone has a new Tailscale address."
	pairingDetail        = "This phone lets in only paired computers."
	offlineDetail        = "This phone is offline."
	codeDetail           = "Wrong code or port. Both are in the window with the code."
	otherDetail          = "This port is from the page before. The window with the code shows another one."

	nowhereDetail       = "Nothing answers on this port. Keep the window with the code open. Its port is a new one each time."
	overTailscaleDetail = "Nothing answers on this port over Tailscale. Keep the window with the code open. Its port is a new one each time."
	besideDetail        = "%s %s is in the network of the phone and can try it there."
	noneAllowedDetail   = "The phone allows none of the computers that are connected now. Wait for one that it allows. The owner can allow another one by opening the phone in the app."
	leftDetail          = "This computer is not connected any more. Choose another one."
	olderADBDetail      = "The adb on %s is too old. Update it."
)

var (
	refusedWords = []string{"refused"}
	silentWords  = []string{"timed out", didNotFinish, "did not properly respond", "no route to host", "host is down", "unreachable"}
)

type weight int

const (
	nobodyTried weight = iota
	computerLeft
	computerOutdated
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

func (s *Service) obstacleAt(ctx context.Context, nodeID string, phone target, err error) obstacle {
	if nodelink.IsADBTooOld(err) {
		return obstacle{weight: computerOutdated, err: s.errOlderADB(ctx, nodeID)}
	}
	return obstacleTo(phone, err)
}

func obstacleTo(phone target, err error) obstacle {
	var refusal *nodelink.Error
	switch {
	case errors.Is(err, nodelink.ErrDisconnected), errors.Is(err, context.Canceled):
		return obstacle{weight: computerLeft, err: core.NodeError(err)}
	case errors.Is(err, context.DeadlineExceeded):
		return obstacle{weight: phoneSilent, err: errSilentOn(phone)}
	case !errors.As(err, &refusal) || refusal.Code != nodelink.CodeUnavailable:
		return obstacle{weight: phoneUnclear, err: core.NodeError(err)}
	}
	words := strings.ToLower(refusal.Message)
	switch {
	case containsAny(words, refusedWords):
		return obstacle{weight: phoneRefused, err: errRefused(phone)}
	case containsAny(words, silentWords):
		return obstacle{weight: phoneSilent, err: errSilentOn(phone)}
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

func (t target) onlyNeedsTheSwitch() bool { return t.isOff && t.mayNeedPairing() }

func (t target) debuggingDetail() string {
	if t.mayBeOn {
		return debuggingMovedDetail
	}
	return debuggingOffDetail
}

func errSilentOn(phone target) error {
	if phone.onlyNeedsTheSwitch() {
		return errDebuggingOff(phone.debuggingDetail())
	}
	return errSilent()
}

func errRefused(phone target) error {
	switch {
	case phone.onlyNeedsTheSwitch():
		return errDebuggingOff(phone.debuggingDetail())
	case phone.pairs:
		return errDebuggingOff(debuggingMovedDetail)
	default:
		return core.Problem(http.StatusServiceUnavailable, refused, refusedDetail)
	}
}

func errDebuggingOff(detail string) error {
	return core.Problem(http.StatusConflict, debuggingOff, detail)
}

func errOffline() error {
	return core.Problem(http.StatusServiceUnavailable, offline, offlineDetail)
}

func errSilent() error {
	return core.Problem(http.StatusServiceUnavailable, silent, silentDetail)
}

func errNoNode() error {
	return core.Problem(http.StatusServiceUnavailable, noComputer, "no computer that can run ADB is connected")
}

func errNotReady() error {
	return core.Problem(http.StatusServiceUnavailable, notReady, "the device is not ready for ADB yet")
}

func (s *Service) errNotAllowed(ctx context.Context, nodeID string) error {
	detail := fmt.Sprintf("the device has not allowed %s yet, accept the prompt on its screen", core.NameOf(ctx, s.dependencies.Devices, nodeID))
	return core.Problem(http.StatusConflict, notAllowed, detail)
}

func errNoneAllowed() error {
	return core.Problem(http.StatusConflict, notAllowed, noneAllowedDetail)
}

func (s *Service) errOlderNode(ctx context.Context, nodeID string) error {
	detail := fmt.Sprintf("The command was stopped after %d seconds. %s", int(commandTimeout.Seconds()), core.TooOld(core.NameOf(ctx, s.dependencies.Devices, nodeID), "keep what was printed until then"))
	return core.Problem(http.StatusGatewayTimeout, olderNode, detail)
}

func (s *Service) errOlderADB(ctx context.Context, nodeID string) error {
	return core.Problem(http.StatusConflict, olderADB, fmt.Sprintf(olderADBDetail, core.NameOf(ctx, s.dependencies.Devices, nodeID)))
}
