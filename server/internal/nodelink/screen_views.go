package nodelink

import (
	"net/netip"
	"slices"
	"time"
)

const (
	MostScreenViews    = 32
	MostPhoneAddresses = 8
)

type ScreenWay string

const (
	WayScreenSharing ScreenWay = "screen-sharing"
	WayVNC           ScreenWay = "vnc"
	WayRemoteDesktop ScreenWay = "remote-desktop"
	WayScrcpy        ScreenWay = "scrcpy"
)

type ScreenView struct {
	Way         ScreenWay    `json:"way"`
	From        netip.Addr   `json:"from,omitzero"`
	Phone       []netip.Addr `json:"phone,omitempty"`
	OnlyWatches bool         `json:"onlyWatches,omitempty"`
	Since       time.Time    `json:"since"`
	BeganBefore bool         `json:"beganBefore,omitempty"`
}

type ScreenViews struct {
	Views []ScreenView `json:"views"`
	Sees  bool         `json:"sees"`
}

func (v ScreenView) IsSameAs(other ScreenView) bool {
	return v.Way == other.Way && v.From == other.From && v.OnlyWatches == other.OnlyWatches && slices.Equal(v.Phone, other.Phone)
}

func (v ScreenViews) Equal(other ScreenViews) bool {
	return v.Sees == other.Sees && slices.EqualFunc(v.Views, other.Views, func(one, another ScreenView) bool {
		return one.IsSameAs(another) && one.Since.Equal(another.Since) && one.BeganBefore == another.BeganBefore
	})
}
