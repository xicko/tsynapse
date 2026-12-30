package nodelink

import (
	"errors"
	"strconv"
	"strings"
)

const (
	cableName     = "cable:"
	cableDivision = "-"
)

type Cable struct {
	Server    string
	Transport string
}

func (c Cable) String() string {
	return c.Server + cableDivision + c.Transport
}

var ErrADBTooOld = Errorf(CodeUnavailable, "the adb on this computer is too old, it needs the Android platform tools 29.0.1 or newer")

func IsADBTooOld(err error) bool {
	var refusal *Error
	return errors.As(err, &refusal) && refusal.Code == ErrADBTooOld.Code && refusal.Message == ErrADBTooOld.Message
}

func OnCable(cable string) string {
	return cableName + cable
}

func CableIn(serial string) (cable Cable, isOnCable bool) {
	named, isNamed := strings.CutPrefix(serial, cableName)
	server, transport, _ := strings.Cut(named, cableDivision)
	if _, err := strconv.ParseUint(transport, 10, 64); err != nil || !isNamed || server == "" {
		return Cable{}, false
	}
	return Cable{Server: server, Transport: transport}, true
}

type ADBList struct {
	LooksForCables bool `json:"looksForCables,omitempty"`
}

type ADBDevice struct {
	Serial string `json:"serial"`
	State  string `json:"state"`
	Model  string `json:"model,omitempty"`
	Cable  string `json:"cable,omitempty"`

	Fingerprint string `json:"fingerprint,omitempty"`
}

type ADBDevices struct {
	Devices []ADBDevice `json:"devices"`
}

type ADBConnect struct {
	Serial string `json:"serial"`
}

type ADBPair struct {
	Address string `json:"address"`
	Code    string `json:"code"`
}

type ADBPaired struct {
	IsPaired bool `json:"isPaired"`
	IsTooOld bool `json:"isTooOld,omitempty"`
}

type ADBRun struct {
	Serial    string   `json:"serial"`
	Arguments []string `json:"arguments"`
	Input     string   `json:"input,omitempty"`
	TimeoutMS int64    `json:"timeoutMs,omitempty"`
}

type ADBResult struct {
	ExitCode  int    `json:"exitCode"`
	Output    string `json:"output"`
	Truncated bool   `json:"truncated"`
	TimedOut  bool   `json:"timedOut,omitempty"`
}
