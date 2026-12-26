package nodelink

type ADBDevice struct {
	Serial string `json:"serial"`
	State  string `json:"state"`
	Model  string `json:"model,omitempty"`
}

type ADBDevices struct {
	Devices []ADBDevice `json:"devices"`
}

type ADBConnect struct {
	Serial string `json:"serial"`
}

type ADBPair struct {
	Address string `json:"address"`
	Code    string `json:"code"`
}

type ADBPaired struct {
	IsPaired bool `json:"isPaired"`
	IsTooOld bool `json:"isTooOld,omitempty"`
}

type ADBRun struct {
	Serial    string   `json:"serial"`
	Arguments []string `json:"arguments"`
	Input     string   `json:"input,omitempty"`
	TimeoutMS int64    `json:"timeoutMs,omitempty"`
}

type ADBResult struct {
	ExitCode  int    `json:"exitCode"`
	Output    string `json:"output"`
	Truncated bool   `json:"truncated"`
	TimedOut  bool   `json:"timedOut,omitempty"`
}
