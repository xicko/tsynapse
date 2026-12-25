package devices

import (
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type LastBeside struct {
	DeviceID   string    `json:"deviceId"`
	SeenAt     time.Time `json:"seenAt" doc:"When it was last there"`
	StillThere bool      `json:"stillThere" doc:"It is on and there, but its node cannot send the packets"`
}

func (s *Service) lastBeside(asleep sleeper, chance WakeUp, seen view) *LastBeside {
	if chance != wakeUpUnsure && chance != wakeUpNoNode {
		return nil
	}
	var last *LastBeside
	for _, candidate := range seen.known {
		if candidate.ID == asleep.deviceID || isPhone(candidate.Os) || !s.mayLocate(seen.caller, candidate) {
			continue
		}
		candidate.Online = candidate.Online && !s.power.isGone(candidate.ID)
		found := sightingBeside(asleep, candidate, seen.cards[candidate.ID])
		if found != nil && (last == nil || found.SeenAt.After(last.SeenAt)) {
			last = found
		}
	}
	return last
}

func sightingBeside(asleep sleeper, candidate store.Device, cards []store.DeviceCard) *LastBeside {
	cards = slices.DeleteFunc(slices.Clone(cards), func(card store.DeviceCard) bool { return card.Source != foundByComputer })
	if len(cards) == 0 {
		return nil
	}
	seenAt, isCurrent := lastOnNetwork(asleep, candidate.ID, cards)
	if place, isSame := samePlace(asleep, candidate.ID, cards); isSame {
		seenAt, isCurrent = later(seenAt, place.SeenAt), true
	}
	if seenAt.IsZero() {
		return nil
	}
	if isCurrent && candidate.LastSeenAt != nil {
		seenAt = later(seenAt, *candidate.LastSeenAt)
	}
	return &LastBeside{DeviceID: candidate.ID, SeenAt: seenAt, StillThere: isCurrent && candidate.Online}
}

func lastOnNetwork(asleep sleeper, candidateID string, cards []store.DeviceCard) (seenAt time.Time, isCurrent bool) {
	var newest time.Time
	for _, card := range cards {
		newest = later(newest, card.LastSeenAt)
		if len(sharedNetworks(asleep.cards, []nodelink.WakeNetwork{networkOf(card)})) > 0 {
			seenAt = later(seenAt, card.LastSeenAt)
		}
	}
	own, isKnown := asleep.places[asleep.deviceID]
	theirs, isCandidateKnown := asleep.places[candidateID]
	hasMoved := isKnown && isCandidateKnown && own.PlaceID != theirs.PlaceID
	return seenAt, !seenAt.IsZero() && seenAt.Equal(newest) && !hasMoved
}

func samePlace(asleep sleeper, candidateID string, cards []store.DeviceCard) (place store.DevicePlace, isSame bool) {
	own, isKnown := asleep.places[asleep.deviceID]
	theirs, isCandidateKnown := asleep.places[candidateID]
	hasOtherRouter := slices.ContainsFunc(cards, func(card store.DeviceCard) bool {
		return hasAnotherRouter(asleep.cards, networkOf(card))
	})
	return theirs, isKnown && isCandidateKnown && own.PlaceID == theirs.PlaceID && !hasOtherRouter
}

func networkOf(card store.DeviceCard) nodelink.WakeNetwork {
	return nodelink.WakeNetwork{Prefix: card.Network, Router: card.RouterMacAddress.String()}
}

func later(first, second time.Time) time.Time {
	if second.After(first) {
		return second
	}
	return first
}
