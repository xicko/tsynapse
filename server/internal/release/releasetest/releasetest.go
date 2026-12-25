package releasetest

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/xicko/tsynapse/server/internal/release"
)

const (
	purpose     = "tsynapse release 1\n"
	keysPurpose = "tsynapse release keys 1\n"
)

type Key struct {
	secret ed25519.PrivateKey
	Public string
}

func NewKey(t testing.TB) Key {
	t.Helper()
	public, secret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return Key{secret: secret, Public: base64.StdEncoding.EncodeToString(public)}
}

func (k Key) Sign(t testing.TB, described release.Release) release.Signed {
	t.Helper()
	return k.sign(t, purpose, described)
}

func (k Key) SignKeys(t testing.TB, number int64, named ...Key) release.Signed {
	t.Helper()
	list := release.KeyList{Number: number}
	for _, key := range named {
		public, err := release.ReadKey(key.Public)
		if err != nil {
			t.Fatal(err)
		}
		list.Keys = append(list.Keys, public)
	}
	return k.sign(t, keysPurpose, list)
}

func (k Key) sign(t testing.TB, kind string, described any) release.Signed {
	t.Helper()
	statement, err := json.Marshal(described)
	if err != nil {
		t.Fatal(err)
	}
	return release.Signed{
		Statement: string(statement),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(k.secret, []byte(kind+string(statement)))),
	}
}
