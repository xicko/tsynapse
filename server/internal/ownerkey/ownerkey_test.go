package ownerkey_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/ownerkey/ownerkeytest"
)

const action, subject = "test.action", "01a2b3"

func encodedKey(t *testing.T, key any) []byte {
	t.Helper()
	encoded, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func TestASignatureCountsOnceAndOnlyForWhatWasAsked(t *testing.T) {
	t.Parallel()
	owner, stranger := ownerkeytest.NewPhone(t), ownerkeytest.NewPhone(t)
	keys := []ownerkey.PublicKey{owner.Key}
	for name, change := range map[string]func(*ownerkey.Statement){
		"another action":           func(s *ownerkey.Statement) { s.Action = "test.other" },
		"another subject":          func(s *ownerkey.Statement) { s.Subject = "ffffff" },
		"other words on the phone": func(s *ownerkey.Statement) { s.About = "something harmless" },
		"another computer":         func(s *ownerkey.Statement) { s.Computer = "nOTHER2CNTRL" },
		"another computer's name":  func(s *ownerkey.Statement) { s.ComputerName = "other" },
		"another number":           func(s *ownerkey.Statement) { s.Number = make([]byte, 32) },
		"a longer time":            func(s *ownerkey.Statement) { s.Until++ },
		"a moved border": func(s *ownerkey.Statement) {
			s.Action, s.Subject = s.Action+s.Subject[:1], s.Subject[1:]
		},
	} {
		asker := ownerkey.NewAsker("nDESK1CNTRL", "desk")
		changed := asker.Ask(action, subject, "a session")
		change(&changed)
		if err := asker.Agreed(action, subject, owner.Sign(t, changed), keys); !errors.Is(err, ownerkey.ErrNotSigned) {
			t.Errorf("%s: %v", name, err)
		}
	}

	asker := ownerkey.NewAsker("nDESK1CNTRL", "desk")
	asked := asker.Ask(action, subject, "a session")
	if err := asker.Agreed("test.other", subject, owner.Sign(t, asked), keys); !errors.Is(err, ownerkey.ErrNotAsked) {
		t.Errorf("used for another action: %v", err)
	}
	if err := asker.Agreed(action, subject, owner.Sign(t, asked), keys); err != nil {
		t.Fatal(err)
	}
	if err := asker.Agreed(action, subject, owner.Sign(t, asked), keys); !errors.Is(err, ownerkey.ErrNotAsked) {
		t.Errorf("a second time: %v", err)
	}
	for name, allowed := range map[string][]ownerkey.PublicKey{"no key": nil, "an empty key": {{}}, "another key": {stranger.Key}} {
		asked := asker.Ask(action, subject, "a session")
		if err := asker.Agreed(action, subject, owner.Sign(t, asked), allowed); !errors.Is(err, ownerkey.ErrNotSigned) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestOnlyTheNewestQuestionCountsAndNotForLong(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		owner := ownerkeytest.NewPhone(t)
		keys := []ownerkey.PublicKey{owner.Key}
		asker := ownerkey.NewAsker("nDESK1CNTRL", "desk")
		first := asker.Ask(action, subject, "a session")
		asker.Ask(action, subject, "a session")
		if err := asker.Agreed(action, subject, owner.Sign(t, first), keys); !errors.Is(err, ownerkey.ErrNotSigned) {
			t.Errorf("the question before: %v", err)
		}
		late := asker.Ask(action, subject, "a session")
		<-time.After(ownerkey.Lifetime)
		if err := asker.Agreed(action, subject, owner.Sign(t, late), keys); !errors.Is(err, ownerkey.ErrNotAsked) {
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
	good := ownerkeytest.NewPhone(t).Key.Encoded()
	for name, encoded := range map[string][]byte{
		"nothing": nil, "a larger curve": encodedKey(t, &larger.PublicKey), "RSA": encodedKey(t, &other.PublicKey),
		"something behind it": append(slices.Clone(good), 0), "a part": good[:len(good)-1],
	} {
		if _, err := ownerkey.ParsePublicKey(encoded); !errors.Is(err, ownerkey.ErrNoKey) {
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
		Statement   ownerkey.Statement `json:"statement"`
		SignedBytes string             `json:"signedBytes"`
		PublicKey   []byte             `json:"publicKey"`
		Code        string             `json:"code"`
		Signature   []byte             `json:"signature"`
	}
	if err := json.Unmarshal(content, &example); err != nil {
		t.Fatal(err)
	}
	if signed := hex.EncodeToString(example.Statement.SignedBytes()); signed != example.SignedBytes {
		t.Errorf("the signed bytes are %s", signed)
	}
	key, err := ownerkey.ParsePublicKey(example.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if key.Code() != example.Code {
		t.Errorf("the code is %s", key.Code())
	}
	if !key.Signed(example.Statement, example.Signature) {
		t.Error("the signature of the phone does not count")
	}
}
