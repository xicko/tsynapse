package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/identity"
)

func (d Dependencies) RequireOwner(ctx context.Context, deviceID, refusal string) error {
	device, err := d.Devices.Find(ctx, deviceID)
	if errors.Is(err, ErrNotFound) {
		return huma.Error404NotFound("this device is not known")
	}
	if err != nil {
		return fmt.Errorf("find a device: %w", err)
	}
	if caller, _ := identity.FromContext(ctx); !d.IsOwner(caller, device.OwnerLogin) {
		return huma.Error403Forbidden(refusal)
	}
	return nil
}
