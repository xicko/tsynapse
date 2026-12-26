package licenses

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "programs"

type LicenseTexts struct {
	Text string `json:"text" doc:"What tsyn licenses prints. After the license of tsynapse each part begins with a line of 72 dashes. Then come one line for each library with its version, terms and address, an empty line, and the text that they share"`
}

type Module struct{}

func (Module) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-licenses", http.MethodGet, "/licenses", tag, "Read the licenses of the libraries inside tsyn, which is the hub and the node", http.StatusOK), get)
}

func get(context.Context, *struct{}) (*core.Output[LicenseTexts], error) {
	return &core.Output[LicenseTexts]{Body: LicenseTexts{Text: Text()}}, nil
}

func (Module) Run(context.Context) error {
	return nil
}
