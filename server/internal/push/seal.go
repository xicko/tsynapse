package push

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"maps"
	"math"
	"slices"
)

const (
	sealKeySize = 32
	sealField   = "seal"
)

func (m fcmMessage) sealedWith(key []byte) fcmMessage {
	if len(key) == 0 {
		return m
	}
	m.Data = maps.Clone(m.Data)
	m.Data[sealField] = sealOf(key, m.Data)
	return m
}

func sealOf(key []byte, data map[string]string) string {
	var said []byte
	for _, name := range slices.Sorted(maps.Keys(data)) {
		if name == sealField {
			continue
		}
		for _, part := range []string{name, data[name]} {
			said = binary.BigEndian.AppendUint32(said, uint32(min(len(part), math.MaxInt32)))
			said = append(said, part...)
		}
	}
	seal := hmac.New(sha256.New, key)
	seal.Write(said)
	return base64.RawURLEncoding.EncodeToString(seal.Sum(nil))
}
