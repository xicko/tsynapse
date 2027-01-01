package nodelink

import "time"

const (
	CapabilityCamera Capability = "camera"

	MethodCameraList  = "camera.list"
	MethodCameraWatch = "camera.watch"

	MostCameras         = 16
	MostCameraViewers   = 3
	LongestCameraView   = time.Hour
	CameraAnswersWithin = 20 * time.Second

	CameraShortestSide = 160
	CameraLongestSide  = 1920
	CameraMostFrames   = 30
	CameraLeastBytes   = 20_000
	CameraMostBytes    = 4_000_000
	CameraPictureLimit = 2 << 20
)

type CameraEnd string

const (
	CameraInUse       CameraEnd = "in-use"
	CameraUnplugged   CameraEnd = "unplugged"
	CameraNotAllowed  CameraEnd = "not-allowed"
	CameraNobodyThere CameraEnd = "nobody-there"
	CameraAppClosed   CameraEnd = "app-closed"
	CameraStopped     CameraEnd = "stopped-there"
	CameraFull        CameraEnd = "too-many"
	CameraLeft        CameraEnd = "left"
	CameraTimeOver    CameraEnd = "time-over"
	CameraOther       CameraEnd = "other"
)

type Camera struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	IsPhone bool   `json:"isPhone,omitempty"`
}

type CameraList struct {
	Items []Camera  `json:"items"`
	Lacks CameraEnd `json:"lacks,omitempty"`
}

type CameraQuality struct {
	LongestSide     int `json:"longestSide"`
	FramesPerSecond int `json:"framesPerSecond"`
	BytesPerSecond  int `json:"bytesPerSecond"`
}

func (q CameraQuality) Valid() bool {
	return q.LongestSide >= CameraShortestSide && q.LongestSide <= CameraLongestSide &&
		q.FramesPerSecond >= 1 && q.FramesPerSecond <= CameraMostFrames &&
		q.BytesPerSecond >= CameraLeastBytes && q.BytesPerSecond <= CameraMostBytes
}

type CameraOpen struct {
	CameraID string        `json:"cameraId"`
	Quality  CameraQuality `json:"quality"`
	Login    string        `json:"login"`
	Device   string        `json:"device"`
	Language string        `json:"language,omitempty"`
}

type CameraInput struct {
	Acknowledged int            `json:"acknowledged,omitempty"`
	Quality      *CameraQuality `json:"quality,omitempty"`
}

type CameraOutput struct {
	Accepted bool      `json:"accepted,omitempty"`
	TakenAt  int64     `json:"takenAt,omitempty"`
	Picture  []byte    `json:"picture,omitempty"`
	Skipped  bool      `json:"skipped,omitempty"`
	Ended    CameraEnd `json:"ended,omitempty"`
}
