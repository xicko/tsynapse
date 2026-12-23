package programs

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/release"
)

const (
	programType = "application/octet-stream"
	androidType = "application/vnd.android.package-archive"
)

type ReleasedApp struct {
	Name          string `json:"name" doc:"The name of the file"`
	OS            string `json:"os" enum:"android,darwin,linux,windows"`
	Arch          string `json:"arch" enum:"amd64,arm64"`
	Bundle        string `json:"bundle" enum:"apk,app,appimage,deb,nsis" doc:"The kind of package"`
	Version       string `json:"version,omitempty" doc:"The version that a desktop app compares with its own, such as 1.356.713"`
	VersionCode   int64  `json:"versionCode,omitempty" doc:"The number that Android compares, the minutes since 2026"`
	MinimumSystem string `json:"minimumSystem,omitempty" doc:"The oldest macOS it runs on, such as 12.0"`
	Certificate   string `json:"certificate,omitempty" doc:"The SHA-256 of the certificate that signed an Android app, in lowercase hex"`
	Signature     string `json:"signature,omitempty" doc:"The signature of a desktop app, made with the key that the app knows"`
	SizeBytes     int64  `json:"sizeBytes"`
	SHA256        string `json:"sha256" doc:"Lowercase hex"`
}

func (a ReleasedApp) mediaType() string {
	if a.OS == release.Android {
		return androidType
	}
	return programType
}

type DesktopUpdateInput struct {
	ScriptInput
	OS     string `path:"os" enum:"darwin,linux,windows"`
	Arch   string `path:"arch" enum:"amd64,arm64"`
	Bundle string `path:"bundle" enum:"app,appimage,deb,nsis"`
}

type DesktopUpdate struct {
	Version   string    `json:"version" doc:"The version of the app, such as 1.356.713"`
	URL       string    `json:"url" format:"uri"`
	Signature string    `json:"signature"`
	PubDate   time.Time `json:"pub_date,omitzero" doc:"When the release was built"`
	Notes     string    `json:"notes,omitempty" doc:"The release that the app belongs to"`
}

type DesktopUpdateOutput struct {
	Status int
	Body   DesktopUpdate
}

func desktopUpdateOperation() huma.Operation {
	operation := core.Operation("get-desktop-update", http.MethodGet, "/desktop-updates/{os}/{arch}/{bundle}", tag, "Get the desktop app of the release, in the form that its updater reads", http.StatusOK)
	operation.Responses = map[string]*huma.Response{
		"204": {Description: "The release has no app for this system"},
	}
	return operation
}

func (s *Service) desktopUpdate(_ context.Context, input *DesktopUpdateInput) (*DesktopUpdateOutput, error) {
	described, err := s.manifest()
	if err != nil {
		return nil, problem(err)
	}
	index := slices.IndexFunc(described.Apps, func(app ReleasedApp) bool {
		return app.OS == input.OS && app.Arch == input.Arch && app.Bundle == input.Bundle
	})
	if index < 0 {
		return &DesktopUpdateOutput{Status: http.StatusNoContent}, nil
	}
	address, _, err := hubAddress(input.host)
	if err != nil {
		return nil, err
	}
	app := described.Apps[index]
	update := DesktopUpdate{
		Version:   app.Version,
		URL:       address + httpx.BasePath + "/programs/" + app.Name,
		Signature: app.Signature,
		Notes:     described.Version,
	}
	if described.builtAt > 0 {
		update.PubDate = time.Unix(described.builtAt, 0).UTC()
	}
	return &DesktopUpdateOutput{Status: http.StatusOK, Body: update}, nil
}
