package release

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
)

const (
	purpose          = "tsynapse release 1\n"
	largestStatement = 1 << 20
)

var (
	ErrUnsigned = errors.New("the release of the hub is not signed")
	ErrOtherKey = errors.New("the release of the hub is not signed with a key that this computer knows")

	errNoKey = errors.New("this is not the public key of a release")

	versionPattern  = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]{0,99}$`)
	namePattern     = regexp.MustCompile(`^tsyn-[0-9a-z][0-9a-z.-]{0,80}$`)
	minimumPattern  = regexp.MustCompile(`^[1-9][0-9]{0,2}\.[0-9]{1,3}$`)
	checksumPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

	systems    = []string{"darwin", "linux", "windows"}
	processors = []string{"amd64", "arm64"}
)

type Program struct {
	Name          string `json:"name"`
	OS            string `json:"os"`
	Arch          string `json:"arch"`
	MinimumSystem string `json:"minimumSystem,omitempty"`
	SizeBytes     int64  `json:"sizeBytes"`
	SHA256        string `json:"sha256"`
}

type Release struct {
	Version  string    `json:"version"`
	BuiltAt  int64     `json:"builtAt"`
	Programs []Program `json:"programs"`
	Apps     []App     `json:"apps,omitempty"`
}

type Signed struct {
	Statement string `json:"statement,omitempty"`
	Signature string `json:"signature,omitempty"`
}

func ReadKey(text string) (ed25519.PublicKey, error) {
	key, err := base64.StdEncoding.DecodeString(text)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, errNoKey
	}
	return key, nil
}

func (s Signed) Open(keys ...ed25519.PublicKey) (Release, error) {
	if s.Statement == "" || s.Signature == "" {
		return Release{}, ErrUnsigned
	}
	if !s.isMadeBy(purpose, keys) {
		return Release{}, ErrOtherKey
	}
	var signed Release
	if err := json.Unmarshal([]byte(s.Statement), &signed); err != nil {
		return Release{}, fmt.Errorf("read the signed release: %w", err)
	}
	return signed, signed.validate()
}

func (s Signed) isMadeBy(kind string, keys []ed25519.PublicKey) bool {
	signature, err := base64.StdEncoding.DecodeString(s.Signature)
	return err == nil && len(s.Statement) <= largestStatement && slices.ContainsFunc(keys, func(key ed25519.PublicKey) bool {
		return ed25519.Verify(key, []byte(kind+s.Statement), signature)
	})
}

func (r Release) validate() error {
	if !IsVersion(r.Version) || r.BuiltAt <= 0 {
		return fmt.Errorf("the signed release %q has no valid version or time", r.Version)
	}
	for _, program := range r.Programs {
		if !program.IsValid() {
			return fmt.Errorf("the program %q of the signed release is not valid", program.Name)
		}
	}
	for _, app := range r.Apps {
		if !app.IsValid() {
			return fmt.Errorf("the app %q of the signed release is not valid", app.Name)
		}
	}
	return nil
}

func IsVersion(text string) bool {
	return versionPattern.MatchString(text)
}

func (p Program) IsValid() bool {
	return namePattern.MatchString(p.Name) &&
		slices.Contains(systems, p.OS) &&
		slices.Contains(processors, p.Arch) &&
		(p.MinimumSystem == "" || minimumPattern.MatchString(p.MinimumSystem)) &&
		checksumPattern.MatchString(p.SHA256) &&
		p.SizeBytes > 0
}
