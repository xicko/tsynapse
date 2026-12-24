package nodelink

const (
	ScreenShortestSide = 160
	ScreenLongestSide  = 4096
	ScreenLeastBits    = 100_000
	ScreenMostBits     = 40_000_000
	ScreenMostFrames   = 120

	ScreenPacketLimit = 2 << 20
)

type ScreenQuality struct {
	LongestSide     int `json:"longestSide"`
	BitRate         int `json:"bitRate"`
	FramesPerSecond int `json:"framesPerSecond"`
}

type ScreenOpen struct {
	Serial  string        `json:"serial"`
	Quality ScreenQuality `json:"quality"`
	Dark    bool          `json:"dark,omitempty"`
}

type ScreenInput struct {
	Control      []byte         `json:"control,omitempty"`
	Acknowledged int            `json:"acknowledged,omitempty"`
	Quality      *ScreenQuality `json:"quality,omitempty"`
	Dark         *bool          `json:"dark,omitempty"`
	Again        bool           `json:"again,omitempty"`
	Watched      *bool          `json:"watched,omitempty"`
}

type ScreenOutput struct {
	Accepted bool   `json:"accepted,omitempty"`
	Packet   []byte `json:"packet,omitempty"`
	Skipped  bool   `json:"skipped,omitempty"`
}

func (q ScreenQuality) Valid() bool {
	return q.LongestSide >= ScreenShortestSide && q.LongestSide <= ScreenLongestSide &&
		q.BitRate >= ScreenLeastBits && q.BitRate <= ScreenMostBits &&
		q.FramesPerSecond >= 1 && q.FramesPerSecond <= ScreenMostFrames
}
