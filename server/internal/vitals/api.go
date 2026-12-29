package vitals

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	tag = "devices"

	problemTooOld = "vitals:too-old"
)

type ComputerVitals struct {
	MeasuredAt    time.Time          `json:"measuredAt"`
	Seconds       float64            `json:"seconds" doc:"How long the time is that the processor and the network are the mean of. It ends at measuredAt"`
	UptimeSeconds *int64             `json:"uptimeSeconds,omitempty" doc:"How long the computer has been running. Missing, like every other part, when its system does not say it"`
	Processor     *ProcessorVitals   `json:"processor,omitempty"`
	Memory        *MemoryVitals      `json:"memory,omitempty"`
	Temperature   *TemperatureVitals `json:"temperature,omitempty"`
	Network       *NetworkVitals     `json:"network,omitempty"`
	Graphics      []GraphicsVitals   `json:"graphics,omitempty" nullable:"false" doc:"Its graphics cards. They are read only while somebody looks, at most every 15 seconds"`
}

type GraphicsVitals struct {
	Name    string        `json:"name" doc:"As its maker calls it, or only the maker"`
	Asleep  bool          `json:"asleep,omitempty" doc:"The system turned it off because nothing needs it. It is not woken to read more"`
	Percent *float64      `json:"percent,omitempty" doc:"How busy it is. Missing when its driver does not say it"`
	Memory  *MemoryVitals `json:"memory,omitempty" doc:"Its own memory. Missing when it has none or its driver does not say it"`
}

type ProcessorVitals struct {
	Count   int     `json:"count" doc:"How many threads the processors run at once, as the system counts them"`
	Percent float64 `json:"percent" doc:"Of the whole computer: 100 is every processor at work"`
}

type MemoryVitals struct {
	UsedBytes  int64 `json:"usedBytes" doc:"Without what the system can give back at once"`
	TotalBytes int64 `json:"totalBytes"`
}

type TemperatureVitals struct {
	Celsius      float64  `json:"celsius" doc:"Of the warmest part of the processor that has a sensor"`
	LimitCelsius *float64 `json:"limitCelsius,omitempty" doc:"What the sensor calls critical. Missing when it names nothing"`
}

type NetworkVitals struct {
	ReceivedPerSecond int64 `json:"receivedPerSecond" doc:"In bytes, over all real network cards"`
	SentPerSecond     int64 `json:"sentPerSecond"`
}

type VitalMinute struct {
	Minute            time.Time `json:"minute" doc:"The minute that ends then, or the last one of a longer step"`
	Processor         *float32  `json:"processor,omitempty" doc:"In percent of the whole computer, the mean of the step. Missing, like every other part, when nobody could measure it"`
	Memory            *float32  `json:"memory,omitempty" doc:"In percent of the whole memory, the mean of what the minutes ended with"`
	Temperature       *float32  `json:"temperature,omitempty" doc:"In degrees Celsius, the mean of what the minutes ended with"`
	ReceivedPerSecond *int64    `json:"receivedPerSecond,omitempty" doc:"In bytes, the mean of the step"`
	SentPerSecond     *int64    `json:"sentPerSecond,omitempty"`
}

type VitalHistory struct {
	From  time.Time     `json:"from"`
	Until time.Time     `json:"until"`
	Items []VitalMinute `json:"items" nullable:"false" doc:"The oldest first. A step is missing when the computer was off or not connected"`
}

type vitalsInput struct {
	DeviceID string `path:"deviceId" maxLength:"200"`
}

type historyInput struct {
	DeviceID string `path:"deviceId" maxLength:"200"`
	core.LookbackInput
}

type RunningPrograms struct {
	Items   []RunningProgram `json:"items" nullable:"false" doc:"The ten that hold the most memory, and up to ten others that keep the processor busiest. All processes of one program count together"`
	OwnOnly bool             `json:"ownOnly" doc:"True when the system of this computer tells only about the programs of the account that tsynapse runs with"`
}

type RunningProgram struct {
	Name        string  `json:"name" doc:"The name of its file, never with what it was started with"`
	Processes   int     `json:"processes"`
	Percent     float64 `json:"percent" doc:"Of the processors of the whole computer, in the moment before the answer"`
	MemoryBytes int64   `json:"memoryBytes" doc:"Without what it shares with other programs"`
	CanEnd      bool    `json:"canEnd" doc:"False when it belongs to another account, or when the computer or its connection needs it"`
}

type endInput struct {
	DeviceID string `path:"deviceId" maxLength:"200"`
	Body     struct {
		Name  string `json:"name" minLength:"1" maxLength:"100" doc:"As the list of running programs has it"`
		Force bool   `json:"force,omitempty" doc:"Ends it without letting it save anything"`
	}
}

type ProgramEnded struct {
	Left int `json:"left" doc:"How many of its processes still run a few seconds later. They may wait for an answer on the screen, or need force"`
}

type NotBackList struct {
	RestartedAt *time.Time     `json:"restartedAt,omitempty" doc:"When the computer was there again. Missing when nothing is missing"`
	Items       []NotBackThing `json:"items" nullable:"false" doc:"What ran for at least five minutes before the restart and does not run now"`
}

type NotBackThing struct {
	ID       string   `json:"id" doc:"Names it for starting it again or leaving it off"`
	Kind     string   `json:"kind" enum:"service,tmux,port"`
	Name     string   `json:"name" doc:"Of the service, the tmux session, or the program that held the port"`
	Port     *int     `json:"port,omitempty"`
	Windows  []string `json:"windows" nullable:"false" doc:"The names of the windows of a tmux session"`
	CanStart bool     `json:"canStart" doc:"True for a service that the account of tsynapse may start, and for a tmux session. Its windows open in their folders, and what ran in them does not start"`
}

type GrownFolder struct {
	Folder string     `json:"folder,omitempty" doc:"Where most of the new files are. Missing when no folder stands out"`
	Bytes  int64      `json:"bytes,omitempty" doc:"What the files that were made there since then take on the disk"`
	Since  *time.Time `json:"since,omitempty"`
}

type notBackInput struct {
	DeviceID string `path:"deviceId" maxLength:"200"`
	Body     struct {
		ID string `json:"id" minLength:"1" maxLength:"300"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-device-vitals", http.MethodGet, "/devices/{deviceId}/vitals", tag, "Ask a connected computer how busy, full and warm it is now. Only for its owner", http.StatusOK), s.live)
	huma.Register(api, core.Operation("get-device-vital-history", http.MethodGet, "/devices/{deviceId}/vital-history", tag, "Read how busy, full and warm a computer was, in steps of a minute or longer, for up to 7 days. Only for its owner", http.StatusOK), s.history)
	huma.Register(api, core.Operation("get-running-programs", http.MethodGet, "/devices/{deviceId}/running-programs", tag, "Ask a connected computer which programs take the most of it now. Needs a computer that allows terminals. Only for its owner", http.StatusOK), s.programs)
	huma.Register(api, core.Operation("stop-running-program", http.MethodPost, "/devices/{deviceId}/running-programs/stop", tag, "End all processes of one program of the account that tsynapse runs with. Needs a computer that allows terminals. Only for its owner", http.StatusOK), s.endProgram)
	huma.Register(api, core.Operation("list-not-back", http.MethodGet, "/devices/{deviceId}/not-back", tag, "Ask a connected computer what ran before its restart and does not run now. Needs a computer that allows terminals. Only for its owner", http.StatusOK), s.listNotBack)
	huma.Register(api, core.Operation("get-grown-folder", http.MethodGet, "/devices/{deviceId}/grown-folder", tag, "Ask a connected computer with little free space which folder grew most in the last days. Needs a computer that allows terminals. Only for its owner", http.StatusOK), s.grownFolder)
	huma.Register(api, core.Operation("start-again", http.MethodPost, "/devices/{deviceId}/not-back/start", tag, "Start one thing that did not come back after a restart. Needs a computer that allows terminals. Only for its owner", http.StatusNoContent), s.startAgain)
	huma.Register(api, core.Operation("leave-off", http.MethodPost, "/devices/{deviceId}/not-back/leave", tag, "Miss one thing no longer that did not come back after a restart. Only for the owner of the computer", http.StatusNoContent), s.leaveOff)
}
