//go:build linux && !madeupcamera

package camera

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/idle"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	messageName  = "org.freedesktop.Notifications"
	messagePath  = dbus.ObjectPath("/org/freedesktop/Notifications")
	busService   = "org.freedesktop.DBus"
	ownName      = "tsynapse"
	cameraIcon   = "camera-web"
	stopAction   = "stop"
	critical     = byte(2)
	neverExpires = int32(0)
	mostUnread   = 32
	leastShown   = time.Second
	tellTimeout  = 5 * time.Second

	dismissed = uint32(2)
)

var (
	errGoneAtOnce = errors.New("the desktop takes the message away at once")
	errHidden     = errors.New("nobody sits at this computer with this account")
)

type dial func(ctx context.Context) (*dbus.Conn, error)

type screenMessage struct {
	dial    dial
	inFront func(ctx context.Context) (bool, error)
	follow  func(ctx context.Context, changed func()) error
	logger  *slog.Logger

	mutex   sync.Mutex
	bus     *dbus.Conn
	life    context.Context
	end     context.CancelFunc
	id      uint32
	shownAt time.Time
	lookers []looker
	gone    func(nodelink.CameraEnd)
}

func newScreenMessage(logger *slog.Logger) *screenMessage {
	return &screenMessage{dial: idle.SessionBus, inFront: idle.InFront, follow: idle.FollowFront, logger: logger}
}

func (m *screenMessage) Show(ctx context.Context, lookers []looker, gone func(nodelink.CameraEnd)) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if m.isHidden(ctx) {
		return endedAs(nodelink.CameraNobodyThere, errHidden)
	}
	if m.bus == nil {
		if err := m.connect(ctx); err != nil {
			return endedAs(nodelink.CameraNobodyThere, err)
		}
	}
	m.lookers, m.gone = lookers, gone
	if err := m.put(ctx); err != nil {
		return endedAs(nodelink.CameraNobodyThere, err)
	}
	return nil
}

func (m *screenMessage) connect(ctx context.Context) error {
	life, end := context.WithCancel(context.Background())
	bus, err := m.dial(life)
	if err != nil {
		end()
		return fmt.Errorf("reach the session bus: %w", err)
	}
	signals := make(chan *dbus.Signal, mostUnread)
	bus.Signal(signals)
	err = errors.Join(
		bus.AddMatchSignalContext(ctx, dbus.WithMatchObjectPath(messagePath), dbus.WithMatchInterface(messageName)),
		bus.AddMatchSignalContext(ctx, dbus.WithMatchInterface(busService), dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, messageName)),
	)
	if err != nil {
		end()
		return errors.Join(fmt.Errorf("follow the messages of the desktop: %w", err), bus.Close())
	}
	m.bus, m.life, m.end = bus, life, end
	go m.listen(life, signals)
	go m.watchSession(life)
	return nil
}

func (m *screenMessage) put(ctx context.Context) error {
	language := wording.Nearest(m.lookers[len(m.lookers)-1].Language)
	lines := make([]string, 0, len(m.lookers))
	for _, one := range m.lookers {
		lines = append(lines, escaped(lineOf(one).In(language)))
	}
	var id uint32
	err := m.bus.Object(messageName, messagePath).CallWithContext(ctx, messageName+".Notify", 0,
		ownName, m.id, cameraIcon,
		wording.Say("The camera is on").In(language), strings.Join(lines, "\n"),
		[]string{stopAction, wording.Say("Stop").In(language)},
		map[string]dbus.Variant{
			"urgency":  dbus.MakeVariant(critical),
			"resident": dbus.MakeVariant(true),
			"category": dbus.MakeVariant("device"),
		},
		neverExpires,
	).Store(&id)
	if err != nil {
		return fmt.Errorf("show the message: %w", err)
	}
	m.id, m.shownAt = id, time.Now()
	return nil
}

func lineOf(one looker) wording.Text {
	if one.Device == "" {
		return wording.Say("%s looks at the camera of this computer.", one.Login)
	}
	return wording.Say("%s looks at the camera of this computer, from %s.", one.Login, one.Device)
}

func escaped(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}

func (m *screenMessage) listen(life context.Context, signals <-chan *dbus.Signal) {
	for {
		select {
		case <-life.Done():
			return
		case signal, isOpen := <-signals:
			if !isOpen {
				m.lose(life)
				return
			}
			m.hear(life, signal)
		}
	}
}

func (m *screenMessage) hear(life context.Context, signal *dbus.Signal) {
	switch signal.Name {
	case messageName + ".ActionInvoked":
		var id uint32
		var action string
		if dbus.Store(signal.Body, &id, &action) == nil && m.isOwn(id) && action == stopAction {
			m.vanish(life, nodelink.CameraStopped)
		}
	case messageName + ".NotificationClosed":
		var id, reason uint32
		if dbus.Store(signal.Body, &id, &reason) != nil || !m.isOwn(id) {
			return
		}
		if reason == dismissed {
			m.vanish(life, nodelink.CameraStopped)
			return
		}
		m.putBack(life)
	case busService + ".NameOwnerChanged":
		var name, before, after string
		if dbus.Store(signal.Body, &name, &before, &after) == nil && before != "" {
			m.putBack(life)
		}
	}
}

func (m *screenMessage) isOwn(id uint32) bool {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.id != 0 && m.id == id
}

func (m *screenMessage) putBack(life context.Context) {
	ctx, cancel := context.WithTimeout(life, tellTimeout)
	defer cancel()
	if err := m.putAgain(ctx); err != nil {
		m.logger.Warn("the message about the camera went away", "error", err)
		m.vanish(life, nodelink.CameraNobodyThere)
	}
}

func (m *screenMessage) putAgain(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if ctx.Err() != nil || m.id == 0 {
		return nil
	}
	m.id = 0
	if clock.AwakeSince(m.shownAt) < leastShown {
		return errGoneAtOnce
	}
	return m.put(ctx)
}

func (m *screenMessage) watchSession(life context.Context) {
	err := m.follow(life, func() {
		if m.isHidden(life) {
			m.vanish(life, nodelink.CameraNobodyThere)
		}
	})
	if life.Err() == nil {
		m.logger.Warn("nobody can tell any more who sits at this computer", "error", err)
		m.lose(life)
	}
}

func (m *screenMessage) isHidden(ctx context.Context) bool {
	isInFront, err := m.inFront(ctx)
	if err != nil {
		m.logger.Debug("the system does not say who sits at this computer", "error", err)
	}
	return err != nil || !isInFront
}

func (m *screenMessage) vanish(life context.Context, why nodelink.CameraEnd) {
	m.mutex.Lock()
	gone := m.gone
	m.mutex.Unlock()
	if life.Err() == nil && gone != nil {
		gone(why)
	}
}

func (m *screenMessage) lose(life context.Context) {
	m.mutex.Lock()
	if life.Err() != nil {
		m.mutex.Unlock()
		return
	}
	gone := m.gone
	m.disconnect()
	m.mutex.Unlock()
	if gone != nil {
		gone(nodelink.CameraNobodyThere)
	}
}

func (m *screenMessage) Remove() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.disconnect()
}

func (m *screenMessage) disconnect() {
	if m.bus == nil {
		return
	}
	if m.id != 0 {
		ctx, cancel := context.WithTimeout(context.Background(), tellTimeout)
		defer cancel()
		_ = m.bus.Object(messageName, messagePath).CallWithContext(ctx, messageName+".CloseNotification", 0, m.id).Err
	}
	m.end()
	_ = m.bus.Close()
	m.bus, m.id, m.gone = nil, 0, nil
}
