package apptrials

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "app-trials"

type AppRun struct {
	VersionCode     int64    `json:"versionCode" minimum:"1" doc:"The app that is on the device, by the number that Android compares"`
	Follows         bool     `json:"follows" doc:"It installs a new version by itself"`
	KnowsEnds       bool     `json:"knowsEnds" doc:"Android tells it why it ended, from Android 11 on. Without that the device tries nothing for the others"`
	OnScreenSeconds int64    `json:"onScreenSeconds" minimum:"0" maximum:"1000000000" doc:"How long this version was on the screen, since it came or last ended by a fault"`
	QuietSeconds    int64    `json:"quietSeconds" minimum:"0" maximum:"1000000000" doc:"How long ago it came or last ended by a fault"`
	BadEnds         int32    `json:"badEnds" minimum:"0" maximum:"1000" doc:"How often this version ended by a fault, or could not show a page"`
	Next            *NextApp `json:"next,omitempty" doc:"The version that it wants. Absent when it only says how its own runs"`
}

type NextApp struct {
	VersionCode int64 `json:"versionCode" minimum:"1"`
	Ready       bool  `json:"ready" doc:"It installs the version now when it may, so it takes the turn. False when it only wants to know"`
}

type ReportRunInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     AppRun
}

type AppTurn struct {
	Goes            bool   `json:"goes" doc:"The device may install the version that it wants"`
	State           string `json:"state" enum:"none,trying,silent,passed,failed,given" doc:"The trial of the version that it wants, or of the one that it has. none when that is not the one of the hub"`
	TriedBy         string `json:"triedBy,omitempty" doc:"The name of the phone that tries the version first"`
	OnScreenSeconds int64  `json:"onScreenSeconds,omitempty" doc:"How long the version was on the screen there"`
	NeededSeconds   int64  `json:"neededSeconds,omitempty" doc:"How long it has to be there"`
}

type AppTrial struct {
	State           string       `json:"state" enum:"none,trying,silent,passed,failed,given" doc:"none while no phone knows the version yet. silent when the first phone took it and was not heard since. given when somebody gave it to all phones"`
	Version         string       `json:"version,omitempty" doc:"The release that the app belongs to"`
	VersionCode     int64        `json:"versionCode,omitempty"`
	TriedBy         *TrialPhone  `json:"triedBy,omitempty" doc:"The phone that tries it, or that is the next to do so"`
	Installed       bool         `json:"installed,omitempty" doc:"The version is on that phone"`
	OnScreenSeconds int64        `json:"onScreenSeconds,omitempty" doc:"How long it was on the screen there, since it came or last ended by a fault"`
	NeededSeconds   int64        `json:"neededSeconds,omitempty" doc:"How long it has to be there before the other phones get it"`
	PassesAt        *time.Time   `json:"passesAt,omitempty" doc:"When the others get it although nobody opened it there"`
	Waiting         []TrialPhone `json:"waiting" nullable:"false" maxItems:"200" doc:"The other phones that would install it by themselves"`
}

type TrialPhone struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name"`
}

type GiveAppInput struct {
	Body struct {
		VersionCode int64 `json:"versionCode" minimum:"1" doc:"The version that somebody saw, so that a press on an old page gives out no newer one"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("report-app-run", http.MethodPut, "/devices/{deviceId}/app-run", tag, "Say how the app on this phone runs, and ask whether it may install the next version", http.StatusOK), s.report)
	huma.Register(api, core.Operation("get-app-trial", http.MethodGet, "/app-trial", tag, "Read which phone tries the Android app of the hub first, and who waits for it", http.StatusOK), s.read)
	huma.Register(api, core.Operation("give-app-to-all", http.MethodPut, "/app-trial/given", tag, "Give the Android app of the hub to all phones, without waiting for the one that tries it", http.StatusNoContent), s.give)
}
