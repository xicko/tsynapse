package screens

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const tag = "screens"

type Screen struct {
	ID        string    `json:"id" format:"uuid"`
	DeviceID  string    `json:"deviceId"`
	NodeID    string    `json:"nodeId" doc:"The computer that reaches the phone"`
	CreatedAt time.Time `json:"createdAt"`
}

type ScreenQuality struct {
	LongestSide     int `json:"longestSide" minimum:"160" maximum:"4096" doc:"Pixels"`
	BitRate         int `json:"bitRate" minimum:"100000" maximum:"40000000" doc:"Bits per second"`
	FramesPerSecond int `json:"framesPerSecond" minimum:"1" maximum:"120"`
}

type OpenScreenInput struct {
	Body struct {
		DeviceID string        `json:"deviceId" minLength:"1" maxLength:"64" doc:"The Android phone whose screen to show over ADB. The hub picks the computer"`
		Quality  ScreenQuality `json:"quality"`
		Dark     bool          `json:"dark,omitempty" doc:"Keep the display of the phone itself dark"`
	}
}

type PathInput struct {
	ScreenID string `path:"screenId" format:"uuid"`
}

func (s *Service) Register(api huma.API, sockets chi.Router) {
	huma.Register(api, core.Operation("open-screen", http.MethodPost, "/screens", tag, "Show the screen of an Android phone", http.StatusCreated), s.openScreen)
	huma.Register(api, core.Operation("close-screen", http.MethodDelete, "/screens/{screenId}", tag, "Stop to show a screen", http.StatusNoContent), s.closeScreen)
	sockets.Get("/screens/{screenId}/stream", s.stream)
}

func (s *Service) openScreen(ctx context.Context, input *OpenScreenInput) (*core.Created[Screen], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	opened, err := s.open(ctx, owner, input.Body.DeviceID, nodelink.ScreenOpen{
		Quality: nodelink.ScreenQuality(input.Body.Quality),
		Dark:    input.Body.Dark,
	})
	if err != nil {
		return nil, err
	}
	return &core.Created[Screen]{Location: httpx.BasePath + "/screens/" + opened.ID, Body: opened}, nil
}

func (s *Service) closeScreen(ctx context.Context, input *PathInput) (*core.Empty, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	closing, err := s.find(owner, input.ScreenID)
	if err != nil {
		return nil, err
	}
	closing.stop(errClosed)
	select {
	case <-closing.recorded:
		return nil, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func ownerOf(ctx context.Context) (string, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return "", huma.Error401Unauthorized("the caller is unknown")
	}
	if caller.Login == "" {
		return "", huma.Error403Forbidden("the screen of a phone is shown to a person, and this device has no owner")
	}
	return caller.Login, nil
}
