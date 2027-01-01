package mocklocations

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "mock-locations"

type MockLocation struct {
	DeviceID        string          `json:"deviceId"`
	Revision        int64           `json:"revision" minimum:"0" doc:"Grows with each change of what the phone has to do. 0 when this phone never had a mock location"`
	FirstRevision   int64           `json:"firstRevision,omitempty" doc:"The revision with which this start began. A change keeps it, and a new start in its place does not. Missing when this phone never had a mock location"`
	State           string          `json:"state" enum:"stopped,asked,running,failed" doc:"asked: the phone has not answered yet. A mock location that is over is stopped"`
	Problem         string          `json:"problem,omitempty" enum:"not-allowed,taken-away,location-off,no-answer,other" doc:"Why it failed. not-allowed: tsynapse is not the mock location app of the phone. taken-away: it was, until somebody changed that while it ran. no-answer: the phone did not answer within a minute, and a phone that hears of it later does not begin"`
	Points          []core.GeoPoint `json:"points" nullable:"false" doc:"The route. One point means that the phone stays there. Empty when stopped, because the hub forgets it"`
	MetersPerSecond float64         `json:"metersPerSecond" minimum:"0.1" maximum:"300"`
	Repeat          string          `json:"repeat" enum:"once,loop,back-and-forth" doc:"once: the phone stays at the last point until the end. loop: it goes from the last point straight to the first one"`
	IsPaused        bool            `json:"isPaused"`
	Travelled       float64         `json:"travelled" minimum:"0" doc:"Meters along the route at the time since. With loop and back-and-forth it counts from the last time that the phone was at the first point and went forward"`
	Since           time.Time       `json:"since" doc:"The time to which travelled belongs. When stopped, the time at which it stopped"`
	EndsAt          time.Time       `json:"endsAt" doc:"It ends by itself then, also when the phone does not reach the hub"`
	StartedBy       *Starter        `json:"startedBy,omitempty" doc:"Missing when this phone never had a mock location"`
	Now             time.Time       `json:"now" doc:"The clock of the hub. The position belongs to this clock, so a client takes the difference to its own clock into account"`
	PhoneRevision   int64           `json:"phoneRevision" doc:"The last revision that the phone answered. While it is smaller than revision, the phone may still do what an earlier one said"`
	MayLastUntil    time.Time       `json:"mayLastUntil" doc:"At the latest then it is over on the phone, also when the phone never hears of a stop or of a shorter time"`
}

type Starter struct {
	Kind      string `json:"kind" enum:"device,agent"`
	Name      string `json:"name" doc:"The name of the device, or the title of the session of the agent"`
	SessionID string `json:"sessionId,omitempty" format:"uuid" doc:"For an agent"`
}

type MockLocationNote struct {
	DeviceID     string    `json:"deviceId"`
	State        string    `json:"state" enum:"asked,running,failed,stopped" doc:"stopped: only while the phone has not confirmed that"`
	Problem      string    `json:"problem,omitempty" enum:"not-allowed,taken-away,location-off,no-answer,other"`
	IsPaused     bool      `json:"isPaused"`
	EndsAt       time.Time `json:"endsAt"`
	StartedBy    Starter   `json:"startedBy"`
	IsConfirmed  bool      `json:"isConfirmed" doc:"Whether the phone has answered the newest change"`
	MayLastUntil time.Time `json:"mayLastUntil" doc:"At the latest then it is over on the phone"`
}

type MockLocationList struct {
	Items []MockLocationNote `json:"items" nullable:"false"`
}

type PathInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

type StartInput struct {
	PathInput
	Body struct {
		Points          []core.GeoPoint `json:"points" minItems:"1" maxItems:"2000" nullable:"false"`
		MetersPerSecond float64         `json:"metersPerSecond,omitempty" minimum:"0.1" maximum:"300" default:"1.4"`
		Repeat          string          `json:"repeat,omitempty" enum:"once,loop,back-and-forth" default:"once"`
		Minutes         int             `json:"minutes,omitempty" minimum:"1" maximum:"1440" default:"60" doc:"How long it lasts from now"`
	}
}

type ChangeInput struct {
	PathInput
	Body struct {
		MetersPerSecond *float64 `json:"metersPerSecond,omitempty" minimum:"0.1" maximum:"300"`
		IsPaused        *bool    `json:"isPaused,omitempty"`
		Minutes         *int     `json:"minutes,omitempty" minimum:"1" maximum:"1440" doc:"How long it lasts from now. Send it without the other fields"`
	}
}

type ReportInput struct {
	PathInput
	Body struct {
		Revision int64  `json:"revision" minimum:"1" doc:"The revision that the phone has read"`
		State    string `json:"state" enum:"running,stopped,failed"`
		Problem  string `json:"problem,omitempty" enum:"not-allowed,location-off,other" doc:"With failed"`
		HasBegun bool   `json:"hasBegun,omitempty" doc:"The phone has already set a location since firstRevision, also when its report about that got lost"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	const path = "/devices/{deviceId}/mock-location"
	start := core.Operation("start-mock-location", http.MethodPut, path, tag, "Start or replace the mock location of an Android phone", http.StatusOK)
	start.Description = "The phone needs tsynapse as its mock location app. When it is not and a computer reaches the phone over ADB, the hub allows it."
	change := core.Operation("change-mock-location", http.MethodPatch, path, tag, "Change the speed, pause, continue, or change how long it lasts", http.StatusOK)
	change.Description = "The phone continues from where it is."
	report := core.Operation("report-mock-location", http.MethodPost, path+"/report", tag, "Say what the phone does with its mock location", http.StatusOK)
	report.Description = "Only the phone itself. The answer is the state that counts now. A report about an earlier revision changes nothing, except that a stop on the phone also stops later changes of the same start."

	huma.Register(api, core.Operation("list-mock-locations", http.MethodGet, "/mock-locations", tag, "List the phones that have a mock location now, or may still have one", http.StatusOK), s.list)
	huma.Register(api, core.Operation("get-mock-location", http.MethodGet, path, tag, "Read the mock location of an Android phone", http.StatusOK), s.get)
	huma.Register(api, start, s.start)
	huma.Register(api, change, s.change)
	huma.Register(api, core.Operation("stop-mock-location", http.MethodDelete, path, tag, "Stop the mock location of an Android phone", http.StatusOK), s.stop)
	huma.Register(api, report, s.report)
}
