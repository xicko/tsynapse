package hubproof

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
)

const (
	Path          = "/hub-proof"
	ChallengeSize = 32
	purpose       = "tsynapse: this device is the hub\x00"
)

var ErrFalse = errors.New("the proof of the hub is not valid")

type Proof struct {
	Device    string `json:"device" doc:"The Tailscale id of the computer that the hub runs on"`
	PublicKey []byte `json:"publicKey" doc:"The key of this hub. It stays the same on a new server"`
	Signature []byte `json:"signature"`
}

func NewChallenge() []byte {
	challenge := make([]byte, ChallengeSize)
	_, _ = rand.Read(challenge)
	return challenge
}

func NewSeed() []byte {
	seed := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seed)
	return seed
}

func Make(seed, challenge []byte, device string) (Proof, error) {
	if len(seed) != ed25519.SeedSize || len(challenge) != ChallengeSize || device == "" {
		return Proof{}, ErrFalse
	}
	key := ed25519.NewKeyFromSeed(seed)
	public := bytes.Clone(key[ed25519.PrivateKeySize-ed25519.PublicKeySize:])
	return Proof{Device: device, PublicKey: public, Signature: ed25519.Sign(key, statement(challenge, device))}, nil
}

func (p Proof) Check(challenge []byte, device string) error {
	isTrue := p.Device == device && len(p.PublicKey) == ed25519.PublicKeySize &&
		ed25519.Verify(p.PublicKey, statement(challenge, device), p.Signature)
	if !isTrue {
		return ErrFalse
	}
	return nil
}

func statement(challenge []byte, device string) []byte {
	return append(append([]byte(purpose), challenge...), device...)
}
