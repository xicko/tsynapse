package straight

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	Proof      = "Upload-Receiver"
	bearer     = "Bearer "
	notWaiting = "nothing waits here for this request"
)

type Tailnet interface {
	Resolve(ctx context.Context, remoteAddress string) (identity.Caller, error)
}

type Caller struct {
	DeviceID string
	Key      string
}

func Known(tailnet Tailnet, logger *slog.Logger, serve func(http.ResponseWriter, *http.Request, Caller)) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		device, err := tailnet.Resolve(request.Context(), request.RemoteAddr)
		if errors.Is(err, identity.ErrUnknownPeer) {
			Refuse(response, http.StatusForbidden, "this computer moves files only on the tailnet")
			return
		}
		if err != nil {
			logger.Error("recognize who moves a file", "error", err)
			Refuse(response, http.StatusServiceUnavailable, "this computer cannot tell who is calling")
			return
		}
		key, found := strings.CutPrefix(request.Header.Get("Authorization"), bearer)
		if !found || key == "" {
			Refuse(response, http.StatusNotFound, notWaiting)
			return
		}
		serve(response, request, Caller{DeviceID: device.DeviceID, Key: key})
	}
}
