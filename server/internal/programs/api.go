package programs

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "programs"

type Program struct {
	Name          string `json:"name" doc:"The name of the file"`
	OS            string `json:"os" enum:"darwin,linux,windows"`
	Arch          string `json:"arch" enum:"amd64,arm64"`
	MinimumSystem string `json:"minimumSystem,omitempty" doc:"The oldest macOS it runs on, such as 12.0"`
	SizeBytes     int64  `json:"sizeBytes"`
	SHA256        string `json:"sha256" doc:"Lowercase hex"`
}

type ProgramList struct {
	Version string        `json:"version" doc:"The release that the programs belong to"`
	BuiltAt int64         `json:"builtAt,omitempty" doc:"When the release was built, in seconds since 1970. Absent when the release is not signed"`
	Items   []Program     `json:"items" nullable:"false"`
	Apps    []ReleasedApp `json:"apps,omitempty" nullable:"false" doc:"The apps for phones and desktops that the hub gives out. A release without an app for Macs leaves the one of an earlier release here, with its own version. Absent when there are none"`

	Statement string `json:"statement,omitempty" doc:"The signed text. A computer trusts this one and not the list. Absent when the release is not signed"`
	Signature string `json:"signature,omitempty" doc:"Ed25519, as base64, made on the computer that built the release"`

	Keys []ReleaseKeys `json:"keys,omitempty" nullable:"false" doc:"Every list of the keys that may sign a release, the oldest first, so that a computer that missed some of them can follow. Absent when there was never more than the first key"`
}

type ReleaseKeys struct {
	Statement string `json:"statement" doc:"The signed text with the number of the list and the public keys that may sign from then on"`
	Signature string `json:"signature" doc:"Ed25519, as base64, made with a key that could sign before"`
}

type ProgramInput struct {
	Name string `path:"name" maxLength:"100"`
}

type ScriptInput struct {
	host string
}

func (i *ScriptInput) Resolve(ctx huma.Context) []error {
	i.host = ctx.Host()
	return nil
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-programs", http.MethodGet, "/programs", tag, "List the programs and apps that this hub gives out", http.StatusOK), s.list)
	huma.Register(api, contentOperation("get-program", "/programs/{name}", "Download a program or an app", "application/octet-stream"), s.download)
	huma.Register(api, desktopUpdateOperation(), s.desktopUpdate)
	huma.Register(api, core.Operation("get-install-commands", http.MethodGet, "/install-commands", tag, "Get the commands that make another computer a node of this hub", http.StatusOK), s.commands)
	for _, script := range scripts {
		huma.Register(api, contentOperation(script.operation, script.path, script.summary, script.mediaType), s.script(script))
	}
}

func contentOperation(id, path, summary, mediaType string) huma.Operation {
	operation := core.Operation(id, http.MethodGet, path, tag, summary, http.StatusOK)
	operation.Responses = map[string]*huma.Response{
		"200": {
			Description: http.StatusText(http.StatusOK),
			Content:     map[string]*huma.MediaType{mediaType: {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}},
		},
	}
	return operation
}
