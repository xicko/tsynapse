package throttle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-systemd/v22/dbus"
	bus "github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	groupsFolder = "/sys/fs/cgroup"
	family       = "tsynapse"
	sliceEnding  = ".slice"
	weightOfAll  = 10

	weightOfProject = 100

	askPatience = 10 * time.Second
	firstStrays = 300 * time.Millisecond
	laterStrays = 10 * time.Second

	unitExists      = "org.freedesktop.systemd1.UnitExists"
	unknownProperty = "org.freedesktop.DBus.Error.PropertyReadOnly"
	membersFile     = "cgroup.procs"
	freezeFile      = "cgroup.freeze"
	limitFile       = "cpu.max"
	useFile         = "cpu.stat"
	microseconds    = 1_000_000
	quotaPeriod     = 100_000
	shortestQuota   = 1_000
)

type sliceWay struct {
	logger *slog.Logger
	name   string
	folder string
	caps   *caps
}

type projectSlice struct {
	unit   string
	folder string
}

type sliceSeat struct {
	way     *sliceWay
	project string
	folder  string
	leaving chan struct{}
	once    sync.Once
}

func openSlices(ctx context.Context, name string, logger *slog.Logger) (*sliceWay, error) {
	opened := &sliceWay{logger: logger, name: name, caps: newCaps(logger)}
	err := withSystemd(ctx, func(ctx context.Context, systemd *dbus.Conn) error {
		if err := startSlice(ctx, systemd, name+".slice", "The coding agents of tsynapse", weightOfAll); err != nil {
			return err
		}
		group, err := systemd.GetUnitTypePropertyContext(ctx, name+".slice", "Slice", "ControlGroup")
		if err != nil {
			return err
		}
		place, isText := group.Value.Value().(string)
		if !isText || place == "" {
			return errors.New("the slice of the agents has no control group")
		}
		opened.folder = filepath.Join(groupsFolder, place)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("ask systemd for a slice: %w", err)
	}
	for _, name := range []string{limitFile, freezeFile} {
		if _, err := os.Stat(filepath.Join(opened.folder, name)); err != nil {
			return nil, fmt.Errorf("the slice of the agents cannot be limited: %w", err)
		}
	}
	return opened, nil
}

func (s *sliceWay) isApproximate() bool { return false }

func (s *sliceWay) limit(ctx context.Context, percent int) error {
	quota := uint64(math.MaxUint64)
	if percent < Unlimited {
		quota = uint64(float64(processes.Processors()*percent) / Unlimited * microseconds)
	}
	err := withSystemd(ctx, func(ctx context.Context, systemd *dbus.Conn) error {
		return systemd.SetUnitPropertiesContext(ctx, s.name+".slice", true, property("CPUQuotaPerSecUSec", quota))
	})
	if err != nil {
		return fmt.Errorf("limit the slice of the agents: %w", err)
	}
	s.caps.set(percent)
	return nil
}

func (s *sliceWay) enter(ctx context.Context, project, name string, process int) (seat, error) {
	if process < 1 || process > math.MaxInt32 {
		return nil, fmt.Errorf("the process %d cannot be limited", process)
	}
	slice := s.sliceOf(project)
	scope := fmt.Sprintf("tsynapse-agent-%s-%d.scope", name, process)
	properties := []dbus.Property{
		dbus.PropDescription("A coding agent of tsynapse"),
		dbus.PropSlice(slice.unit),
		dbus.PropPids(uint32(process)),
		property("CollectMode", "inactive-or-failed"),
	}
	err := withSystemd(ctx, func(ctx context.Context, systemd *dbus.Conn) error {
		if err := startSlice(ctx, systemd, slice.unit, "The coding agents of one project", weightOfProject); err != nil {
			return err
		}
		err := start(ctx, systemd, scope, append(properties, property("OOMPolicy", "continue"))...)
		if isNamed(err, unknownProperty) {
			err = start(ctx, systemd, scope, properties...)
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("start the scope of an agent: %w", err)
	}
	taken := &sliceSeat{way: s, project: project, folder: filepath.Join(slice.folder, scope), leaving: make(chan struct{})}
	if _, err := os.Stat(filepath.Join(taken.folder, membersFile)); err != nil {
		return nil, fmt.Errorf("find the scope of an agent: %w", err)
	}
	if _, err := s.caps.join(project, func() (projectShare, error) { return slice, nil }); err != nil {
		return nil, err
	}
	return taken, nil
}

func (s *sliceWay) sliceOf(project string) projectSlice {
	digest := sha256.Sum256([]byte(project))
	unit := s.name + "-" + hex.EncodeToString(digest[:8]) + ".slice"
	return projectSlice{unit: unit, folder: filepath.Join(s.folder, unit)}
}

func (p projectSlice) spent() (time.Duration, error) {
	told, err := os.ReadFile(filepath.Join(p.folder, useFile))
	if err != nil {
		return 0, err
	}
	for line := range strings.Lines(string(told)) {
		if count, isUse := strings.CutPrefix(line, "usage_usec "); isUse {
			micros, err := strconv.ParseInt(strings.TrimSpace(count), 10, 64)
			return time.Duration(micros) * time.Microsecond, err
		}
	}
	return 0, errors.New("the control group does not tell what it used")
}

func (p projectSlice) limit(processors float64) error {
	quota := "max"
	if processors != noCap {
		quota = strconv.FormatInt(max(shortestQuota, int64(processors*quotaPeriod)), 10)
	}
	return write(p.folder, limitFile, fmt.Sprintf("%s %d", quota, quotaPeriod))
}

func (s *sliceSeat) follow(tree *processes.Tree) {
	go func() {
		for wait := firstStrays; ; wait = min(3*wait, laterStrays) {
			select {
			case <-s.leaving:
				return
			case <-time.After(wait):
				s.gather(tree)
			}
		}
	}()
}

func (s *sliceSeat) gather(tree *processes.Tree) {
	seen, err := processes.Look()
	if err != nil {
		return
	}
	own := groupOf("self")
	for _, member := range tree.Members(seen) {
		id := strconv.Itoa(member.ID)
		group := groupOf(id)
		if group == "" || strings.Contains(group, filepath.Base(s.folder)) || group != own && s.way.isLimitedInside(group) {
			continue
		}
		if err := write(s.folder, membersFile, id); err != nil {
			s.way.logger.Debug("a process of an agent stays outside of the limit", "error", err)
		}
	}
}

func groupOf(process string) string {
	group, err := fs.ReadFile(os.DirFS("/proc"), process+"/cgroup")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(group))
}

func (s *sliceWay) isLimitedInside(group string) bool {
	for unit := range strings.SplitSeq(group, "/") {
		isOurs := strings.HasPrefix(unit, family) && strings.HasSuffix(unit, sliceEnding) && unit != family+sliceEnding
		if isOurs && !strings.HasPrefix(unit, s.name) {
			return true
		}
	}
	return false
}

func (s *sliceSeat) hold() {
	if err := write(s.folder, freezeFile, "1"); err != nil {
		s.way.logger.Warn("an agent is not paused", "error", err)
	}
}

func (s *sliceSeat) release() {
	if err := write(s.folder, freezeFile, "0"); err != nil && !errors.Is(err, os.ErrNotExist) {
		s.way.logger.Warn("an agent does not go on after its pause", "error", err)
	}
}

func (s *sliceSeat) leave() {
	s.once.Do(func() {
		close(s.leaving)
		s.way.caps.leave(s.project)
	})
	s.release()
}

func write(folder, name, value string) error {
	group, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer func() { _ = group.Close() }()
	file, err := group.OpenFile(name, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_, err = file.WriteString(value)
	return errors.Join(err, file.Close())
}

func withSystemd(ctx context.Context, work func(ctx context.Context, systemd *dbus.Conn) error) error {
	ctx, cancel := context.WithTimeout(ctx, askPatience)
	defer cancel()
	systemd, err := dbus.NewConnection(func() (*bus.Conn, error) { return connect(ctx) })
	if err != nil {
		return fmt.Errorf("reach the systemd of this user: %w", err)
	}
	defer systemd.Close()
	return work(ctx, systemd)
}

func connect(ctx context.Context) (*bus.Conn, error) {
	address := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
	if address == "" {
		address = fmt.Sprintf("unix:path=/run/user/%d/bus", os.Getuid())
	}
	return bus.Connect(address, bus.WithContext(ctx))
}

func startSlice(ctx context.Context, systemd *dbus.Conn, unit, description string, weight uint64) error {
	err := start(ctx, systemd, unit, dbus.PropDescription(description), property("CPUWeight", weight))
	if isNamed(err, unitExists) {
		err = systemd.SetUnitPropertiesContext(ctx, unit, true, property("CPUWeight", weight))
	}
	return err
}

func start(ctx context.Context, systemd *dbus.Conn, unit string, properties ...dbus.Property) error {
	finished := make(chan string, 1)
	if _, err := systemd.StartTransientUnitContext(ctx, unit, "replace", properties, finished); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case result := <-finished:
		if result != "done" {
			return fmt.Errorf("systemd did not start %s: %s", unit, result)
		}
		return nil
	}
}

func property(name string, value any) dbus.Property {
	return dbus.Property{Name: name, Value: bus.MakeVariant(value)}
}

func isNamed(err error, name string) bool {
	var refused bus.Error
	return errors.As(err, &refused) && refused.Name == name
}
