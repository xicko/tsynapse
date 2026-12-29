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
	Problem  string    `json:"problem,omitempty" doc:"Why the list is not whole or not from the last time" translate:"yes"`
}

type OtherPrograms struct {
	Names   []string  `json:"names" nullable:"false" doc:"As the computer shows them"`
	ReadAt  time.Time `json:"readAt" doc:"When the computer told these programs"`
	Problem string    `json:"problem,omitempty" doc:"Why the list is not whole or not from the last time" translate:"yes"`
}

type DevicePackages struct {
	Items  []PackageList  `json:"items" nullable:"false" doc:"One list for each package manager. Empty when the computer has none of the known ones, or was not asked yet"`
	Others *OtherPrograms `json:"others,omitempty" doc:"What came without a package manager, so somebody has to install it by hand. Only a Mac tells it"`
	ReadAt *time.Time     `json:"readAt,omitempty" doc:"When the computer answered last. Missing when it was not asked yet"`
}

type RememberedComputer struct {
	DeviceID string    `json:"deviceId"`
	Name     string    `json:"name"`
	OS       string    `json:"os" doc:"As its node calls it, such as darwin, linux or windows"`
	Programs int       `json:"programs" doc:"How many programs of package managers the hub remembers"`
	ReadAt   time.Time `json:"readAt" doc:"When the computer answered last"`
	Gone     bool      `json:"gone,omitempty" doc:"The computer is no longer on the tailnet. Its list stays until somebody has the hub forget it, or for a year"`
}

type RememberedComputers struct {
	Items []RememberedComputer `json:"items" nullable:"false"`
}

type ChosenList struct {
	Manager  string    `json:"manager" enum:"homebrew,app_store,winget,apt"`
	Packages []Package `json:"packages" nullable:"false" maxItems:"2000"`
}

type FileInput struct {
	DeviceInput
	Body struct {
		Lists []ChosenList `json:"lists" nullable:"false" minItems:"1" maxItems:"4" doc:"What to install. An app of the App Store needs its number"`
	}
}

type PackageFile struct {
	Command string `json:"command" doc:"One line for a shell of this computer that installs the list. Nothing has started. Give it to typed of POST /terminals"`
}

type DeviceInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

func (s *Service) Register(parent huma.API, _ chi.Router) {
	api := core.OnlyForAPerson(parent, "the programs of a computer belong to a person, and this device has no owner")
	huma.Register(api, core.Operation("get-device-packages", http.MethodGet, "/devices/{deviceId}/packages", tag, "Read which programs are installed on a computer, as the hub remembers them", http.StatusOK), s.get)
	huma.Register(api, core.Operation("read-device-packages", http.MethodPost, "/devices/{deviceId}/package-readings", tag, "Ask a computer now which programs are installed. This can take four minutes", http.StatusOK), s.readNow)
	huma.Register(api, core.Operation("list-package-lists", http.MethodGet, "/package-lists", tag, "List the computers whose programs the hub remembers, also those that are gone", http.StatusOK), s.listComputers)
	huma.Register(api, core.Operation("forget-device-packages", http.MethodDelete, "/devices/{deviceId}/packages", tag, "Forget the programs of a computer. One that is still there is asked again", http.StatusNoContent), s.forget)
	huma.Register(api, core.Operation("write-package-file", http.MethodPost, "/devices/{deviceId}/package-files", tag, "Write a list of programs on a computer, in the form that its package manager installs from", http.StatusOK), s.writeFile)
}
