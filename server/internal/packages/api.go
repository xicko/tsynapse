package packages

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "devices"

type Package struct {
	Name   string `json:"name" doc:"As the package manager calls it. For an app of the App Store the name that it shows"`
	Kind   string `json:"kind,omitempty" enum:"formula,cask,store" doc:"What it is for Homebrew, or store for a program that winget takes from the Microsoft Store"`
	Number string `json:"number,omitempty" doc:"The number of an app in the App Store. Missing when the Mac did not tell it"`
}

type PackageList struct {
	Manager  string    `json:"manager" enum:"homebrew,app_store,winget,apt"`
	Packages []Package `json:"packages" nullable:"false" doc:"What somebody installed with it, without what came along with those programs or with the system"`
	ReadAt   time.Time `json:"readAt" doc:"When the computer told these programs"`
	Problem  string    `json:"problem,omitempty" doc:"Why the list is not whole or not from the last time"`
}

type DevicePackages struct {
	Items  []PackageList `json:"items" nullable:"false" doc:"One list for each package manager. Empty when the computer has none of the known ones, or was not asked yet"`
	ReadAt *time.Time    `json:"readAt,omitempty" doc:"When the computer answered last. Missing when it was not asked yet"`
}

type DeviceInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-device-packages", http.MethodGet, "/devices/{deviceId}/packages", tag, "Read which programs are installed on a computer, as the hub remembers them", http.StatusOK), s.get)
	huma.Register(api, core.Operation("read-device-packages", http.MethodPost, "/devices/{deviceId}/package-readings", tag, "Ask a computer now which programs are installed. This can take a minute and a half", http.StatusOK), s.readNow)
}
