package devicetools

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/dustin/go-humanize"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	sendTitle  = "Send a file"
	sendAction = "agent.device.send"

	errOwnComputer = core.AgentRefusalError("You run on this device. The file is there already, so tell the owner where it is.")
)

func takesFiles(device core.Device, computers []string) bool {
	return device.ReceivesFiles || slices.Contains(computers, device.ID)
}

func (s *Service) send(ctx context.Context, asked core.DeviceAsk, wanted nodelink.DeviceSendAsk) (core.DeviceAnswer, error) {
	device, err := s.named(ctx, wanted.Device)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	if device.ID == asked.NodeID {
		return core.DeviceAnswer{}, errOwnComputer
	}
	name := core.ShortName(device.Name)
	computers, err := s.computers.UsedFor(ctx, nodelink.CapabilityFiles)
	if err != nil {
		return core.DeviceAnswer{}, fmt.Errorf("find out who takes files for an agent: %w", err)
	}
	if !takesFiles(device, computers) {
		return core.DeviceAnswer{}, core.AgentRefusalError(name + " takes no files. The owner can turn on receiving files on it.")
	}
	question := nodelink.AgentCrewQuestion{Title: sendTitle, Text: strings.Join(append(contentOf(wanted), "device: "+titled(device)), "\n")}
	if !mayGoOn(device, asked, question) {
		return core.DeviceAnswer{Question: &question}, nil
	}
	if err := s.audit.Record(ctx, sendAction, device.ID, core.Succeeded); err != nil {
		s.logger.Error("record a file of an agent", "device", device.ID, "error", err)
	}
	return core.DeviceAnswer{Recipient: &nodelink.AgentRecipient{ID: device.ID, Name: name, Connected: device.Online}}, nil
}

func contentOf(wanted nodelink.DeviceSendAsk) []string {
	size := humanize.BigBytes(big.NewInt(wanted.SizeBytes))
	switch wanted.Files {
	case 0:
		return []string{"file: " + plain(wanted.Path), "size: " + size}
	case 1:
		return []string{"folder: " + plain(wanted.Path) + " with 1 file", "size: " + size}
	default:
		return []string{fmt.Sprintf("folder: %s with %d files", plain(wanted.Path), wanted.Files), "size: " + size}
	}
}

func plain(text string) string {
	if strings.TrimSpace(text) != text || strings.ContainsFunc(text, func(letter rune) bool { return !unicode.IsPrint(letter) }) {
		return strconv.Quote(text)
	}
	return text
}
