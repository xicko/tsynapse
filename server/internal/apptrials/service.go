package apptrials

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/apptrials/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	giveAction = "app.give"
	pushKey    = "app-trial"
	usefulFor  = 24 * time.Hour
)

var errOtherApp = huma.NewError(http.StatusConflict, "the hub has another version of the app by now")

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	apps         core.AndroidApps
	marked       core.MarkedPhones
	carried      core.CarriedPhone
	deciding     sync.Mutex
}

func New(dependencies core.Dependencies, apps core.AndroidApps, marked core.MarkedPhones, carried core.CarriedPhone) *Service {
	return &Service{dependencies: dependencies, queries: store.New(dependencies.Database), apps: apps, marked: marked, carried: carried}
}

func (s *Service) Run(context.Context) error { return nil }

func (s *Service) report(ctx context.Context, input *ReportRunInput) (*core.Output[AppTurn], error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	s.deciding.Lock()
	defer s.deciding.Unlock()
	said := input.Body
	run, err := s.queries.StoreRun(ctx, store.StoreRunParams{
		DeviceID: input.DeviceID, VersionCode: said.VersionCode, Follows: said.Follows, KnowsEnds: said.KnowsEnds,
		OnScreenSeconds: said.OnScreenSeconds, QuietSeconds: said.QuietSeconds, BadEnds: said.BadEnds, ReportedAt: s.dependencies.Now(),
	})
	if err != nil {
		return nil, fmt.Errorf("store how the app of a phone runs: %w", err)
	}
	if err := s.hear(ctx, run.DeviceID); err != nil {
		return nil, err
	}
	defer s.dependencies.Events.Publish(events.AppTrialUpdated, nil)
	version, code := s.apps.AndroidApp()
	turn := AppTurn{Goes: said.Next == nil, State: noTrial}
	if code == run.VersionCode && run.KnowsEnds {
		if turn.State, err = s.judge(ctx, run, version); err != nil {
			return nil, err
		}
	}
	if said.Next != nil && said.Next.VersionCode == code {
		if turn, err = s.turnFor(ctx, run, NextApp{VersionCode: code, Ready: said.Next.Ready}, version); err != nil {
			return nil, err
		}
	}
	return &core.Output[AppTurn]{Body: turn}, s.warn(ctx, code, version)
}

func (s *Service) hear(ctx context.Context, deviceID string) error {
	if err := s.queries.HearPhone(ctx, &deviceID); err != nil {
		return fmt.Errorf("store that the phone that tries the app was heard: %w", err)
	}
	begun, err := s.queries.BeginAgain(ctx, store.BeginAgainParams{DeviceID: &deviceID, BeganAt: s.dependencies.Now()})
	if err != nil {
		return fmt.Errorf("begin a trial of the app again: %w", err)
	}
	if begun > 0 {
		s.dependencies.Push.Withdraw(pushKey)
	}
	return nil
}

func (s *Service) judge(ctx context.Context, run store.AppRun, version string) (string, error) {
	current, err := s.trialOf(ctx, run.VersionCode)
	if err != nil {
		return noTrial, err
	}
	verdict := verdictOn(run, current.State)
	if current.DeviceID == nil || verdict != current.State {
		if err := s.giveTurn(ctx, store.GiveTurnParams{VersionCode: run.VersionCode, DeviceID: &run.DeviceID, TurnAt: &run.ReportedAt, Heard: true}); err != nil {
			return noTrial, err
		}
	}
	if verdict == current.State {
		return verdict, nil
	}
	isUntold := verdict == failed && len(current.waitingFor(run.DeviceID)) > 0
	if err := s.queries.DecideTrial(ctx, store.DecideTrialParams{VersionCode: run.VersionCode, State: verdict, Untold: isUntold}); err != nil {
		return noTrial, fmt.Errorf("store how a trial of the app ended: %w", err)
	}
	if current.State == silent {
		s.dependencies.Push.Withdraw(pushKey)
	}
	s.dependencies.Logger.Info("a phone has tried the new app", "device", run.DeviceID, "version", version, "result", verdict, "seconds_on_screen", run.OnScreenSeconds, "bad_ends", run.BadEnds)
	return verdict, nil
}

func (s *Service) warn(ctx context.Context, code int64, version string) error {
	current, err := s.readTrial(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !current.Untold || current.DeviceID == nil {
		return nil
	}
	waiting := current.waitingFor(*current.DeviceID)
	if len(waiting) == 0 {
		return nil
	}
	tell := s.tellFailure
	if current.State == silent {
		tell = s.tellSilence
	}
	if err := tell(ctx, *current.DeviceID, version, len(waiting)); err != nil {
		s.dependencies.Logger.Error("a warning about the new app waits for the next report of a phone", "error", err)
		return nil
	}
	if err := s.queries.RememberTold(ctx, code); err != nil {
		return fmt.Errorf("store that the owner knows how the new app does: %w", err)
	}
	return nil
}

func (s *Service) tellFailure(ctx context.Context, deviceID, version string, waiting int) error {
	title := wording.Say("The new app fails on a phone")
	if name := s.nameOf(ctx, deviceID); name != "" {
		title = wording.Say("The new app fails on %s", name)
	}
	return s.tell(ctx, deviceID, title, wording.Counted(waiting,
		wording.Say("Version %s ended %d times there. Your other phone keeps the version it has until a repaired one is on the hub.", version, tooManyEnds),
		wording.Say("Version %s ended %d times there. Your other phones keep the version they have until a repaired one is on the hub.", version, tooManyEnds)))
}

func (s *Service) tellSilence(ctx context.Context, deviceID, version string, waiting int) error {
	title := wording.Say("A phone has not connected since it got the new app")
	if name := s.nameOf(ctx, deviceID); name != "" {
		title = wording.Say("%s has not connected since it got the new app", name)
	}
	return s.tell(ctx, deviceID, title, wording.Counted(waiting,
		wording.Say("Open tsynapse there and see if version %s starts. Until then your other phone keeps the version it has.", version),
		wording.Say("Open tsynapse there and see if version %s starts. Until then your other phones keep the version they have.", version)))
}

func (s *Service) tell(ctx context.Context, deviceID string, title, body wording.Text) error {
	err := s.dependencies.Push.Send(ctx, core.Message{
		Title:      title,
		Body:       body,
		Category:   core.CategoryProblems,
		Key:        pushKey,
		OnlyPushed: true,
		ExpiresAt:  s.dependencies.Now().Add(usefulFor),
		Data:       map[string]string{"deviceId": deviceID},
	})
	if err != nil {
		return fmt.Errorf("tell how the new app does: %w", err)
	}
	return nil
}

func (s *Service) callSilent(ctx context.Context, current trial, version string) error {
	first := *current.DeviceID
	waiting := current.waitingFor(first)
	if err := s.queries.DecideTrial(ctx, store.DecideTrialParams{VersionCode: current.VersionCode, State: silent, Untold: len(waiting) > 0}); err != nil {
		return fmt.Errorf("store that the phone that tries the app is silent: %w", err)
	}
	s.dependencies.Logger.Warn("a phone took the new app and is silent since", "device", first, "version", version, "waiting", len(waiting))
	return nil
}

func (s *Service) turnFor(ctx context.Context, run store.AppRun, next NextApp, version string) (AppTurn, error) {
	code := next.VersionCode
	current, err := s.trialOf(ctx, code)
	if err != nil {
		return AppTurn{}, err
	}
	if current.fellSilent() {
		if err := s.callSilent(ctx, current, version); err != nil {
			return AppTurn{}, err
		}
		current.State = silent
	}
	turn := AppTurn{Goes: current.mayInstall(run), State: current.State}
	if turn.Goes {
		if next.Ready && current.State == trying && canTry(run) {
			return turn, s.takeTurn(ctx, current, run.DeviceID)
		}
		return turn, nil
	}
	first := current.triedBy()
	turn.NeededSeconds = int64(enoughOnScreen / time.Second)
	turn.TriedBy = s.nameOf(ctx, first)
	if tried, isKnown := current.runOf(first); isKnown && tried.VersionCode == code {
		turn.OnScreenSeconds = tried.OnScreenSeconds
	}
	return turn, nil
}

func (s *Service) takeTurn(ctx context.Context, current trial, deviceID string) error {
	turn := store.GiveTurnParams{VersionCode: current.VersionCode, DeviceID: &deviceID, TurnAt: &current.now}
	switch current.holder() {
	case "":
		s.dependencies.Logger.Info("a phone tries the new app first", "device", deviceID, "version_code", current.VersionCode)
	case deviceID:
		turn.TurnAt = current.TurnAt
	default:
		return nil
	}
	return s.giveTurn(ctx, turn)
}

func (s *Service) giveTurn(ctx context.Context, turn store.GiveTurnParams) error {
	if err := s.queries.GiveTurn(ctx, turn); err != nil {
		return fmt.Errorf("store which phone tries the app: %w", err)
	}
	return nil
}

func (s *Service) trialOf(ctx context.Context, code int64) (trial, error) {
	if err := s.queries.BeginTrial(ctx, store.BeginTrialParams{VersionCode: code, BeganAt: s.dependencies.Now()}); err != nil {
		return trial{}, fmt.Errorf("begin a trial of the app: %w", err)
	}
	return s.readTrial(ctx, code)
}

func (s *Service) readTrial(ctx context.Context, code int64) (trial, error) {
	stored, err := s.queries.GetTrial(ctx, code)
	if err != nil {
		return trial{}, fmt.Errorf("read the trial of the app: %w", err)
	}
	now := s.dependencies.Now()
	runs, err := s.queries.ListRunsSince(ctx, now.Add(-seenWithin))
	if err != nil {
		return trial{}, fmt.Errorf("read how the app runs on the phones: %w", err)
	}
	ranks, err := s.ranksOf(ctx, runs)
	if err != nil {
		return trial{}, err
	}
	return trial{AppTrial: stored, runs: runs, rank: func(deviceID string) int { return ranks[deviceID] }, now: now}, nil
}

func (s *Service) ranksOf(ctx context.Context, runs []store.AppRun) (map[string]int, error) {
	carried, err := s.carried.CarriedPhone(ctx)
	if err != nil {
		return nil, err
	}
	ranks := make(map[string]int, len(runs))
	for _, run := range runs {
		isMarked, err := s.marked.IsTestPhone(ctx, run.DeviceID)
		switch {
		case err != nil:
			return nil, err
		case isMarked:
			ranks[run.DeviceID] = rankForTests
		case run.DeviceID == carried:
			ranks[run.DeviceID] = rankOfCarried
		default:
			ranks[run.DeviceID] = rankOfOthers
		}
	}
	return ranks, nil
}

func (s *Service) read(ctx context.Context, _ *core.Empty) (*core.Output[AppTrial], error) {
	version, code := s.apps.AndroidApp()
	shown := AppTrial{State: noTrial, Version: version, VersionCode: code, Waiting: []TrialPhone{}}
	if code == 0 {
		return &core.Output[AppTrial]{Body: shown}, nil
	}
	current, err := s.readTrial(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return &core.Output[AppTrial]{Body: shown}, nil
	}
	if err != nil {
		return nil, err
	}
	if current.fellSilent() {
		current.State = silent
	}
	first := current.triedBy()
	shown.State = current.State
	if name := s.nameOf(ctx, first); name != "" {
		shown.TriedBy = &TrialPhone{DeviceID: first, Name: name}
	}
	for _, deviceID := range current.waitingFor(first) {
		if name := s.nameOf(ctx, deviceID); name != "" {
			shown.Waiting = append(shown.Waiting, TrialPhone{DeviceID: deviceID, Name: name})
		}
	}
	shown.NeededSeconds = int64(enoughOnScreen / time.Second)
	if run, isKnown := current.runOf(first); isKnown && run.VersionCode == code {
		shown.Installed, shown.OnScreenSeconds = true, run.OnScreenSeconds
		if current.State == trying {
			at := run.ReportedAt.Add(enoughQuiet - time.Duration(run.QuietSeconds)*time.Second)
			shown.PassesAt = &at
		}
	}
	return &core.Output[AppTrial]{Body: shown}, nil
}

func (s *Service) give(ctx context.Context, input *GiveAppInput) (*core.Empty, error) {
	outcome := core.Refused
	version, code := s.apps.AndroidApp()
	defer func() {
		if err := s.dependencies.Audit.Record(context.WithoutCancel(ctx), giveAction, cmp.Or(version, pushKey), outcome); err != nil {
			s.dependencies.Logger.Error("record who gave the new app to all phones", "error", err)
		}
	}()
	caller, _ := identity.FromContext(ctx)
	if len(caller.Tags) > 0 || caller.Login == "" {
		return nil, huma.Error403Forbidden("only a person can give a new app to all phones, and this device has no login")
	}
	if code != input.Body.VersionCode {
		return nil, errOtherApp
	}
	s.deciding.Lock()
	defer s.deciding.Unlock()
	outcome = core.Failed
	if _, err := s.trialOf(ctx, code); err != nil {
		return nil, err
	}
	if err := s.queries.DecideTrial(ctx, store.DecideTrialParams{VersionCode: code, State: given}); err != nil {
		return nil, fmt.Errorf("store that all phones get the app: %w", err)
	}
	outcome = core.Succeeded
	s.dependencies.Push.Withdraw(pushKey)
	s.dependencies.Events.Publish(events.AppTrialUpdated, nil)
	return nil, nil
}

func (s *Service) nameOf(ctx context.Context, deviceID string) string {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if err != nil {
		return ""
	}
	return device.DisplayName()
}
