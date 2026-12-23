package config

import (
	"fmt"
	"slices"
	"strings"
)

const (
	TrustFromPhones = "phones"
	TrustFromAny    = "any"
	TrustFromNone   = "none"
)

type TrustFrom struct {
	Group   string
	Devices []string
}

func (f *TrustFrom) UnmarshalText(text []byte) error {
	wanted, err := parseTrustFrom(string(text))
	if err != nil {
		return fmt.Errorf("TSYN_TRUST_FROM: %w", err)
	}
	*f = wanted
	return nil
}

func parseTrustFrom(list string) (TrustFrom, error) {
	group := strings.ToLower(strings.TrimSpace(list))
	if slices.Contains([]string{"", TrustFromPhones, TrustFromAny, TrustFromNone}, group) {
		return TrustFrom{Group: group}, nil
	}
	var devices []string
	for entry := range strings.SplitSeq(list, ",") {
		device := strings.TrimSpace(entry)
		if !deviceID.MatchString(device) {
			return TrustFrom{}, fmt.Errorf("%q is neither phones, any, none nor a device id such as nTESTa1CNTRL", device)
		}
		devices = append(devices, device)
	}
	return TrustFrom{Devices: devices}, nil
}
