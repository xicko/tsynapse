package nodelink

import (
	"net/netip"
	"time"
)

const MostLogins = 100

type LoginService string

const (
	LoginSSH    LoginService = "ssh"
	LoginRemote LoginService = "remote"
)

type Login struct {
	Service LoginService `json:"service"`
	Address netip.Addr   `json:"address,omitzero"`
	At      time.Time    `json:"at"`
}

type Logins struct {
	Logins []Login `json:"logins"`
}
