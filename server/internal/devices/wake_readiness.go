package devices

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	wakeReady        = "ready"
	wakeNotReady     = "not-ready"
	wakeReadyUnknown = "unknown"

	mostWakeChecks = 16
)

var (
	checkName       = regexp.MustCompile(`^[a-z][a-z-]{0,39}$`)
	wakeCheckStates = []nodelink.WakeCheckState{
		nodelink.WakeCheckOK, nodelink.WakeCheckMissing, nodelink.WakeCheckLimited, nodelink.WakeCheckUnknown,
	}
)

type WakeReadiness struct {
	State  string      `json:"state" enum:"ready,not-ready,unknown" doc:"not-ready when a check is missing, unknown when a check could not be read"`
	Checks []WakeCheck `json:"checks" nullable:"false" doc:"In the order in which they should be put right"`
	ReadAt time.Time   `json:"readAt"`
}

type WakeCheck struct {
	Name  string `json:"name" doc:"cable, network-access, magic-packet, may-wake, fast-startup, battery or login. A newer node may add others"`
	State string `json:"state" enum:"ok,missing,limited,unknown" doc:"limited when waking works, but not always"`
	Card  string `json:"card,omitempty" doc:"The network card that it is about"`
}

func (s *Service) readinessHandler(nodeID string) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var report nodelink.WakeReadiness
		if err := json.Unmarshal(body, &report); err != nil || len(report.Checks) > mostWakeChecks {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "the report about waking is not valid")
		}
		checks, err := json.Marshal(usableChecks(report.Checks))
		if err != nil {
			return nil, fmt.Errorf("encode the report about waking: %w", err)
		}
		hasChanged, err := s.queries.StoreWakeReadiness(ctx, store.StoreWakeReadinessParams{
			DeviceID: nodeID,
			Checks:   checks,
			ReadAt:   s.dependencies.Now(),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nodelink.Errorf(nodelink.CodeNotFound, "this device is not known yet")
		}
		if err != nil {
			return nil, fmt.Errorf("store whether a device can be woken: %w", err)
		}
		if s.cannotWake.see(nodeID, report.CannotWakeOthers) || hasChanged {
			s.publishUpdate(nodeID)
		}
		return struct{}{}, nil
	}
}

func usableChecks(reported []nodelink.WakeCheck) []WakeCheck {
	checks := []WakeCheck{}
	for _, found := range reported {
		name := string(found.Name)
		isKnown := slices.ContainsFunc(checks, func(check WakeCheck) bool { return check.Name == name })
		if isKnown || !checkName.MatchString(name) {
			continue
		}
		if !slices.Contains(wakeCheckStates, found.State) {
			found.State = nodelink.WakeCheckUnknown
		}
		checks = append(checks, WakeCheck{Name: name, State: string(found.State), Card: shorten.Printable(found.Card, longestName)})
	}
	return checks
}

func (s *Service) readinessByDevice(ctx context.Context) (map[string]WakeReadiness, error) {
	rows, err := s.queries.ListWakeReadiness(ctx)
	if err != nil {
		return nil, fmt.Errorf("list which devices can be woken: %w", err)
	}
	found := make(map[string]WakeReadiness, len(rows))
	for _, row := range rows {
		readiness := WakeReadiness{ReadAt: row.ReadAt}
		if err := json.Unmarshal(row.Checks, &readiness.Checks); err != nil {
			return nil, fmt.Errorf("decode whether a device can be woken: %w", err)
		}
		readiness.State = readinessOf(readiness.Checks)
		found[row.DeviceID] = readiness
	}
	return found, nil
}

func readinessOf(checks []WakeCheck) string {
	has := func(state nodelink.WakeCheckState) bool {
		return slices.ContainsFunc(checks, func(check WakeCheck) bool { return check.State == string(state) })
	}
	switch {
	case has(nodelink.WakeCheckMissing):
		return wakeNotReady
	case len(checks) == 0, has(nodelink.WakeCheckUnknown):
		return wakeReadyUnknown
	default:
		return wakeReady
	}
}

type marked struct {
	mutex sync.Mutex
	ids   map[string]bool
}

func (m *marked) see(deviceID string, isMarked bool) (isNews bool) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if m.ids[deviceID] == isMarked {
		return false
	}
	if m.ids == nil {
		m.ids = map[string]bool{}
	}
	m.ids[deviceID] = isMarked
	return true
}

func (m *marked) has(deviceID string) bool {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.ids[deviceID]
}
