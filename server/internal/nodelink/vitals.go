package nodelink

import "time"

const MethodVitals = "node.vitals"

type VitalsRequest struct {
	Graphics bool `json:"graphics,omitempty"`
}

type Vitals struct {
	CountedSince  time.Time          `json:"countedSince"`
	AtMillis      int64              `json:"atMillis"`
	UptimeSeconds int64              `json:"uptimeSeconds,omitempty"`
	Processor     *ProcessorVitals   `json:"processor,omitempty"`
	Memory        *MemoryVitals      `json:"memory,omitempty"`
	Temperature   *TemperatureVitals `json:"temperature,omitempty"`
	Network       *NetworkVitals     `json:"network,omitempty"`
	Graphics      []GraphicsVitals   `json:"graphics,omitempty"`
}

type GraphicsVitals struct {
	Name        string        `json:"name"`
	Asleep      bool          `json:"asleep,omitempty"`
	BusyPercent *float64      `json:"busyPercent,omitempty"`
	Memory      *MemoryVitals `json:"memory,omitempty"`
}

type ProcessorVitals struct {
	Count        int   `json:"count"`
	BusyMillis   int64 `json:"busyMillis"`
	RestedMillis int64 `json:"restedMillis"`
}

type MemoryVitals struct {
	UsedBytes  int64 `json:"usedBytes"`
	TotalBytes int64 `json:"totalBytes"`
}

type TemperatureVitals struct {
	Celsius      float64 `json:"celsius"`
	LimitCelsius float64 `json:"limitCelsius,omitempty"`
}

type NetworkVitals struct {
	ReceivedBytes int64 `json:"receivedBytes"`
	SentBytes     int64 `json:"sentBytes"`
}
