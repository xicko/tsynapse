package devices

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	foundByComputer = "computer"

	mostReportedCards = 32
	mostKeptCards     = 8
	mostWokenCards    = 4
	longestCardName   = 100
	cardMemory        = 90 * 24 * time.Hour
	macAddressLength  = 6
)

type NetworkCard struct {
	MACAddress string    `json:"macAddress"`
	Name       string    `json:"name,omitempty" doc:"What the system calls the card"`
	Medium     string    `json:"medium" enum:"wired,wireless,unknown"`
	Source     string    `json:"source" enum:"computer,neighbour" doc:"Who found it: the computer itself, or another one on its network"`
	LastSeenAt time.Time `json:"lastSeenAt"`
}

func (s *Service) cardsHandler(nodeID string) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var report nodelink.WakeCards
		if err := json.Unmarshal(body, &report); err != nil || len(report.Cards) > mostReportedCards {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "the report of the network cards is not valid")
		}
		err := s.reportCards(ctx, nodeID, report.Cards)
		if errors.Is(err, core.ErrNotFound) {
			return nil, nodelink.Errorf(nodelink.CodeNotFound, "this device is not known yet")
		}
		return struct{}{}, err
	}
}

func (s *Service) reportCards(ctx context.Context, deviceID string, reported []nodelink.WakeCard) error {
	now := s.dependencies.Now()
	changed := false
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		locked, err := queries.LockDevice(ctx, deviceID)
		if err != nil {
			return fmt.Errorf("lock a device: %w", err)
		}
		if locked == 0 {
			return core.ErrNotFound
		}
		before, err := queries.ListCards(ctx, deviceID)
		if err != nil {
			return fmt.Errorf("read the network cards: %w", err)
		}
		for _, found := range usableCards(reported) {
			found.DeviceID, found.LastSeenAt = deviceID, now
			if err := queries.StoreCard(ctx, store.StoreCardParams(found)); err != nil {
				return fmt.Errorf("store a network card: %w", err)
			}
		}
		forgotten := store.ForgetCardsParams{DeviceID: deviceID, ForgottenAt: now.Add(-cardMemory), Kept: mostKeptCards}
		if err := queries.ForgetCards(ctx, forgotten); err != nil {
			return fmt.Errorf("forget old network cards: %w", err)
		}
		after, err := queries.ListCards(ctx, deviceID)
		if err != nil {
			return fmt.Errorf("read the stored network cards: %w", err)
		}
		changed = !slices.EqualFunc(before, after, sameCard)
		return nil
	})
	if err != nil {
		return fmt.Errorf("report network cards: %w", err)
	}
	if changed {
		s.publishUpdate(deviceID)
	}
	return nil
}

func usableCards(reported []nodelink.WakeCard) []store.DeviceCard {
	var cards []store.DeviceCard
	for _, found := range reported {
		address, err := net.ParseMAC(found.MACAddress)
		if err != nil || !isBurnedIn(address) || !found.Address.IsValid() || !found.Address.Addr().Is4() {
			continue
		}
		card := store.DeviceCard{
			MacAddress: address,
			Source:     foundByComputer,
			Name:       plainName(found.Name),
			Medium:     string(nodelink.MediumUnknown),
			Network:    found.Address.Masked(),
			Address:    found.Address.Addr(),
		}
		if found.Medium == nodelink.MediumWired || found.Medium == nodelink.MediumWireless {
			card.Medium = string(found.Medium)
		}
		if router, err := net.ParseMAC(found.Router); err == nil && len(router) == macAddressLength {
			card.RouterMacAddress = router
		}
		cards = append(cards, card)
	}
	return cards
}

func isBurnedIn(address net.HardwareAddr) bool {
	const group, chosenLocally = 1, 2
	return len(address) == macAddressLength &&
		address[0]&(group|chosenLocally) == 0 &&
		slices.ContainsFunc(address, func(part byte) bool { return part != 0 })
}

func plainName(name string) string {
	printable := strings.Map(func(letter rune) rune {
		if !unicode.IsPrint(letter) {
			return -1
		}
		return letter
	}, strings.ToValidUTF8(name, ""))
	letters := []rune(strings.TrimSpace(printable))
	return string(letters[:min(len(letters), longestCardName)])
}

func sameCard(first, second store.DeviceCard) bool {
	return slices.Equal(first.MacAddress, second.MacAddress) &&
		first.Source == second.Source &&
		first.Name == second.Name &&
		first.Medium == second.Medium
}

func (s *Service) wakeAddresses(ctx context.Context, row store.GetDeviceRow) ([]string, error) {
	if typed := row.MacAddress.String(); typed != "" {
		return []string{typed}, nil
	}
	cards, err := s.queries.ListCards(ctx, row.Device.ID)
	if err != nil {
		return nil, fmt.Errorf("read the network cards: %w", err)
	}
	var addresses []string
	for _, found := range cards[:min(len(cards), mostWokenCards)] {
		addresses = append(addresses, found.MacAddress.String())
	}
	return addresses, nil
}

func toCards(rows []store.DeviceCard) []NetworkCard {
	var cards []NetworkCard
	for _, row := range rows {
		cards = append(cards, NetworkCard{
			MACAddress: row.MacAddress.String(),
			Name:       row.Name,
			Medium:     row.Medium,
			Source:     row.Source,
			LastSeenAt: row.LastSeenAt,
		})
	}
	return cards
}
