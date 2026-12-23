package terminals

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
)

const (
	windowParameter   = "window"
	viewerParameter   = "viewer"
	takeoverParameter = "takeover"

	smallestWindow = outputSize
	largestWindow  = 1 << 20
)

var viewerName = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

type arrival struct {
	window int
	viewer string
	yields bool
}

func arrivalOf(request *http.Request) (arrival, error) {
	query := request.URL.Query()
	window, err := windowOf(query)
	if err != nil {
		return arrival{}, err
	}
	viewer := query.Get(viewerParameter)
	if query.Has(viewerParameter) && !viewerName.MatchString(viewer) {
		return arrival{}, huma.Error400BadRequest("the viewer must be a name of 1 to 64 letters, digits and hyphens")
	}
	takeover := query.Get(takeoverParameter)
	if query.Has(takeoverParameter) && takeover != "true" && takeover != "false" {
		return arrival{}, huma.Error400BadRequest("takeover must be true or false")
	}
	return arrival{window: window, viewer: viewer, yields: takeover == "false"}, nil
}

func windowOf(query url.Values) (int, error) {
	if !query.Has(windowParameter) {
		return 0, nil
	}
	window, err := strconv.Atoi(query.Get(windowParameter))
	if err != nil || window < smallestWindow || window > largestWindow {
		return 0, huma.Error400BadRequest("the window must be a number of bytes from 32768 to 1048576")
	}
	return window, nil
}

func (a arrival) mayReplace(present arrival) bool {
	return !a.yields || a.viewer != "" && a.viewer == present.viewer
}
