package devices

import (
	"net"
)

type WakeUp string

const (
	wakeUpLikely    WakeUp = "likely"
	wakeUpUnsure    WakeUp = "unsure"
	wakeUpNoCard    WakeUp = "no-card"
	wakeUpNoNode    WakeUp = "no-node"
	wakeUpTurnedOff WakeUp = "turned-off"
)

type WakeHelp struct {
	Chance     WakeUp      `json:"chance" enum:"likely,unsure,no-card,no-node,turned-off" doc:"likely when a computer on its network is connected now, unsure when only computers elsewhere are, no-card when its network card is not known, no-node when no other computer can send the packets now, turned-off when waking is off in the settings"`
	Helpers    []string    `json:"helpers" nullable:"false" doc:"The ids of the computers that would send the packets now. Empty for a caller that may not know where the device is"`
	LastBeside *LastBeside `json:"lastBeside,omitempty" doc:"The computer that was last on the network of the device. Only when none there can send the packets now"`
}

func (s *Service) wakeHelpFor(asleep sleeper, typed net.HardwareAddr, wakes bool) WakeHelp {
	switch {
	case !wakes:
		return WakeHelp{Chance: wakeUpTurnedOff, Helpers: []string{}}
	case len(wakeAddresses(typed.String(), asleep.cards)) == 0:
		return WakeHelp{Chance: wakeUpNoCard, Helpers: []string{}}
	}
	anywhere := s.wakersOf(asleep.deviceID)
	beside := []string{}
	for _, nodeID := range anywhere {
		if _, isBeside := s.networksBeside(asleep, nodeID); isBeside {
			beside = append(beside, nodeID)
		}
	}
	switch {
	case len(beside) > 0:
		return WakeHelp{Chance: wakeUpLikely, Helpers: beside}
	case len(anywhere) > 0:
		return WakeHelp{Chance: wakeUpUnsure, Helpers: anywhere}
	default:
		return WakeHelp{Chance: wakeUpNoNode, Helpers: []string{}}
	}
}
