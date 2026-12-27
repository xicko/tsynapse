package news

type said struct {
	Opened  string `json:"opened"`
	Closed  string `json:"closed"`
	Copied  string `json:"copied"`
	Picture []byte `json:"picture"`
	Share   string `json:"share"`
}
