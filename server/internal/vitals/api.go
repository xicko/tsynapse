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
	Minute            time.Time `json:"minute" doc:"The minute that ends then"`
	Processor         *float32  `json:"processor,omitempty" doc:"In percent of the whole computer, the mean of the minute. Missing, like every other part, when nobody could measure it"`
	Memory            *float32  `json:"memory,omitempty" doc:"In percent of the whole memory, at the end of the minute"`
	Temperature       *float32  `json:"temperature,omitempty" doc:"In degrees Celsius, at the end of the minute"`
	ReceivedPerSecond *int64    `json:"receivedPerSecond,omitempty" doc:"In bytes, the mean of the minute"`
	SentPerSecond     *int64    `json:"sentPerSecond,omitempty"`
}

type VitalHistory struct {
	From  time.Time     `json:"from"`
	Until time.Time     `json:"until"`
	Items []VitalMinute `json:"items" nullable:"false" doc:"The oldest first. A minute is missing when the computer was off or not connected"`
}

type vitalsInput struct {
	DeviceID string `path:"deviceId" maxLength:"200"`
}

type historyInput struct {
	DeviceID string `path:"deviceId" maxLength:"200"`
	Minutes  int    `query:"minutes" minimum:"1" maximum:"1440" default:"60" doc:"How far to look back"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-device-vitals", http.MethodGet, "/devices/{deviceId}/vitals", tag, "Ask a connected computer how busy, full and warm it is now. Only for its owner", http.StatusOK), s.live)
	huma.Register(api, core.Operation("get-device-vital-history", http.MethodGet, "/devices/{deviceId}/vital-history", tag, "Read how busy, full and warm a computer was, minute by minute, for up to 7 days. Only for its owner", http.StatusOK), s.history)
}
