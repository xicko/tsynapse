package clipboard

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/clipboard/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/picture"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	keptFor          = 24 * time.Hour
	sensitiveKeptFor = 10 * time.Minute
	echo             = time.Minute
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
	door     picture.Door
	drawing  sync.Mutex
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
		door:     picture.NewDoor(),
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
	if _, err := s.allowed(ctx); err != nil && ctx.Err() == nil {
		s.logger.Warn("look whether the clipboard is still shared", "error", err)
	}
}

func (s *Service) ForgetUnpinned() {
	if s.shelf.emptyAll() {
		s.tell()
	}
}

func (s *Service) ForgetPictures() {
	if s.shelf.forgetPictures() {
		s.tell()
	}
}

func (s *Service) tell() {
	s.events.Publish(events.ClipboardUpdated, nil)
}

type allowance struct {
	isShared, withPictures, byThemselves bool
}

func (a allowance) texts() error {
	if !a.isShared {
		return errOff
	}
	return nil
}

func (a allowance) pictures() error {
	if a.isShared && !a.withPictures {
		return errPicturesOff
	}
	return a.texts()
}

func (s *Service) allowed(ctx context.Context) (allowance, error) {
	current, err := s.settings.Current(ctx)
	if err != nil {
		return allowance{}, fmt.Errorf("look whether the clipboard is shared: %w", err)
	}
	switch {
	case !current.ClipboardShared:
		s.ForgetUnpinned()
	case !current.ClipboardPictures:
		s.ForgetPictures()
	}
	return allowance{
		isShared:     current.ClipboardShared,
		withPictures: current.ClipboardPictures,
		byThemselves: current.ClipboardPictures && current.ClipboardPicturesByThemselves,
	}, nil
}

func (s *Service) share(ctx context.Context, caller identity.Caller, text, key string, sensitive bool) (clip, error) {
	emptied := s.shelf.timesEmptied()
	allowed, err := s.allowed(ctx)
	if err != nil {
		return clip{}, err
	}
	if err := allowed.texts(); err != nil {
		return clip{}, err
	}
	if kind := secrecy.Guess(text); !sensitive && kind != secrecy.Nothing {
		return clip{}, errSecret(kind, "body.text", "This looks like "+nameOf(kind)+". It was not kept. Send it as sensitive to share it anyway.")
	}
	lifetime := keptFor
	if sensitive {
		lifetime = sensitiveKeptFor
	}
	kept, isNew, err := s.add(ctx, caller, clip{text: text, key: key, sensitive: sensitive}, lifetime, emptied)
	if isNew && !sensitive {
		s.tellPhones(ctx, caller)
	}
	return kept, err
}

func (s *Service) add(ctx context.Context, caller identity.Caller, added clip, lifetime time.Duration, emptied emptied) (kept clip, isNew bool, err error) {
	added.id, err = uuid.NewV7()
	if err != nil {
		return clip{}, false, fmt.Errorf("name what was copied: %w", err)
	}
	added.deviceID, added.deviceName = caller.DeviceID, core.CallerName(ctx, s.devices, caller)
	added.copiedAt = s.now()
	added.expiresAt = added.copiedAt.Add(lifetime)
	kept, isNew, err = s.shelf.put(caller.Login, added, echo, emptied)
	if isNew {
		s.tell()
	}
	return kept, isNew, err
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
