package coretest

import (
	"context"
	"net/http"
	"slices"
	"sync"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type Consents struct {
	Phones []string
	Lasts  bool

	mutex sync.Mutex
	asked []core.Consent
}

func (c *Consents) Need(ctx context.Context, wanted core.Consent) error {
	caller, _ := identity.FromContext(ctx)
	if len(c.Phones) == 0 || slices.Contains(c.Phones, caller.DeviceID) || c.Lasts && wanted.LastsFor > 0 {
		return nil
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if !wanted.Quiet {
		c.asked = append(c.asked, wanted)
	}
	return core.Problem(http.StatusForbidden, core.NeedsPhone, "only your phone or tablet can approve this")
}

func (c *Consents) Asked() []core.Consent {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return slices.Clone(c.asked)
}
