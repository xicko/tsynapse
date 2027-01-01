//go:build !linux && !madeupcamera

package camera

import "log/slog"

const NeedsApp = true

func ofThisComputer(app *App, _ *slog.Logger) (eye, notice) {
	return app, app
}
