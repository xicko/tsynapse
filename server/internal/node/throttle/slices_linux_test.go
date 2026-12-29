package throttle

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-systemd/v22/dbus"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/systemd"
)

func inSlices(t *testing.T) *Throttle {
	t.Helper()
	return inSlicesOf(t, "")
}

func inSlicesOf(t *testing.T, part string) *Throttle {
	t.Helper()
	name := fmt.Sprintf("tsynapsetest%d%s%s", os.Getpid(), part, strings.ToLower(t.Name()))
	opened, err := openSlices(t.Context(), name, quiet())
	if err != nil {
		t.Skipf("systemd limits nothing here: %v", err)
	}
	t.Cleanup(func() {
		_ = systemd.OfUser(context.Background(), func(ctx context.Context, conn *dbus.Conn) error {
			_, err := conn.StopUnitContext(ctx, name+".slice", "replace", nil)
			return err
		})
	})
	return with(quiet(), func() (first, spare way) { return opened, nil })
}

func (s *sliceSeat) reaches(member processes.Member) bool {
	return strings.Contains(groupOf(strconv.Itoa(member.ID)), filepath.Base(s.folder))
}

func TestSystemdKeepsALimit(t *testing.T) {
	t.Parallel()
	checkLimit(t, inSlices(t))
}

func TestSystemdSharesALimit(t *testing.T) {
	t.Parallel()
	checkSharing(t, inSlices(t))
}

func TestSystemdPauses(t *testing.T) {
	t.Parallel()
	checkPause(t, inSlices(t))
}

func leaveTheLimit(t *testing.T, process int) {
	t.Helper()
	err := systemd.OfUser(t.Context(), func(ctx context.Context, conn *dbus.Conn) error {
		return start(ctx, conn, fmt.Sprintf("elsewhere-%d.scope", process), dbus.PropPids(uint32(process)))
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestALimitInsideOfALimitKeepsItsProcesses(t *testing.T) {
	t.Parallel()
	outside, inside := inSlicesOf(t, "outer"), inSlicesOf(t, "inner")
	agent := work(t, outside, "shop", "one", busyLoop+" & "+busyLoop+" & wait")
	scope := agent.place.seat.(*sliceSeat)
	waitForWork(t, 50*time.Millisecond, agent)
	children := childrenOf(t, agent)
	if len(children) != 2 {
		t.Fatalf("%d children work, want 2", len(children))
	}
	limited, missed := strconv.Itoa(children[0].ID), strconv.Itoa(children[1].ID)
	if inside.Enter(t.Context(), "shop", "two", children[0].ID) == nil {
		t.Fatal("the limit inside takes no process")
	}
	leaveTheLimit(t, children[1].ID)
	scope.way.strays.gather(map[*sliceSeat]*processes.Tree{scope: agent.tree})
	if group := groupOf(limited); !strings.Contains(group, "inner") {
		t.Errorf("a process that is limited inside was taken to %s", group)
	}
	if group := groupOf(missed); !strings.Contains(group, "outer") {
		t.Errorf("a process that was missed is still in %s", group)
	}
}
