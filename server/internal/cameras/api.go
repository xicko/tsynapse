package cameras

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "cameras"

type Camera struct {
	ID      string `json:"id" doc:"Stays the same as long as the camera is plugged in at the same place"`
	Name    string `json:"name"`
	IsPhone bool   `json:"isPhone" doc:"A phone that the computer uses as a camera. Opening it takes the camera of the phone, so nothing chooses it by itself"`
}

type CameraList struct {
	Items []Camera `json:"items" nullable:"false"`
	Lacks string   `json:"lacks,omitempty" enum:"not-allowed,nobody-there,app-closed" doc:"Why this computer cannot name its cameras now"`
}

type CameraQuality struct {
	LongestSide     int `json:"longestSide" minimum:"160" maximum:"1920" doc:"Pixels. The pictures are never larger than the camera gives them"`
	FramesPerSecond int `json:"framesPerSecond" minimum:"1" maximum:"30"`
	BytesPerSecond  int `json:"bytesPerSecond" minimum:"20000" maximum:"4000000" doc:"How much may be under way decides how many pictures are left out"`
}

type CameraView struct {
	ID        string    `json:"id" format:"uuid"`
	DeviceID  string    `json:"deviceId"`
	CameraID  string    `json:"cameraId"`
	CreatedAt time.Time `json:"createdAt"`
	EndsAt    time.Time `json:"endsAt" doc:"When the view ends by itself"`
}

type DeviceInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

type OpenInput struct {
	Body struct {
		DeviceID string        `json:"deviceId" minLength:"1" maxLength:"64"`
		CameraID string        `json:"cameraId" minLength:"1" maxLength:"500"`
		Quality  CameraQuality `json:"quality"`
	}
}

type ViewInput struct {
	ViewID string `path:"viewId" format:"uuid"`
}

func (s *Service) Register(api huma.API, sockets chi.Router) {
	huma.Register(api, core.Operation("list-cameras", http.MethodGet, "/devices/{deviceId}/cameras", tag, "Name the cameras of a computer, without opening one", http.StatusOK), s.list)
	huma.Register(api, core.Operation("open-camera-view", http.MethodPost, "/camera-views", tag, "Look at a camera of a computer. The computer says who looks", http.StatusCreated), s.openView)
	huma.Register(api, core.Operation("close-camera-view", http.MethodDelete, "/camera-views/{viewId}", tag, "Stop to look at a camera", http.StatusNoContent), s.closeView)
	sockets.Get("/camera-views/{viewId}/stream", s.stream)
}

func (s *Service) list(context.Context, *DeviceInput) (*core.Output[CameraList], error) {
	return nil, errors.ErrUnsupported
}

func (s *Service) openView(context.Context, *OpenInput) (*core.Created[CameraView], error) {
	return nil, errors.ErrUnsupported
}

func (s *Service) closeView(context.Context, *ViewInput) (*core.Empty, error) {
	return nil, errors.ErrUnsupported
}

func (s *Service) stream(response http.ResponseWriter, _ *http.Request) {
	http.Error(response, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}
