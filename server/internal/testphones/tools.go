package testphones

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/testphones/store"
)

const (
	longestText = 1000
	longestPath = 4096
	usualLines  = 100
	mostLines   = 500
	longestLog  = 24_000

	longPress     = 1000
	usualSwipe    = 300
	shortestSwipe = 50
	longestSwipe  = 5000

	touchTap   = "tap"
	touchSwipe = "swipe"
	touchKey   = "key"
	touchText  = "text"
	enterKey   = "ENTER"
)

const (
	errUnknownTool  = core.AgentRefusalError("The hub does not know this tool. It may run an older version of tsynapse.")
	errBadArguments = core.AgentRefusalError("The hub cannot read what you asked for.")
	errBadApp       = core.AgentRefusalError("Name the app by its package, such as com.example.app.")
	errNoFile       = core.AgentRefusalError("Name the APK by its path on your computer.")
	errLongPath     = core.AgentRefusalError("This path is too long.")
	errNoText       = core.AgentRefusalError("Say what to type, up to 1,000 characters.")
	errNotASCII     = core.AgentRefusalError("Only letters, digits and signs of ASCII can be typed on a phone, such as a to z, 0 to 9 and punctuation.")
	errUnknownKey   = core.AgentRefusalError("This key is not known. There are back, home, recents, menu, enter, delete, tab, escape, up, down, left and right.")
	errNoDirection  = core.AgentRefusalError("Name a direction, up, down, left or right, or all of x, y, to_x and to_y.")
)

var (
	packageName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)

	keys = map[string]string{
		"back": "BACK", "home": "HOME", "recents": "APP_SWITCH", "menu": "MENU", "enter": enterKey, "delete": "DEL", "tab": "TAB", "escape": "ESCAPE",
		"up": "DPAD_UP", "down": "DPAD_DOWN", "left": "DPAD_LEFT", "right": "DPAD_RIGHT",
	}
)

type hold struct {
	sessionID uuid.UUID
	deviceID  string
	name      string
	hands     core.PhoneHands
	grip      *grip
}

type tool struct {
	action string
	use    func(s *Service, ctx context.Context, held hold, arguments json.RawMessage) (core.PhoneAnswer, error)
}

var tools = map[string]tool{
	nodelink.PhoneLook:    {"look", asked((*Service).look)},
	nodelink.PhoneInstall: {"install", asked((*Service).install)},
	nodelink.PhoneOpen:    {"open", asked((*Service).open)},
	nodelink.PhoneTap:     {"tap", asked((*Service).tap)},
	nodelink.PhoneType:    {"type", asked((*Service).typeText)},
	nodelink.PhoneSwipe:   {"swipe", asked((*Service).swipe)},
	nodelink.PhonePress:   {"press", asked((*Service).press)},
	nodelink.PhonePick:    {"pick", asked((*Service).pick)},
	nodelink.PhonePermit:  {"permit", asked((*Service).permit)},
	nodelink.PhoneLog:     {"log", asked((*Service).readLog)},
}

func asked[Asked any](use func(s *Service, ctx context.Context, held hold, wanted Asked) (core.PhoneAnswer, error)) func(*Service, context.Context, hold, json.RawMessage) (core.PhoneAnswer, error) {
	return func(s *Service, ctx context.Context, held hold, arguments json.RawMessage) (core.PhoneAnswer, error) {
		wanted, err := read[Asked](arguments)
		if err != nil {
			return core.PhoneAnswer{}, err
		}
		return use(s, ctx, held, wanted)
	}
}

func read[Asked any](arguments json.RawMessage) (wanted Asked, err error) {
	if len(arguments) > 0 && json.Unmarshal(arguments, &wanted) != nil {
		return wanted, errBadArguments
	}
	return wanted, nil
}

func (s *Service) Use(ctx context.Context, ask core.PhoneAsk) (core.PhoneAnswer, error) {
	user, err := s.users.PhoneUser(ctx, ask.SessionID)
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	answer, err := s.use(ctx, user, ask)
	return answer, core.ToldToAgent(err)
}

func (s *Service) use(ctx context.Context, user core.PhoneUser, ask core.PhoneAsk) (core.PhoneAnswer, error) {
	switch ask.Tool {
	case nodelink.PhoneList:
		return s.listFor(ctx, user)
	case nodelink.PhoneTake:
		wanted, err := read[nodelink.PhoneTakeAsk](ask.Arguments)
		if err != nil {
			return core.PhoneAnswer{}, err
		}
		return s.take(ctx, user, wanted)
	case nodelink.PhoneGiveBack:
		return s.giveBack(ctx, user)
	}
	wanted, isKnown := tools[ask.Tool]
	if !isKnown {
		return core.PhoneAnswer{}, errUnknownTool
	}
	use, err := s.useOf(ctx, user.SessionID)
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	return s.act(ctx, use, wanted.action, func(ctx context.Context, held hold) (core.PhoneAnswer, error) {
		return wanted.use(s, ctx, held, ask.Arguments)
	})
}

func (s *Service) act(ctx context.Context, use store.TestPhoneUse, action string, do func(ctx context.Context, held hold) (core.PhoneAnswer, error)) (core.PhoneAnswer, error) {
	held := hold{sessionID: use.SessionID, deviceID: use.DeviceID, name: s.nameOfUse(ctx, use), hands: s.hands, grip: s.grips.of(use.ID)}
	if use.IsSimulated {
		held.hands = s.users.SimulatedPhone(use.SessionID, use.ID)
	}
	holding, letGo, err := held.grip.hold(ctx)
	if errors.Is(err, errNoPhone) {
		return core.PhoneAnswer{}, s.whyNone(ctx, use.SessionID)
	}
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	defer letGo()
	if err := s.noteUse(ctx, use); err != nil {
		return core.PhoneAnswer{}, err
	}
	answer, err := do(holding, held)
	s.recordUse(ctx, action, use, outcomeOf(err))
	if gone := s.noteUse(context.WithoutCancel(ctx), use); gone != nil {
		return core.PhoneAnswer{}, gone
	}
	return answer, err
}

func (s *Service) noteUse(ctx context.Context, use store.TestPhoneUse) error {
	noted, err := s.queries.NoteUse(ctx, store.NoteUseParams{ID: use.ID, Now: s.dependencies.Now()})
	if err != nil {
		return err
	}
	if noted == 0 {
		s.grips.loosen(use.ID)
		return s.whyNone(ctx, use.SessionID)
	}
	return nil
}

func (s *Service) listFor(ctx context.Context, user core.PhoneUser) (core.PhoneAnswer, error) {
	if err := s.tidy(ctx); err != nil {
		return core.PhoneAnswer{}, err
	}
	phones, err := s.candidates(ctx)
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	if len(phones) == 0 && !user.Simulates {
		return core.PhoneAnswer{}, errNoneMarked
	}
	text := "Phones for tests:\n" + s.describeAll(ctx, phones)
	if user.Simulates {
		text = strings.TrimSuffix(text, "\n") + "\n- " + nodelink.SimulatedPhone + ": yours at once. " + aboutSimulated
	}
	use, err := s.queries.FindUseOfSession(ctx, user.SessionID)
	if err == nil {
		text += "\nYou hold " + s.nameOfUse(ctx, use) + "."
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return core.PhoneAnswer{}, fmt.Errorf("find the phone of a session: %w", err)
	}
	return core.PhoneAnswer{Text: text}, nil
}

func (s *Service) take(ctx context.Context, user core.PhoneUser, wanted nodelink.PhoneTakeAsk) (core.PhoneAnswer, error) {
	if err := s.mayTake(ctx, user); err != nil {
		return core.PhoneAnswer{}, err
	}
	use, err := s.queries.FindUseOfSession(ctx, user.SessionID)
	isNew := errors.Is(err, pgx.ErrNoRows)
	if isNew {
		use, err = s.waitForPhone(ctx, user, wanted)
	}
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	if !isNew && wanted.Phone != "" && !s.isPhoneOf(ctx, use, wanted.Phone) {
		return core.PhoneAnswer{}, core.AgentRefusalError("You hold " + s.nameOfUse(ctx, use) + " already. Give it back before you take another one.")
	}
	if use.IsSimulated && isNew {
		s.recordUse(ctx, "take", use, core.Succeeded)
		return core.PhoneAnswer{Text: "You hold the simulated phone now. Put your build on it with install_app, which starts it. Give it back with give_back_phone when you are done. After 10 minutes without use it ends. " + aboutSimulated}, nil
	}
	answer, err := s.act(ctx, use, "take", func(ctx context.Context, held hold) (core.PhoneAnswer, error) {
		if err := held.hands.WakeForAgent(ctx, held.deviceID); err != nil {
			return core.PhoneAnswer{}, err
		}
		return s.show(ctx, held, 0)
	})
	if err != nil && isNew {
		return answer, errors.Join(err, s.end(context.WithoutCancel(ctx), use, endedByAgent))
	}
	if err != nil {
		return answer, err
	}
	answer.Text = "You hold " + s.nameOfUse(ctx, use) + " now. Give it back with give_back_phone when you are done. After 10 minutes without use it is free for others. " + answer.Text
	return answer, nil
}

func (s *Service) giveBack(ctx context.Context, user core.PhoneUser) (core.PhoneAnswer, error) {
	use, err := s.useOf(ctx, user.SessionID)
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	err = s.end(ctx, use, endedByAgent)
	s.recordUse(ctx, "give_back", use, outcomeOf(err))
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	return core.PhoneAnswer{Text: "You gave " + s.nameOfUse(ctx, use) + " back."}, nil
}

func (s *Service) show(ctx context.Context, held hold, after time.Duration) (core.PhoneAnswer, error) {
	select {
	case <-time.After(after):
	case <-ctx.Done():
		return core.PhoneAnswer{}, ctx.Err()
	}
	look, err := held.hands.LookForAgent(ctx, held.deviceID)
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	seen := &view{ADBLook: look}
	held.grip.last = seen
	return core.PhoneAnswer{Text: seen.words(held.name), Shown: seen.shown(), Picture: look.Picture}, nil
}

func (s *Service) look(ctx context.Context, held hold, _ struct{}) (core.PhoneAnswer, error) {
	if err := held.hands.WakeForAgent(ctx, held.deviceID); err != nil {
		return core.PhoneAnswer{}, err
	}
	return s.show(ctx, held, 0)
}

func (s *Service) open(ctx context.Context, held hold, wanted nodelink.PhoneOpenAsk) (core.PhoneAnswer, error) {
	if !packageName.MatchString(wanted.App) || len(wanted.App) > 255 {
		return core.PhoneAnswer{}, errBadApp
	}
	if err := held.hands.OpenForAgent(ctx, held.deviceID, wanted.App); err != nil {
		return core.PhoneAnswer{}, err
	}
	return s.show(ctx, held, s.pace.afterOpen)
}

func (s *Service) install(ctx context.Context, held hold, wanted nodelink.PhoneInstallAsk) (core.PhoneAnswer, error) {
	if strings.TrimSpace(wanted.File) == "" || len(wanted.File) > longestPath {
		return core.PhoneAnswer{}, errNoFile
	}
	open := func(ctx context.Context) (core.PhoneBuild, error) {
		return s.users.OpenBuild(ctx, held.sessionID, wanted.File)
	}
	note, err := held.hands.InstallForAgent(ctx, held.deviceID, core.PhoneFile{Path: wanted.File, Open: open})
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	return core.PhoneAnswer{Text: strings.TrimSpace("The build is on " + held.name + " now. Open it with open_app. " + note)}, nil
}

func (s *Service) touch(ctx context.Context, held hold, touches ...core.PhoneTouch) (core.PhoneAnswer, error) {
	if err := held.hands.TouchForAgent(ctx, held.deviceID, touches...); err != nil {
		return core.PhoneAnswer{}, err
	}
	return s.show(ctx, held, s.pace.afterTouch)
}

func (s *Service) tap(ctx context.Context, held hold, wanted nodelink.PhoneTapAsk) (core.PhoneAnswer, error) {
	at, err := held.grip.last.placeOf(wanted.Element, wanted.X, wanted.Y)
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	if wanted.Long {
		return s.touch(ctx, held, core.PhoneTouch{Kind: touchSwipe, X: at.x, Y: at.y, ToX: at.x, ToY: at.y, Milliseconds: longPress})
	}
	return s.touch(ctx, held, core.PhoneTouch{Kind: touchTap, X: at.x, Y: at.y})
}

func (s *Service) typeText(ctx context.Context, held hold, wanted nodelink.PhoneTypeAsk) (core.PhoneAnswer, error) {
	if wanted.Text == "" || len(wanted.Text) > longestText {
		return core.PhoneAnswer{}, errNoText
	}
	for _, character := range wanted.Text {
		if character >= unicode.MaxASCII || unicode.IsControl(character) && !strings.ContainsRune("\r\n\t", character) {
			return core.PhoneAnswer{}, errNotASCII
		}
	}
	touches := []core.PhoneTouch{{Kind: touchText, Text: wanted.Text}}
	if wanted.Enter {
		touches = append(touches, core.PhoneTouch{Kind: touchKey, Key: enterKey})
	}
	return s.touch(ctx, held, touches...)
}

func (s *Service) press(ctx context.Context, held hold, wanted nodelink.PhonePressAsk) (core.PhoneAnswer, error) {
	key, isKnown := keys[strings.ToLower(strings.TrimSpace(wanted.Key))]
	if !isKnown {
		return core.PhoneAnswer{}, errUnknownKey
	}
	return s.touch(ctx, held, core.PhoneTouch{Kind: touchKey, Key: key})
}

func (s *Service) pick(ctx context.Context, held hold, wanted nodelink.PhonePickAsk) (core.PhoneAnswer, error) {
	if len(wanted.File) > longestPath {
		return core.PhoneAnswer{}, errLongPath
	}
	if err := held.hands.PickForAgent(ctx, held.deviceID, wanted.File); err != nil {
		return core.PhoneAnswer{}, err
	}
	return s.show(ctx, held, s.pace.afterTouch)
}

func (s *Service) permit(ctx context.Context, held hold, wanted nodelink.PhonePermitAsk) (core.PhoneAnswer, error) {
	if err := held.hands.PermitForAgent(ctx, held.deviceID, wanted.Allow); err != nil {
		return core.PhoneAnswer{}, err
	}
	return s.show(ctx, held, s.pace.afterTouch)
}

func (s *Service) swipe(ctx context.Context, held hold, wanted nodelink.PhoneSwipeAsk) (core.PhoneAnswer, error) {
	from, to, err := pathOf(held.grip.last, wanted)
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	milliseconds := min(max(cmp.Or(wanted.Milliseconds, usualSwipe), shortestSwipe), longestSwipe)
	return s.touch(ctx, held, core.PhoneTouch{Kind: touchSwipe, X: from.x, Y: from.y, ToX: to.x, ToY: to.y, Milliseconds: milliseconds})
}

func pathOf(last *view, wanted nodelink.PhoneSwipeAsk) (from, to place, err error) {
	places := []*int{wanted.X, wanted.Y, wanted.ToX, wanted.ToY}
	isMissing := func(place *int) bool { return place == nil }
	if !slices.ContainsFunc(places, isMissing) {
		if from, err = last.placeOf("", wanted.X, wanted.Y); err != nil {
			return from, to, err
		}
		to, err = last.placeOf("", wanted.ToX, wanted.ToY)
		return from, to, err
	}
	if len(slices.DeleteFunc(places, isMissing)) > 0 {
		return from, to, errNoDirection
	}
	on, err := last.areaOf(wanted.Element)
	if err != nil {
		return from, to, err
	}
	middle := place{x: (on.left + on.right) / 2, y: (on.top + on.bottom) / 2}
	left, right := on.left+(on.right-on.left)/5, on.right-(on.right-on.left)/5
	top, bottom := on.top+(on.bottom-on.top)*3/10, on.bottom-(on.bottom-on.top)*3/10
	switch strings.ToLower(wanted.Direction) {
	case "up":
		return place{x: middle.x, y: bottom}, place{x: middle.x, y: top}, nil
	case "down":
		return place{x: middle.x, y: top}, place{x: middle.x, y: bottom}, nil
	case "left":
		return place{x: right, y: middle.y}, place{x: left, y: middle.y}, nil
	case "right":
		return place{x: left, y: middle.y}, place{x: right, y: middle.y}, nil
	default:
		return from, to, errNoDirection
	}
}

func (s *Service) readLog(ctx context.Context, held hold, wanted nodelink.PhoneLogAsk) (core.PhoneAnswer, error) {
	if !packageName.MatchString(wanted.App) || len(wanted.App) > 255 {
		return core.PhoneAnswer{}, errBadApp
	}
	lines, err := held.hands.LogForAgent(ctx, held.deviceID, wanted.App, min(max(cmp.Or(wanted.Lines, usualLines), 1), mostLines))
	if err != nil {
		return core.PhoneAnswer{}, err
	}
	if strings.TrimSpace(lines) == "" {
		return core.PhoneAnswer{Text: "The log of this app is empty."}, nil
	}
	return core.PhoneAnswer{Text: "The last lines in the log of this app:", Shown: lastPart(lines, longestLog)}, nil
}

func lastPart(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	start := len(text) - limit
	for start < len(text) && !utf8.RuneStart(text[start]) {
		start++
	}
	if end := strings.IndexByte(text[start:], '\n'); end >= 0 {
		start += end + 1
	}
	return text[start:]
}
