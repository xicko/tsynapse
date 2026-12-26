package adb

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/sync/singleflight"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	wordLasts    = 4 * time.Second
	listPatience = time.Second

	proofPath = "/adb/cable-proofs"
)

var (
	errNoProof    = errors.New("the phone on the cable did not call the hub over tailscale")
	errNotReached = errors.New("the hub has no address on the tailnet that a phone could call")
)

func (s *Service) UseHubAddresses(addresses func() []string) {
	s.hubAddresses = addresses
}

func (s *Service) LinkHandlers(string) map[string]nodelink.Handler {
	return nil
}

func (s *Service) NodeChanged(_ context.Context, nodeID string, _ []nodelink.Capability) {
	s.cables.forgetAt(nodeID)
}

func (s *Service) hearProof(ctx context.Context, input *ProveCableInput) (*core.Empty, error) {
	caller, _ := identity.FromContext(ctx)
	if caller.DeviceID == "" || !s.cables.hear(input.Body.Word, caller.DeviceID) {
		return nil, huma.Error404NotFound("nobody waits for this word")
	}
	return &core.Empty{}, nil
}

func (s *Service) prove(ctx context.Context, at plug) (string, error) {
	hub, err := s.hubForPhones()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, wordLasts)
	defer cancel()
	word, heard := s.cables.expect()
	defer s.cables.forget(word)
	request := nodelink.ADBRun{
		Serial:    at.name(),
		Arguments: []string{"shell", "nc", "-w", "3", hub.Addr().String(), fmt.Sprint(hub.Port())},
		Input:     proofRequest(hub, word),
		TimeoutMS: wordLasts.Milliseconds(),
	}
	var result nodelink.ADBResult
	asked := s.call(ctx, at.nodeID, nodelink.MethodADBRun, request, &result)
	if errors.Is(asked, nodelink.ErrDisconnected) {
		return "", asked
	}
	select {
	case deviceID := <-heard:
		return s.phoneCalled(ctx, deviceID)
	default:
		return "", errors.Join(errNoProof, asked)
	}
}

func (s *Service) phoneCalled(ctx context.Context, deviceID string) (string, error) {
	device, err := s.dependencies.Devices.Find(context.WithoutCancel(ctx), deviceID)
	if err != nil {
		return "", fmt.Errorf("find the phone that proved itself: %w", err)
	}
	if !strings.EqualFold(device.OS, "android") {
		return "", errNoProof
	}
	return device.ID, nil
}

func (s *Service) hubForPhones() (netip.AddrPort, error) {
	for _, address := range s.hubAddresses() {
		if hub, err := netip.ParseAddrPort(strings.TrimPrefix(address, "http://")); err == nil {
			return hub, nil
		}
	}
	return netip.AddrPort{}, errNotReached
}

func proofRequest(hub netip.AddrPort, word string) string {
	body := `{"word":"` + word + `"}`
	return "POST /api/v1" + proofPath + " HTTP/1.0\r\nHost: " + hub.String() +
		"\r\nContent-Type: application/json\r\nContent-Length: " + fmt.Sprint(len(body)) + "\r\n\r\n" + body
}

func (s *Service) wonderAbout(ctx context.Context, at plug) <-chan singleflight.Result {
	return s.proving.DoChan(at.String(), func() (any, error) {
		if deviceID, isKnown := s.cables.ownerOf(at, s.dependencies.Now()); isKnown {
			return deviceID, nil
		}
		deviceID, err := s.prove(context.WithoutCancel(ctx), at)
		if err != nil {
			s.dependencies.Logger.Debug("ask a phone on a cable who it is", "node", at.nodeID, "error", shortened(err))
		}
		if errors.Is(err, nodelink.ErrDisconnected) {
			return "", nil
		}
		s.cables.remember(at, deviceID, s.dependencies.Now())
		return deviceID, nil
	})
}

func (s *Service) ownerOf(ctx context.Context, at plug) string {
	if deviceID, isKnown := s.cables.ownerOf(at, s.dependencies.Now()); isKnown {
		return deviceID
	}
	select {
	case <-s.wonderAbout(ctx, at):
	case <-ctx.Done():
	}
	deviceID, _ := s.cables.ownerOf(at, s.dependencies.Now())
	return deviceID
}

func (s *Service) ownersOf(ctx context.Context, plugs []plug, search nodelink.ADBList) map[plug]string {
	if !search.LooksForCables {
		return s.knownOwnersOf(plugs)
	}
	ctx, cancel := context.WithTimeout(ctx, listPatience)
	defer cancel()
	owners := make([]string, len(plugs))
	var asking sync.WaitGroup
	for index, at := range plugs {
		asking.Go(func() { owners[index] = s.ownerOf(ctx, at) })
	}
	asking.Wait()
	found := make(map[plug]string, len(plugs))
	for index, at := range plugs {
		found[at] = owners[index]
	}
	return found
}

func (s *Service) knownOwnersOf(plugs []plug) map[plug]string {
	found := make(map[plug]string, len(plugs))
	for _, at := range plugs {
		found[at], _ = s.cables.ownerOf(at, s.dependencies.Now())
	}
	return found
}

func (s *Service) pluggedIn(ctx context.Context, device core.Device) (plug, bool) {
	if !strings.EqualFold(device.OS, "android") {
		return plug{}, false
	}
	linked := s.linkedNodes()
	for _, at := range s.cables.of(device.ID, s.dependencies.Now()) {
		if slices.Contains(linked, at.nodeID) && slices.Contains(plugsIn(s.ask(ctx, at.nodeID, nodelink.ADBList{})), at) {
			return at, true
		}
	}
	if device.ADBPort > 0 {
		return plug{}, false
	}
	return s.searchCables(ctx, device.ID)
}

func (s *Service) vouchedFor(ctx context.Context, device target) target {
	if device.guessed {
		if at, isIn := s.searchCables(ctx, device.deviceID); isIn {
			return device.through(at)
		}
	}
	return device
}

func (s *Service) searchCables(ctx context.Context, deviceID string) (plug, bool) {
	if s.cables.misses(deviceID, s.dependencies.Now()) {
		return plug{}, false
	}
	at, isFound := s.lookEverywhere(ctx, deviceID)
	if !isFound && ctx.Err() == nil {
		s.cables.miss(deviceID, s.dependencies.Now())
	}
	return at, isFound
}

func (s *Service) lookEverywhere(ctx context.Context, deviceID string) (plug, bool) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	matches := make(chan plug)
	go func() {
		defer close(matches)
		var proving sync.WaitGroup
		for report := range s.survey(ctx, nodelink.ADBList{LooksForCables: true}) {
			for _, at := range plugsIn(report) {
				proving.Go(func() {
					if s.ownerOf(ctx, at) != deviceID {
						return
					}
					select {
					case matches <- at:
					case <-ctx.Done():
					}
				})
			}
		}
		proving.Wait()
	}()
	at, isFound := <-matches
	return at, isFound
}
