package cameras

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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
		AttemptID string        `json:"attemptId" format:"uuid" doc:"A new random id for each look. An approval of the phone counts only for the attempt that asked for it, so a computer keeps the id when it asks again after that"`
		DeviceID  string        `json:"deviceId" minLength:"1" maxLength:"64"`
		CameraID  string        `json:"cameraId" minLength:"1" maxLength:"500"`
		Quality   CameraQuality `json:"quality"`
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

func (s *Service) list(ctx context.Context, input *DeviceInput) (*core.Output[CameraList], error) {
	if err := s.mayLook(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	known, err := s.camerasOf(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	list := CameraList{Items: make([]Camera, 0, len(known.Items)), Lacks: string(known.Lacks)}
	for _, camera := range known.Items {
		list.Items = append(list.Items, Camera(camera))
	}
	return &core.Output[CameraList]{Body: list}, nil
}

func (s *Service) openView(ctx context.Context, input *OpenInput) (*core.Created[CameraView], error) {
	opened, err := s.open(ctx, input.Body.DeviceID, input.Body.CameraID, strings.ToLower(input.Body.AttemptID), nodelink.CameraQuality(input.Body.Quality))
	if err != nil {
		return nil, err
	}
	return &core.Created[CameraView]{Location: httpx.BasePath + "/camera-views/" + opened.ID, Body: opened}, nil
}

func (s *Service) closeView(ctx context.Context, input *ViewInput) (*core.Empty, error) {
	caller, _ := identity.FromContext(ctx)
	closing, err := s.find(input.ViewID, func(open *view) bool { return caller.IsPerson() && open.viewer.Login == caller.Login })
	if err != nil {
		return nil, err
	}
	closing.stopBy(caller, nodelink.CameraLeft)
	select {
	case <-closing.recorded:
		return nil, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
