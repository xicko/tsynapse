package push

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/webaddress"
)

func (s *Service) testBark(ctx context.Context, deviceID string, outgoing message) error {
	sender := s.bark.Load()
	if sender == nil {
		return huma.Error503ServiceUnavailable(isStarting)
	}
	direct := &courier{bark: sender, queries: s.queries, logger: s.dependencies.Logger, now: s.dependencies.Now, pace: s.pace, outcomes: s.outcomes}
	err := direct.sendToBark(ctx, deviceID, outgoing)
	s.outcomes.note(providerBark, err, s.dependencies.Now())
	return whyBarkFailed(err)
}

func whyBarkFailed(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, errNoToken) {
		return huma.Error409Conflict("The hub has no address of Bark for this device yet. Paste it first.")
	}
	var failed *failure
	if !errors.As(err, &failed) || failed.provider == providerStore {
		return err
	}
	var refused webaddress.RefusedError
	switch {
	case failed.code == barkUnknown:
		return huma.Error409Conflict("The Bark server does not know this device. Open Bark, copy the address again and paste it here.")
	case failed.code == barkElsewhere:
		return huma.Error409Conflict(fmt.Sprintf("No Bark server answers there. %s", barkExample))
	case errors.As(failed.cause, &refused):
		return huma.Error409Conflict("The hub never calls that kind of address. Use the name or the address that the Bark server has in your network.")
	case failed.status == http.StatusUnauthorized, failed.status == http.StatusForbidden:
		return huma.Error409Conflict("The Bark server asks for a password. The hub cannot give one.")
	case failed.status == http.StatusTooManyRequests:
		return huma.Error503ServiceUnavailable("The Bark server has too much to do. Try again in a minute.")
	case failed.cause != nil:
		return huma.Error503ServiceUnavailable("The hub does not reach the Bark server. Check whether it runs, and whether the computer of the hub reaches it.")
	case failed.code != "":
		return huma.Error502BadGateway(fmt.Sprintf("Apple did not take the message: %s", failed.code))
	default:
		return huma.Error502BadGateway(fmt.Sprintf("The Bark server did not take the message: %s", failed.Error()))
	}
}
