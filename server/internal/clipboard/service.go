package clipboard

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/clipboard/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	keptFor          = 24 * time.Hour
	sensitiveKeptFor = 10 * time.Minute
	echo             = core.CopyArrivesWithin + time.Minute
	cleanInterval    = time.Minute

	offProblem  = "clipboard-off"
	heldProblem = "clip-held"
	noClip      = "no-clip"
)

var (
	errOff    = core.Problem(http.StatusConflict, offProblem, "The shared clipboard is off. Turn it on in the app, under Copied.")
	errNoClip = core.Problem(http.StatusNotFound, noClip, "Nothing was copied in the last day.")
)

type Service struct {
	shelf    *shelf
	pins     *store.Queries
	events   events.Publisher
	settings core.Settings
	devices  core.Devices
	push     core.Push
	logger   *slog.Logger
	now      func() time.Time
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		shelf:    newShelf(),
		pins:     store.New(dependencies.Database),
		events:   dependencies.Events,
		settings: dependencies.Settings,
		devices:  dependencies.Devices,
		push:     dependencies.Push,
		logger:   dependencies.Logger,
		now:      dependencies.Now,
	}
}

func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(cleanInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			s.clean(ctx)
		}
	}
}

func (s *Service) clean(ctx context.Context) {
	if s.shelf.expire(s.now()) {
		s.tell()
	}
	if _, err := s.isShared(ctx); err != nil && ctx.Err() == nil {
		s.logger.Warn("look whether the clipboard is still shared", "error", err)
	}
}

func (s *Service) ForgetUnpinned() {
	if s.shelf.emptyAll() {
		s.tell()
	}
}

func (s *Service) tell() {
	s.events.Publish(events.ClipboardUpdated, nil)
}

func (s *Service) isShared(ctx context.Context) (bool, error) {
	current, err := s.settings.Current(ctx)
	if err != nil {
		return false, fmt.Errorf("look whether the clipboard is shared: %w", err)
	}
	if !current.ClipboardShared {
		s.ForgetUnpinned()
	}
	return current.ClipboardShared, nil
}

func (s *Service) share(ctx context.Context, caller identity.Caller, text, key string, sensitive bool) (clip, error) {
	emptied := s.shelf.timesEmptied()
	shared, err := s.isShared(ctx)
	if err != nil {
		return clip{}, err
	}
	if !shared {
		return clip{}, errOff
	}
	if kind := secrecy.Guess(text); !sensitive && kind != secrecy.Nothing {
		return clip{}, errSecret(kind, "body.text", "This looks like "+nameOf(kind)+". It was not kept. Send it as sensitive to share it anyway.")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return clip{}, fmt.Errorf("name what was copied: %w", err)
	}
	now := s.now()
	added := clip{
		id: id, deviceID: caller.DeviceID, deviceName: core.CallerName(ctx, s.devices, caller),
		text: text, key: key, sensitive: sensitive, copiedAt: now, expiresAt: now.Add(keptFor),
	}
	if sensitive {
		added.expiresAt = now.Add(sensitiveKeptFor)
	}
	kept, isNew, err := s.shelf.put(caller.Login, added, echo, emptied)
	if err != nil {
		return clip{}, err
	}
	if isNew {
		s.tell()
		if !sensitive {
			s.tellPhones(ctx, caller)
		}
	}
	return kept, nil
}

func (s *Service) tellPhones(ctx context.Context, caller identity.Caller) {
	devices, err := s.devices.List(ctx)
	if err != nil {
		s.logger.Warn("look for the phones that take what is copied", "error", err)
		return
	}
	for _, device := range devices {
		if device.ReceivesCopies && device.OwnerLogin == caller.Login && device.ID != caller.DeviceID {
			s.push.Nudge(device.ID, core.NudgeClipboard)
		}
	}
}

func errSecret(kind secrecy.Kind, location, detail string) error {
	return &huma.ErrorModel{
		Type:   core.ProblemType(heldProblem),
		Status: http.StatusUnprocessableEntity,
		Title:  http.StatusText(http.StatusUnprocessableEntity),
		Detail: detail,
		Errors: []*huma.ErrorDetail{{Location: location, Message: string(kind)}},
	}
}

func nameOf(kind secrecy.Kind) string {
	switch kind {
	case secrecy.Code:
		return "a one-time code"
	case secrecy.Key:
		return "a key"
	default:
		return "a password"
	}
}
