package hubproof

import (
	"bytes"
	"testing"
)

const device = "nHUB1CNTRL"

func TestAProofCountsOnlyForItsChallengeAndDevice(t *testing.T) {
	t.Parallel()
	seed, challenge := NewSeed(), NewChallenge()
	proof, err := Make(seed, challenge, device)
	if err != nil {
		t.Fatal(err)
	}
	if err := proof.Check(challenge, device); err != nil {
		t.Fatal(err)
	}
	relayed := proof
	relayed.Device = "nSTRANGER2CNTRL"
	forged := proof
	forged.PublicKey = bytes.Repeat([]byte{1}, len(proof.PublicKey))
	for name, check := range map[string]func() error{
		"another challenge":        func() error { return proof.Check(NewChallenge(), device) },
		"another device":           func() error { return proof.Check(challenge, "nSTRANGER2CNTRL") },
		"a device that relays":     func() error { return relayed.Check(challenge, "nSTRANGER2CNTRL") },
		"another key":              func() error { return forged.Check(challenge, device) },
		"nothing":                  func() error { return Proof{}.Check(challenge, "") },
		"a signature that is gone": func() error { return Proof{Device: device, PublicKey: proof.PublicKey}.Check(challenge, device) },
	} {
		if check() == nil {
			t.Errorf("%s was believed", name)
		}
	}
}

func TestTheKeyStaysTheSameOnAnotherDevice(t *testing.T) {
	t.Parallel()
	seed := NewSeed()
	first, firstErr := Make(seed, NewChallenge(), device)
	second, secondErr := Make(seed, NewChallenge(), "nNEW3CNTRL")
	if firstErr != nil || secondErr != nil || !bytes.Equal(first.PublicKey, second.PublicKey) {
		t.Fatalf("%x and %x, %v, %v", first.PublicKey, second.PublicKey, firstErr, secondErr)
	}
	if bytes.Contains(first.PublicKey, seed) || bytes.Contains(first.Signature, seed) {
		t.Fatal("the proof gives the secret away")
	}
	for name, broken := range map[string][]byte{"no seed": nil, "a short seed": seed[:5]} {
		if _, err := Make(broken, NewChallenge(), device); err == nil {
			t.Errorf("%s makes a proof", name)
		}
	}
}
