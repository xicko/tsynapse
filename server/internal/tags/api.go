package tags

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const group = "tags"

type Tag struct {
	ID           string      `json:"id" format:"uuid"`
	Name         string      `json:"name"`
	Action       core.Action `json:"action"`
	TargetName   string      `json:"targetName,omitempty" doc:"The name of the device or the job, or words for its rules. Absent when it is gone, and then the tag does nothing"`
	LastTappedAt *time.Time  `json:"lastTappedAt,omitempty"`
	CreatedAt    time.Time   `json:"createdAt"`
}

type NewTag struct {
	Tag  Tag    `json:"tag"`
	Code string `json:"code" doc:"What is written on the sticker. The hub keeps only a hash of it and never answers it again"`
}

type NewTagOutput struct {
	Location     string `header:"Location"`
	CacheControl string `header:"Cache-Control"`
	Body         NewTag
}

type TagTap struct {
	State   string `json:"state" enum:"done,repeated,locked" doc:"repeated: the same tag was tapped a moment ago, and that tap counts. locked: nothing was done, because this needs the app lock"`
	Message string `json:"message" doc:"What was done, in words" translate:"yes"`
}

type PathInput struct {
	TagID string `path:"tagId" format:"uuid"`
}

type CreateTagInput struct {
	Body struct {
		Name   string      `json:"name" minLength:"1" maxLength:"100"`
		Action core.Action `json:"action"`
	}
}

type UpdateTagInput struct {
	PathInput
	Body struct {
		Name   *string      `json:"name,omitempty" minLength:"1" maxLength:"100"`
		Action *core.Action `json:"action,omitempty"`
	}
}

type TapInput struct {
	Body struct {
		Code   string `json:"code" pattern:"^[0-9A-Za-z_-]{22}$" doc:"What the sticker holds"`
		Locked bool   `json:"locked,omitempty" doc:"True while the app lock of the phone is on and closed. A job that sends a prompt to an agent is then not started, also not by a rule"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-tags", http.MethodGet, "/tags", group, "List NFC tags, newest first", http.StatusOK), s.list)
	huma.Register(api, core.Operation("create-tag", http.MethodPost, "/tags", group, "Create an NFC tag and answer the code for its sticker", http.StatusCreated), s.create)
	huma.Register(api, core.Operation("update-tag", http.MethodPatch, "/tags/{tagId}", group, "Change the name of a tag or what it does", http.StatusOK), s.update)
	huma.Register(api, core.Operation("delete-tag", http.MethodDelete, "/tags/{tagId}", group, "Delete a tag, so its sticker does nothing any more", http.StatusNoContent), s.remove)
	huma.Register(api, core.Operation("tap-tag", http.MethodPost, "/tag-taps", group, "Do now what the tag with this code does", http.StatusOK), s.tap)
}
