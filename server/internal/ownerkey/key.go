package ownerkey

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"strings"
)

const (
	codeSize  = 10
	codeGroup = 4
)

var (
	ErrNoKey     = errors.New("this is not a P-256 key")
	ErrNotAsked  = errors.New("nobody asked for this, or the time for it is over")
	ErrNotSigned = errors.New("no allowed key signed this")
)

type PublicKey struct {
	encoded []byte
	key     *ecdsa.PublicKey
}

func ParsePublicKey(encoded []byte) (PublicKey, error) {
	parsed, err := x509.ParsePKIXPublicKey(encoded)
	if err != nil {
		return PublicKey{}, errors.Join(ErrNoKey, err)
	}
	key, isElliptic := parsed.(*ecdsa.PublicKey)
	if !isElliptic || key.Curve != elliptic.P256() {
		return PublicKey{}, ErrNoKey
	}
	same, err := x509.MarshalPKIXPublicKey(key)
	if err != nil || !bytes.Equal(same, encoded) {
		return PublicKey{}, ErrNoKey
	}
	return PublicKey{encoded: same, key: key}, nil
}

func (k PublicKey) Encoded() []byte { return bytes.Clone(k.encoded) }

func (k PublicKey) Code() string {
	digest := sha256.Sum256(k.encoded)
	letters := hex.EncodeToString(digest[:codeSize])
	groups := make([]string, 0, len(letters)/codeGroup)
	for start := 0; start < len(letters); start += codeGroup {
		groups = append(groups, letters[start:start+codeGroup])
	}
	return strings.Join(groups, " ")
}

func (k PublicKey) signed(statement Statement, signature []byte) bool {
	digest := sha256.Sum256(statement.signedBytes())
	return k.key != nil && ecdsa.VerifyASN1(k.key, digest[:], signature)
}
