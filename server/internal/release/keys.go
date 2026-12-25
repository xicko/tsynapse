package release

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	keysPurpose = "tsynapse release keys 1\n"
	mostKeys    = 8
)

type KeyList struct {
	Number int64               `json:"number"`
	Keys   []ed25519.PublicKey `json:"keys"`
}

func ReadKeys(text string) (KeyList, error) {
	var list KeyList
	for part := range strings.SplitSeq(text, ",") {
		key, err := ReadKey(part)
		if err != nil {
			return KeyList{}, err
		}
		list.Keys = append(list.Keys, key)
	}
	return list, list.Validate()
}

func ReadKeyList(statement string) (KeyList, error) {
	var list KeyList
	if err := json.Unmarshal([]byte(statement), &list); err != nil {
		return KeyList{}, fmt.Errorf("read the list of keys: %w", err)
	}
	if list.Number <= 0 {
		return KeyList{}, errors.New("the list of keys has no number")
	}
	return list, list.Validate()
}

func (l KeyList) Validate() error {
	if len(l.Keys) == 0 || len(l.Keys) > mostKeys {
		return fmt.Errorf("a list has 1 to %d keys, and this one has %d", mostKeys, len(l.Keys))
	}
	if slices.ContainsFunc(l.Keys, func(key ed25519.PublicKey) bool { return len(key) != ed25519.PublicKeySize }) {
		return errNoKey
	}
	return nil
}

func (l KeyList) Has(wanted ed25519.PublicKey) bool {
	return slices.ContainsFunc(l.Keys, func(key ed25519.PublicKey) bool { return key.Equal(wanted) })
}

func (l KeyList) String() string {
	names := make([]string, 0, len(l.Keys))
	for _, key := range l.Keys {
		names = append(names, base64.StdEncoding.EncodeToString(key))
	}
	return strings.Join(names, ",")
}

func (l KeyList) Follow(lists []Signed) KeyList {
	for _, signed := range lists {
		if !signed.isMadeBy(keysPurpose, l.Keys) {
			continue
		}
		if next, err := ReadKeyList(signed.Statement); err == nil && next.Number > l.Number {
			l = next
		}
	}
	return l
}
