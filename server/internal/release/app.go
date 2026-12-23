package release

import (
	"encoding/base64"
	"regexp"
	"slices"
)

const (
	Android = "android"

	largestAppSignature = 2 << 10
)

var (
	appNamePattern    = regexp.MustCompile(`^tsynapse-[0-9a-z][0-9a-z.-]{0,80}$`)
	appVersionPattern = regexp.MustCompile(`^[0-9]{1,5}\.[0-9]{1,5}\.[0-9]{1,5}$`)

	bundles = map[string][]string{
		Android:   {"apk"},
		"darwin":  {"app"},
		"linux":   {"appimage", "deb"},
		"windows": {"nsis"},
	}
)

type App struct {
	Name          string `json:"name"`
	OS            string `json:"os"`
	Arch          string `json:"arch"`
	Bundle        string `json:"bundle"`
	Version       string `json:"version,omitempty"`
	VersionCode   int64  `json:"versionCode,omitempty"`
	MinimumSystem string `json:"minimumSystem,omitempty"`
	Certificate   string `json:"certificate,omitempty"`
	Signature     string `json:"signature,omitempty"`
	SizeBytes     int64  `json:"sizeBytes"`
	SHA256        string `json:"sha256"`
}

func (a App) IsValid() bool {
	return appNamePattern.MatchString(a.Name) &&
		slices.Contains(bundles[a.OS], a.Bundle) &&
		slices.Contains(processors, a.Arch) &&
		(a.MinimumSystem == "" || minimumPattern.MatchString(a.MinimumSystem)) &&
		checksumPattern.MatchString(a.SHA256) &&
		a.SizeBytes > 0 &&
		a.namesItsMaker()
}

func (a App) namesItsMaker() bool {
	if a.OS == Android {
		return a.VersionCode > 0 && checksumPattern.MatchString(a.Certificate) && a.Version == "" && a.Signature == ""
	}
	_, err := base64.StdEncoding.DecodeString(a.Signature)
	return err == nil && a.Signature != "" && len(a.Signature) <= largestAppSignature &&
		appVersionPattern.MatchString(a.Version) && a.VersionCode == 0 && a.Certificate == ""
}
