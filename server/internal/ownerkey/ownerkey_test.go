package ownerkey

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

const action, subject = "test.action", "01a2b3"

type phone struct {
	private *ecdsa.PrivateKey
	public  PublicKey
}

func newPhone(t *testing.T) phone {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	public, err := ParsePublicKey(encodedKey(t, &private.PublicKey))
	if err != nil {
		t.Fatal(err)
	}
	return phone{private: private, public: public}
}

func encodedKey(t *testing.T, key any) []byte {
	t.Helper()
	encoded, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func (p phone) sign(t *testing.T, statement Statement) []byte {
	t.Helper()
	digest := sha256.Sum256(statement.signedBytes())
	signature, err := ecdsa.SignASN1(rand.Reader, p.private, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return signature
}

func TestASignatureCountsOnceAndOnlyForWhatWasAsked(t *testing.T) {
	t.Parallel()
	owner, stranger := newPhone(t), newPhone(t)
	keys := []PublicKey{owner.public}
	for name, change := range map[string]func(*Statement){
		"another action":           func(s *Statement) { s.Action = "test.other" },
		"another subject":          func(s *Statement) { s.Subject = "ffffff" },
		"other words on the phone": func(s *Statement) { s.About = "something harmless" },
		"another computer":         func(s *Statement) { s.Computer = "nOTHER2CNTRL" },
		"another computer's name":  func(s *Statement) { s.ComputerName = "other" },
		"another number":           func(s *Statement) { s.Number = make([]byte, numberSize) },
		"a longer time":            func(s *Statement) { s.Until++ },
		"a moved border": func(s *Statement) {
			s.Action, s.Subject = s.Action+s.Subject[:1], s.Subject[1:]
		},
	} {
		asker := NewAsker("nDESK1CNTRL", "desk")
		changed := asker.Ask(action, subject, "a session")
		change(&changed)
		if err := asker.Agreed(action, subject, owner.sign(t, changed), keys); !errors.Is(err, ErrNotSigned) {
			t.Errorf("%s: %v", name, err)
		}
	}

	asker := NewAsker("nDESK1CNTRL", "desk")
	asked := asker.Ask(action, subject, "a session")
	if err := asker.Agreed("test.other", subject, owner.sign(t, asked), keys); !errors.Is(err, ErrNotAsked) {
		t.Errorf("used for another action: %v", err)
	}
	if err := asker.Agreed(action, subject, owner.sign(t, asked), keys); err != nil {
		t.Fatal(err)
	}
	if err := asker.Agreed(action, subject, owner.sign(t, asked), keys); !errors.Is(err, ErrNotAsked) {
		t.Errorf("a second time: %v", err)
	}
	for name, allowed := range map[string][]PublicKey{"no key": nil, "an empty key": {{}}, "another key": {stranger.public}} {
		asked := asker.Ask(action, subject, "a session")
		if err := asker.Agreed(action, subject, owner.sign(t, asked), allowed); !errors.Is(err, ErrNotSigned) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestOnlyTheNewestQuestionCountsAndNotForLong(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		owner := newPhone(t)
		keys := []PublicKey{owner.public}
		asker := NewAsker("nDESK1CNTRL", "desk")
		first := asker.Ask(action, subject, "a session")
		asker.Ask(action, subject, "a session")
		if err := asker.Agreed(action, subject, owner.sign(t, first), keys); !errors.Is(err, ErrNotSigned) {
			t.Errorf("the question before: %v", err)
		}
		late := asker.Ask(action, subject, "a session")
		<-time.After(Lifetime)
		if err := asker.Agreed(action, subject, owner.sign(t, late), keys); !errors.Is(err, ErrNotAsked) {
			t.Errorf("too late: %v", err)
		}
	})
}

func TestOnlyAKeyOfTheRightKindIsTaken(t *testing.T) {
	t.Parallel()
	larger, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	good := newPhone(t).public.Encoded()
	for name, encoded := range map[string][]byte{
		"nothing": nil, "a larger curve": encodedKey(t, &larger.PublicKey), "RSA": encodedKey(t, &other.PublicKey),
		"something behind it": append(slices.Clone(good), 0), "a part": good[:len(good)-1],
	} {
		if _, err := ParsePublicKey(encoded); !errors.Is(err, ErrNoKey) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestThePhoneSignsWhatTheComputerChecks(t *testing.T) {
	t.Parallel()
	content, err := os.ReadFile("testdata/signed.json")
	if err != nil {
		t.Fatal(err)
	}
	var example struct {
		Statement   Statement `json:"statement"`
		SignedBytes string    `json:"signedBytes"`
		PublicKey   []byte    `json:"publicKey"`
		Code        string    `json:"code"`
		Signature   []byte    `json:"signature"`
	}
	if err := json.Unmarshal(content, &example); err != nil {
		t.Fatal(err)
	}
	if signed := hex.EncodeToString(example.Statement.signedBytes()); signed != example.SignedBytes {
		t.Errorf("the signed bytes are %s", signed)
	}
	key, err := ParsePublicKey(example.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if key.Code() != example.Code {
		t.Errorf("the code is %s", key.Code())
	}
	if !key.signed(example.Statement, example.Signature) {
		t.Error("the signature of the phone does not count")
	}
}
