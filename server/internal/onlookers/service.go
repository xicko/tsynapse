package onlookers

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	reportTimeout  = 8 * time.Second
	tidyEvery      = time.Minute
	forgottenAfter = 3 * time.Minute
	toldAgainAfter = 15 * time.Minute

	byTheHub = "hub"
)

type look struct {
	deviceID string
	core.Onlooker
}

func (l look) isSameAs(other look) bool {
	return l.deviceID == other.deviceID && l.DeviceID == other.DeviceID && l.Address == other.Address && l.Way == other.Way && l.OnlyWatches == other.OnlyWatches
}

type Service struct {
	dependencies core.Dependencies

	mutex  sync.Mutex
	looks  map[string][]look
	sees   map[string]bool
	toldAt map[string]time.Time
	gone   core.Lasting
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies, looks: map[string][]look{}, sees: map[string]bool{}, toldAt: map[string]time.Time{}}
}

func (s *Service) Register(huma.API, chi.Router) {}

func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(tidyEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.tidy(ctx)
		}
	}
}

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodScreenViews: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var told nodelink.ScreenViews
			if err := json.Unmarshal(body, &told); err != nil {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "who looks at a screen is not readable")
			}
			if len(told.Views) > nodelink.MostScreenViews {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "at most %d views at once", nodelink.MostScreenViews)
			}
			ctx, cancel := context.WithTimeout(ctx, reportTimeout)
			defer cancel()
			if err := s.take(ctx, nodeID, told); err != nil {
				s.dependencies.Logger.Error("note who looks at a screen", "node", nodeID, "error", err)
				return nil, nodelink.Errorf(nodelink.CodeInternal, "who looks at a screen was not noted")
			}
			return struct{}{}, nil
		},
	}
}

func (s *Service) take(ctx context.Context, nodeID string, told nodelink.ScreenViews) error {
	looks := make([]look, 0, len(told.Views))
	for _, view := range told.Views {
		found, isKnown, err := s.lookOf(ctx, nodeID, view)
		if err != nil {
			return err
		}
		if isKnown && !slices.ContainsFunc(looks, found.isSameAs) {
			looks = append(looks, found)
		}
	}
	s.mutex.Lock()
	hadSight, isKnown := s.sees[nodeID]
	s.sees[nodeID] = told.Sees
	s.mutex.Unlock()
	if !isKnown || hadSight != told.Sees {
		s.dependencies.Events.Publish(events.SecurityUpdated, nil)
	}
	for _, begun := range s.replace(ctx, nodeID, looks) {
		s.note(ctx, begun)
	}
	return nil
}

func (s *Service) lookOf(ctx context.Context, nodeID string, view nodelink.ScreenView) (found look, isKnown bool, err error) {
	now := s.dependencies.Now()
	found = look{deviceID: nodeID, Onlooker: core.Onlooker{Way: string(view.Way), OnlyWatches: view.OnlyWatches}}
	if !slices.Contains(ways, view.Way) {
		found.Way = string(nodelink.WayRemoteDesktop)
	}
	if !view.Since.IsZero() && !view.Since.After(now) {
		found.Since = view.Since.UTC().Truncate(time.Second)
	} else {
		found.Since = now.UTC().Truncate(time.Second)
	}
	found.BeganBefore = view.BeganBefore
	if view.Way == nodelink.WayScrcpy {
		found.DeviceID = nodeID
		if found.deviceID, err = s.firstAt(ctx, nodeID, now, view.Phone); err != nil || found.deviceID == "" || found.deviceID == nodeID {
			return look{}, false, err
		}
	} else if view.From.IsValid() {
		from := view.From.Unmap().WithZone("")
		if found.DeviceID, err = s.firstAt(ctx, nodeID, now, []netip.Addr{from}); err != nil {
			return look{}, false, err
		}
		if found.DeviceID == "" {
			found.Address = from.String()
		}
	}
	if found.Name, err = s.nameOf(ctx, found.DeviceID); err != nil {
		return look{}, false, err
	}
	return found, true, nil
}

var ways = []nodelink.ScreenWay{nodelink.WayScreenSharing, nodelink.WayVNC, nodelink.WayRemoteDesktop, nodelink.WayScrcpy}

func (s *Service) firstAt(ctx context.Context, seenBy string, at time.Time, addresses []netip.Addr) (string, error) {
	for _, address := range addresses[:min(len(addresses), nodelink.MostPhoneAddresses)] {
		deviceID, err := s.dependencies.Places.DeviceAt(ctx, address.Unmap().WithZone(""), seenBy, at)
		if err == nil {
			return deviceID, nil
		}
		if !errors.Is(err, core.ErrNotFound) {
			return "", err
		}
	}
	return "", nil
}

func (s *Service) nameOf(ctx context.Context, deviceID string) (string, error) {
	if deviceID == "" {
		return "", nil
	}
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if errors.Is(err, core.ErrNotFound) {
		return "", nil
	}
	return device.DisplayName(), err
}

func (s *Service) replace(ctx context.Context, source string, looks []look) (begun []look) {
	s.mutex.Lock()
	before := s.looks[source]
	var changed []string
	for index := range looks {
		if known := slices.IndexFunc(before, looks[index].isSameAs); known >= 0 {
			looks[index].Since, looks[index].BeganBefore = before[known].Since, before[known].BeganBefore
			continue
		}
		begun = append(begun, looks[index])
		changed = append(changed, looks[index].deviceID)
	}
	for _, one := range before {
		if !slices.ContainsFunc(looks, one.isSameAs) {
			changed = append(changed, one.deviceID)
		}
	}
	if s.looks[source] = looks; len(looks) == 0 {
		delete(s.looks, source)
	}
	s.mutex.Unlock()
	slices.Sort(changed)
	for _, deviceID := range slices.Compact(changed) {
		s.dependencies.Events.Publish(events.DeviceUpdated, events.DeviceData{DeviceID: deviceID})
		s.tell(ctx, deviceID)
	}
	return begun
}

func (s *Service) tell(ctx context.Context, deviceID string) {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if err != nil {
		if !errors.Is(err, core.ErrNotFound) {
			s.dependencies.Logger.Error("find the phone that is looked at", "device", deviceID, "error", err)
		}
		return
	}
	if !strings.EqualFold(device.OS, "android") {
		return
	}
	s.mutex.Lock()
	s.toldAt[deviceID] = s.dependencies.Now()
	s.mutex.Unlock()
	s.dependencies.Push.Nudge(deviceID, core.NudgeOnlookers)
}

func (s *Service) note(ctx context.Context, begun look) {
	s.dependencies.Security.NoteOnce(ctx, core.SecurityEvent{
		Kind:          core.ScreenWatched,
		DeviceID:      begun.deviceID,
		OtherDeviceID: begun.DeviceID,
		Service:       begun.Way,
		Address:       begun.Address,
		At:            begun.Since,
		Quiet:         s.isInUse(begun.DeviceID),
	})
}

func (s *Service) isInUse(deviceID string) bool {
	return deviceID != "" && (slices.Contains(s.dependencies.Devices.PhonesInUse(), deviceID) || slices.Contains(s.dependencies.Devices.QuietingPhones(), deviceID))
}

func (s *Service) Shown(ctx context.Context, screenID, deviceID string) (ended func()) {
	caller, _ := identity.FromContext(ctx)
	ctx = context.WithoutCancel(ctx)
	name, err := s.nameOf(ctx, caller.DeviceID)
	if err != nil {
		s.dependencies.Logger.Error("read the name of a device that looks at a phone", "error", err)
	}
	source := byTheHub + ":" + screenID
	s.replace(ctx, source, []look{{deviceID: deviceID, Onlooker: core.Onlooker{
		DeviceID: caller.DeviceID, Name: name, Way: string(nodelink.WayScrcpy), Since: s.dependencies.Now().UTC().Truncate(time.Second),
	}}})
	return func() { s.replace(ctx, source, nil) }
}

func (s *Service) Of(deviceID string) []core.Onlooker {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	var found []core.Onlooker
	for _, looks := range s.looks {
		for _, one := range looks {
			if one.deviceID == deviceID {
				found = append(found, one.Onlooker)
			}
		}
	}
	slices.SortFunc(found, func(one, other core.Onlooker) int {
		return cmp.Or(one.Since.Compare(other.Since), cmp.Compare(one.DeviceID, other.DeviceID), cmp.Compare(one.Address, other.Address))
	})
	return found
}

func (s *Service) Sees(nodeID string) (sees, isKnown bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	sees, isKnown = s.sees[nodeID]
	return sees, isKnown
}

func (s *Service) tidy(ctx context.Context) {
	now, connected := s.dependencies.Now(), s.dependencies.Nodes.NodeIDs()
	var left, again []string
	s.mutex.Lock()
	for source, looks := range s.looks {
		isGone := !strings.HasPrefix(source, byTheHub+":") && !slices.Contains(connected, source)
		if s.gone.For(source, isGone, now) >= forgottenAfter {
			left = append(left, source)
			continue
		}
		for _, one := range looks {
			if told, wasTold := s.toldAt[one.deviceID]; wasTold && now.Sub(told) >= toldAgainAfter {
				again = append(again, one.deviceID)
			}
		}
	}
	s.mutex.Unlock()
	for _, source := range left {
		s.gone.For(source, false, now)
		s.replace(ctx, source, nil)
	}
	slices.Sort(again)
	for _, deviceID := range slices.Compact(again) {
		s.tell(ctx, deviceID)
	}
}
