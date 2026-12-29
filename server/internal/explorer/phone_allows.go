package explorer

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	changeConsent = "explorer.change"
	serverConsent = "explorer.server"

	changesLast  = time.Hour
	addressLasts = 10 * time.Minute
	serverPlace  = "server:"
)

func isOwn(ctx context.Context, deviceID string) bool {
	caller, _ := identity.FromContext(ctx)
	return caller.DeviceID != "" && caller.DeviceID == deviceID
}

func isPerson(ctx context.Context) bool {
	caller, _ := identity.FromContext(ctx)
	return caller.IsPerson()
}

func (s *Service) changesOn(ctx context.Context, deviceID string) core.Consent {
	name := core.NameOf(ctx, s.dependencies.Devices, deviceID)
	says := wording.Say("Change files on %s and on its servers for one hour, and open files there that can hold a key or a login", name)
	if isOwn(ctx, deviceID) {
		says = wording.Say("Change files on the servers of %s for one hour", name)
	}
	return core.Consent{Kind: changeConsent, Subject: deviceID, Says: says, LastsFor: changesLast}
}

func (s *Service) needPhoneToChange(ctx context.Context, deviceID string, placeIDs ...string) error {
	onServer := slices.ContainsFunc(placeIDs, func(id string) bool { return strings.HasPrefix(id, serverPlace) })
	if !isPerson(ctx) || isOwn(ctx, deviceID) && !onServer {
		return nil
	}
	return s.dependencies.Consents.Need(ctx, s.changesOn(ctx, deviceID))
}

func (s *Service) askToChange(ctx context.Context, input *ExplorerPermissionInput) (*core.Empty, error) {
	if err := admit(ctx); err != nil {
		return nil, err
	}
	return nil, s.needPhoneToChange(ctx, input.Body.DeviceID)
}

func (s *Service) needPhoneToOpen(ctx context.Context, deviceID string, isPrivate bool) error {
	if !isPrivate || isOwn(ctx, deviceID) {
		return nil
	}
	wanted := s.changesOn(ctx, deviceID)
	wanted.Quiet = true
	return s.dependencies.Consents.Need(ctx, wanted)
}

func (s *Service) staysClosed(ctx context.Context, deviceID string, isPrivate bool) (bool, error) {
	err := s.needPhoneToOpen(ctx, deviceID, isPrivate)
	var refused huma.StatusError
	if errors.As(err, &refused) && refused.GetStatus() == http.StatusForbidden {
		return true, nil
	}
	return false, err
}

func (s *Service) needPhoneForServer(ctx context.Context, deviceID string, server nodelink.ExplorerServer) error {
	isNew := server.PlaceID == ""
	if !isPerson(ctx) || !isNew && server == (nodelink.ExplorerServer{PlaceID: server.PlaceID}) {
		return nil
	}
	name := core.NameOf(ctx, s.dependencies.Devices, deviceID)
	says := wording.Say("Connect %s to a server and keep it among its places", name)
	if !isNew {
		says = wording.Say("Change a server of %s", name)
	}
	detail := addressOf(server)
	server.Name, server.Password = nil, nil
	if isNew {
		server.TrustFingerprint = ""
	}
	return s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: serverConsent, Subject: []any{deviceID, server}, Says: says, Detail: detail, LastsFor: addressLasts,
	})
}

func addressOf(server nodelink.ExplorerServer) string {
	var parts []string
	for _, part := range []struct {
		name  string
		value *string
	}{{"kind", server.Server}, {"host", server.Host}, {"login", server.Login}, {"folder", server.Folder}, {"name", server.Name}} {
		if part.value != nil {
			parts = append(parts, part.name+": "+cmp.Or(*part.value, "-"))
		}
	}
	if server.Port != nil {
		parts = append(parts, fmt.Sprintf("port: %d", *server.Port))
	}
	if server.IsEncrypted != nil && !*server.IsEncrypted {
		parts = append(parts, "without encryption")
	}
	if server.TrustFingerprint != "" {
		parts = append(parts, "key: "+server.TrustFingerprint)
	}
	if server.Password != nil {
		parts = append(parts, "a new password")
	}
	return strings.Join(parts, "\n")
}

func placesOf(wanted nodelink.ExplorerNewJob) []string {
	var ids []string
	for _, item := range wanted.Items {
		ids = append(ids, item.PlaceID)
	}
	if wanted.AllIn != nil {
		ids = append(ids, wanted.AllIn.PlaceID)
	}
	if wanted.To != nil {
		ids = append(ids, wanted.To.PlaceID)
	}
	return ids
}
