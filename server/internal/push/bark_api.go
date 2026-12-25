package push

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/webaddress"
)

const (
	barkIsOff   = "off"
	barkIsNew   = "new"
	barkWorks   = "works"
	barkFails   = "fails"
	barkForgot  = "forgotten"
	barkExample = "Copy the address in Bark once more. It looks like https://api.day.app/ and then a long key."
)

var (
	madeKey  = regexp.MustCompile(`^[0-9A-Za-z]{22}$`)
	typedKey = regexp.MustCompile(`^[0-9A-Za-z_-]{1,64}$`)
)

type Bark struct {
	State    string     `json:"state" enum:"off,new,works,fails,forgotten" doc:"off: no address is stored. new: nothing was sent since the hub started. forgotten: the Bark server no longer knows this device, so a new address is needed"`
	Server   string     `json:"server,omitempty" doc:"The host of the Bark server. The address itself is a secret and is never given back"`
	Mirrored bool       `json:"mirrored" doc:"Whether the device also gets copies of the notifications of other devices"`
	WorkedAt *time.Time `json:"workedAt,omitempty"`
}

type BarkInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

type PutBarkInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     struct {
		Address string `json:"address" minLength:"1" maxLength:"2000" writeOnly:"true" doc:"As Bark shows it, also with the text of its example behind the key"`
	}
}

type PatchBarkInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     struct {
		Mirrored bool `json:"mirrored"`
	}
}

func (s *Service) registerBark(api huma.API) {
	const path = "/devices/{deviceId}/bark"
	huma.Register(api, core.Operation("get-bark", http.MethodGet, path, tag, "Read whether the calling device gets its messages through Bark", http.StatusOK), s.getBark)
	huma.Register(api, core.Operation("put-bark", http.MethodPut, path, tag, "Send the messages for the calling device through Bark", http.StatusOK), s.putBark)
	huma.Register(api, core.Operation("update-bark", http.MethodPatch, path, tag, "Choose what the calling device gets through Bark", http.StatusOK), s.updateBark)
	huma.Register(api, core.Operation("delete-bark", http.MethodDelete, path, tag, "Send nothing more to the calling device through Bark", http.StatusNoContent), s.deleteBark)
}

func (s *Service) getBark(ctx context.Context, input *BarkInput) (*core.Output[Bark], error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	return s.barkOf(ctx, input.DeviceID)
}

func (s *Service) putBark(ctx context.Context, input *PutBarkInput) (*core.Output[Bark], error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	server, key, problem := splitBarkAddress(input.Body.Address)
	if problem != "" {
		return nil, huma.Error422UnprocessableEntity(problem)
	}
	saved := store.SavePushTokenParams{DeviceID: input.DeviceID, Provider: providerBark, Token: key, Accepts: acceptsNotification, Address: server}
	if err := s.saveToken(ctx, saved); err != nil {
		return nil, err
	}
	s.outcomes.forget(barkOn(input.DeviceID))
	return s.barkOf(ctx, input.DeviceID)
}

func (s *Service) updateBark(ctx context.Context, input *PatchBarkInput) (*core.Output[Bark], error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	chosen := store.ChoosePushMirroredParams{DeviceID: input.DeviceID, Provider: providerBark, Mirrored: input.Body.Mirrored}
	changed, err := s.queries.ChoosePushMirrored(ctx, chosen)
	if err != nil {
		return nil, fmt.Errorf("store what goes through Bark: %w", err)
	}
	if changed == 0 {
		return nil, huma.Error404NotFound("this device has no address of Bark yet")
	}
	return s.barkOf(ctx, input.DeviceID)
}

func (s *Service) deleteBark(ctx context.Context, input *BarkInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	if err := s.queries.DeletePushToken(ctx, store.DeletePushTokenParams{DeviceID: input.DeviceID, Provider: providerBark}); err != nil {
		return nil, fmt.Errorf("forget an address of Bark: %w", err)
	}
	s.outcomes.forget(barkOn(input.DeviceID))
	return nil, nil
}

func (s *Service) barkOf(ctx context.Context, deviceID string) (*core.Output[Bark], error) {
	rows, err := s.barks(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return &core.Output[Bark]{Body: Bark{State: barkIsOff}}, nil
	}
	known := s.outcomes.of(barkOn(deviceID))
	found := Bark{State: known.asBark(), Mirrored: rows[0].Mirrored}
	if address, err := url.Parse(rows[0].Address); err == nil {
		found.Server = address.Host
	}
	if !known.workedAt.IsZero() {
		found.WorkedAt = new(known.workedAt.UTC())
	}
	return &core.Output[Bark]{Body: found}, nil
}

func (s *Service) barks(ctx context.Context, deviceID string) ([]store.ListPushTokensRow, error) {
	rows, err := s.queries.ListPushTokens(ctx, store.ListPushTokensParams{Providers: []string{providerBark}, OnlyDeviceID: deviceID})
	if err != nil {
		return nil, fmt.Errorf("list who gets messages through Bark: %w", err)
	}
	return rows, nil
}

func (o outcome) asBark() string {
	switch {
	case o.unknown:
		return barkForgot
	case o.failures > 0:
		return barkFails
	case o.at.IsZero():
		return barkIsNew
	default:
		return barkWorks
	}
}

func splitBarkAddress(text string) (server, key, problem string) {
	text = strings.TrimSpace(text)
	if !strings.Contains(text, "://") {
		text = "https://" + text
	}
	if problem := webaddress.Problem(text); problem != "" {
		return "", "", problem
	}
	parsed, err := url.Parse(text)
	if err != nil {
		return "", "", barkExample
	}
	parts := strings.FieldsFunc(parsed.EscapedPath(), func(character rune) bool { return character == '/' })
	at := -1
	for index, part := range parts {
		if madeKey.MatchString(part) {
			at = index
			break
		}
	}
	if at < 0 && len(parts) == 1 && typedKey.MatchString(parts[0]) {
		at = 0
	}
	if at < 0 {
		return "", "", barkExample
	}
	base := url.URL{Scheme: parsed.Scheme, Host: parsed.Host}
	server = base.String()
	for _, part := range parts[:at] {
		server += "/" + part
	}
	return server, parts[at], ""
}
