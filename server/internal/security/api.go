package security

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"maps"
	"math"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/security/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	tag          = "security"
	chooseAction = "security.choose"
	timeLength   = 8
)

var farthest = time.Date(9999, time.January, 1, 0, 0, 0, 0, time.UTC)

type SecurityEvent struct {
	ID            string    `json:"id" format:"uuid"`
	Kind          string    `json:"kind"`
	DeviceID      string    `json:"deviceId" doc:"The device that it is about"`
	DeviceName    string    `json:"deviceName" doc:"Its name at that time"`
	OtherDeviceID string    `json:"otherDeviceId,omitempty" doc:"The device that it came from, or that had the name before"`
	OtherName     string    `json:"otherName,omitempty" doc:"The name of that device at that time. Absent when it had the name before and was no longer in the tailnet"`
	Service       string    `json:"service,omitempty" enum:"ssh,remote,screen,screen-sharing,vnc,remote-desktop,scrcpy" doc:"How somebody logged in or reached the screen"`
	Address       string    `json:"address,omitempty" doc:"Where a login came from, only when it is none of the devices and has a row of its own"`
	Title         string    `json:"title" doc:"For a person to read"`
	Detail        string    `json:"detail" doc:"What it means and what to do"`
	Count         int64     `json:"count" doc:"How often it happened between the first and the last time"`
	FirstAt       time.Time `json:"firstAt"`
	LastAt        time.Time `json:"lastAt"`
}

type SecurityKind struct {
	Kind   string `json:"kind"`
	Label  string `json:"label" doc:"For a person to read"`
	Choice string `json:"choice" enum:"off,list,message" doc:"Whether it is not noted at all, only listed, or also told with a push message"`
}

type SecurityKindList struct {
	Items []SecurityKind `json:"items" nullable:"false"`
}

type SecurityWatcher struct {
	DeviceID     string `json:"deviceId"`
	Logins       bool   `json:"logins" doc:"Whether it notices logins from other computers"`
	FailedLogins bool   `json:"failedLogins" doc:"Whether it notices failed logins. On Linux its account needs to read the system journal, and a Mac keeps none"`
	Screens      bool   `json:"screens" required:"false" doc:"Whether it notices who watches or controls its screen"`
}

type SecurityWatcherList struct {
	Items []SecurityWatcher `json:"items" nullable:"false"`
}

type UpdateSecurityKindInput struct {
	Kind string `path:"kind" maxLength:"64"`
	Body struct {
		Choice string `json:"choice" enum:"off,list,message"`
	}
}

func (s *Service) Register(parent huma.API, _ chi.Router) {
	api := core.ChangedByAPerson(parent, "only a person can change the alerts, and this device has no owner")
	huma.Register(api, core.Operation("list-security-events", http.MethodGet, "/security-events", tag, "List what happened to the devices that matters for their security, the last first", http.StatusOK), s.list)
	huma.Register(api, core.Operation("list-security-kinds", http.MethodGet, "/security-kinds", tag, "List which kinds of security events there are and what was chosen for each", http.StatusOK), s.listKinds)
	huma.Register(api, core.Operation("list-security-watchers", http.MethodGet, "/security-watchers", tag, "List the computers that notice logins since the hub runs, and what each of them can see", http.StatusOK), s.listWatchers)
	huma.Register(api, core.Operation("update-security-kind", http.MethodPatch, "/security-kinds/{kind}", tag, "Choose what becomes of a kind of security event", http.StatusOK), s.choose)
}

func (s *Service) list(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[SecurityEvent]], error) {
	beforeAt, beforeID, err := decodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListEvents(ctx, store.ListEventsParams{BeforeAt: beforeAt, BeforeID: beforeID, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list the security events: %w", err)
	}
	page := core.Page[SecurityEvent]{Items: make([]SecurityEvent, 0, len(rows))}
	for index, row := range rows {
		if index == input.Limit {
			page.NextCursor = cursorAfter(rows[index-1])
			break
		}
		page.Items = append(page.Items, toEvent(row, wording.OfReader(ctx)))
	}
	return &core.Output[core.Page[SecurityEvent]]{Body: page}, nil
}

func toEvent(row store.SecurityEvent, reader wording.Language) SecurityEvent {
	title, detail := say(row)
	address := row.Address
	if address == furtherAddresses {
		address = ""
	}
	return SecurityEvent{
		ID:            row.ID.String(),
		Kind:          row.Kind,
		DeviceID:      row.DeviceID,
		DeviceName:    row.DeviceName,
		OtherDeviceID: row.OtherDeviceID,
		OtherName:     row.OtherName,
		Service:       row.Service,
		Address:       address,
		Title:         title.In(reader),
		Detail:        detail.In(reader),
		Count:         row.Count,
		FirstAt:       row.FirstAt,
		LastAt:        row.LastAt,
	}
}

func cursorAfter(last store.SecurityEvent) string {
	return base64.RawURLEncoding.EncodeToString(append(binary.BigEndian.AppendUint64(nil, uint64(last.LastAt.UnixMicro())), last.ID[:]...))
}

func decodeCursor(cursor string) (time.Time, uuid.UUID, error) {
	if cursor == "" {
		return farthest, uuid.Max, nil
	}
	invalidCursor := huma.Error400BadRequest("the cursor is not valid")
	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(decoded) != timeLength+len(uuid.UUID{}) {
		return time.Time{}, uuid.Nil, invalidCursor
	}
	micros := binary.BigEndian.Uint64(decoded)
	if micros > math.MaxInt64 {
		return time.Time{}, uuid.Nil, invalidCursor
	}
	at := time.UnixMicro(int64(micros))
	if at.After(farthest) {
		return time.Time{}, uuid.Nil, invalidCursor
	}
	return at, uuid.UUID(decoded[timeLength:]), nil
}

func (s *Service) listKinds(ctx context.Context, _ *core.Empty) (*core.Output[SecurityKindList], error) {
	choices, err := s.choices(ctx)
	if err != nil {
		return nil, err
	}
	listed := SecurityKindList{Items: make([]SecurityKind, 0, len(kinds))}
	for _, known := range kinds {
		listed.Items = append(listed.Items, SecurityKind{Kind: string(known.id), Label: known.label.In(wording.OfReader(ctx)), Choice: choices[known.id]})
	}
	return &core.Output[SecurityKindList]{Body: listed}, nil
}

func (s *Service) listWatchers(context.Context, *core.Empty) (*core.Output[SecurityWatcherList], error) {
	s.seeing.Lock()
	defer s.seeing.Unlock()
	listed := SecurityWatcherList{Items: make([]SecurityWatcher, 0, len(s.sights))}
	for _, deviceID := range slices.Sorted(maps.Keys(s.sights)) {
		sees := s.sights[deviceID]
		watcher := SecurityWatcher{DeviceID: deviceID, Logins: sees.Logins, FailedLogins: sees.FailedLogins}
		if s.screens != nil {
			watcher.Screens, _ = s.screens.Sees(deviceID)
		}
		listed.Items = append(listed.Items, watcher)
	}
	return &core.Output[SecurityWatcherList]{Body: listed}, nil
}

func (s *Service) choose(ctx context.Context, input *UpdateSecurityKindInput) (*core.Output[SecurityKind], error) {
	known, isKnown := find(input.Kind)
	if !isKnown {
		return nil, huma.Error404NotFound("the hub does not note this kind of security event, or always notes it")
	}
	choice := input.Body.Choice
	if err := s.keepChoice(ctx, known.id, choice); err != nil {
		return nil, err
	}
	if err := s.dependencies.Audit.Record(ctx, chooseAction, input.Kind+" "+choice, core.Succeeded); err != nil {
		s.dependencies.Logger.Error("record what was chosen for security events", "error", err)
	}
	s.publish()
	return &core.Output[SecurityKind]{Body: SecurityKind{Kind: input.Kind, Label: known.label.In(wording.OfReader(ctx)), Choice: choice}}, nil
}

func (s *Service) keepChoice(ctx context.Context, kind core.SecurityKind, choice string) error {
	ctx, cancel := context.WithTimeout(ctx, noteTimeout)
	defer cancel()
	if err := s.waitForTurn(ctx); err != nil {
		return err
	}
	defer s.changing.Release(1)
	choices, err := s.choices(ctx)
	if err != nil {
		return err
	}
	lowered := loweredBy(choices[kind], choice)
	return pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.StoreChoice(ctx, store.StoreChoiceParams{Kind: string(kind), Choice: choice, ChosenAt: s.dependencies.Now()}); err != nil {
			return fmt.Errorf("choose what becomes of a security event: %w", err)
		}
		if choice != withMessage {
			if err := queries.ForgetOwed(ctx, string(kind)); err != nil {
				return fmt.Errorf("tell nothing more about a kind of security event: %w", err)
			}
		}
		if lowered == "" {
			return nil
		}
		caller, _ := identity.FromContext(ctx)
		return s.store(ctx, queries, core.SecurityEvent{Kind: lowered, DeviceID: caller.DeviceID, TurnedOff: kind}, false)
	})
}

func loweredBy(before, choice string) core.SecurityKind {
	switch {
	case choice == off && before != off:
		return core.KindTurnedOff
	case choice == inList && before == withMessage:
		return core.KindMuted
	default:
		return ""
	}
}
