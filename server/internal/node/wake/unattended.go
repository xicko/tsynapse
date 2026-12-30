package wake

import (
	"context"

	"tailscale.com/client/local"
	"tailscale.com/ipn"
)

type tailscalePreferences interface {
	GetPrefs(ctx context.Context) (*ipn.Prefs, error)
}

func TailscaleNeedsSomeoneIn(ctx context.Context, socket string) bool {
	return needsSomeoneIn(ctx, &local.Client{Socket: socket, UseSocketOnly: socket != ""})
}

func needsSomeoneIn(ctx context.Context, tailscale tailscalePreferences) bool {
	preferences, err := tailscale.GetPrefs(ctx)
	return err == nil && !preferences.ForceDaemon
}
