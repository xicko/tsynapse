package update

import "time"

type Pace struct {
	Idle       time.Duration
	Look       time.Duration
	FirstRetry time.Duration
	LastRetry  time.Duration
	AfterTrial time.Duration
	Farewell   time.Duration
	Answer     time.Duration
	Trial      TrialPace
}

type TrialPace struct {
	Starts   int
	Proven   time.Duration
	Patience time.Duration
	Probe    time.Duration
	Pause    time.Duration
	Leaving  time.Duration
}

func UsualPace() Pace {
	return Pace{
		Idle:       time.Hour,
		Look:       15 * time.Second,
		FirstRetry: time.Minute,
		LastRetry:  time.Hour,
		AfterTrial: time.Hour,
		Farewell:   time.Second,
		Answer:     time.Minute,
		Trial: TrialPace{
			Starts:   3,
			Proven:   time.Minute,
			Patience: 5 * time.Minute,
			Probe:    10 * time.Second,
			Pause:    3 * time.Second,
			Leaving:  20 * time.Second,
		},
	}
}
