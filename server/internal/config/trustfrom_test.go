package config

import (
	"slices"
	"testing"
)

func TestWhoMayTrustIsAGroupOrAListOfDevices(t *testing.T) {
	for list, want := range map[string]TrustFrom{
		"":                            {},
		" Phones ":                    {Group: TrustFromPhones},
		"any":                         {Group: TrustFromAny},
		"none":                        {Group: TrustFromNone},
		"nPHONE1CNTRL, nTABLET2CNTRL": {Devices: []string{"nPHONE1CNTRL", "nTABLET2CNTRL"}},
	} {
		var from TrustFrom
		if err := from.UnmarshalText([]byte(list)); err != nil || from.Group != want.Group || !slices.Equal(from.Devices, want.Devices) {
			t.Errorf("%q = %+v, %v, want %+v", list, from, err, want)
		}
	}
	for _, list := range []string{"phone.example.ts.net", "nPHONE1CNTRL,any", "nPHONE1CNTRL,", "everyone", "100.64.0.7"} {
		if err := new(TrustFrom).UnmarshalText([]byte(list)); err == nil {
			t.Errorf("%q is accepted", list)
		}
	}
}
