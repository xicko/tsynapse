package nodelink

import (
	"net/netip"
	"time"
)

const (
	MostLogins      = 100
	LongestFailures = time.Hour
	MostLoginKeys   = 20
)

type LoginService string

const (
	LoginSSH    LoginService = "ssh"
	LoginRemote LoginService = "remote"
	LoginScreen LoginService = "screen"
)

type Login struct {
	Service LoginService `json:"service"`
	Address netip.Addr   `json:"address,omitzero"`
	At      time.Time    `json:"at"`
	Key     string       `json:"key,omitempty"`
}

type FailedLogins struct {
	Service LoginService `json:"service"`
	Address netip.Addr   `json:"address,omitzero"`
	Few     bool         `json:"few"`
	Count   int64        `json:"count"`
	FirstAt time.Time    `json:"firstAt"`
	LastAt  time.Time    `json:"lastAt"`
}

type LoginSight struct {
	Logins       bool `json:"logins"`
	FailedLogins bool `json:"failedLogins"`
}

type Logins struct {
	Logins []Login        `json:"logins"`
	Failed []FailedLogins `json:"failed,omitempty"`
	Sees   LoginSight     `json:"sees"`
	Keys   []string       `json:"keys,omitzero"`
}
