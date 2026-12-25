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
		_ = withSystemd(context.Background(), func(ctx context.Context, systemd *dbus.Conn) error {
			_, err := systemd.StopUnitContext(ctx, name+".slice", "replace", nil)
			return err
		})
	})
	return with(quiet(), func() (first, spare way) { return opened, nil })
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
	limited, missed := strconv.Itoa(children[0]), strconv.Itoa(children[1])
	if inside.Enter(t.Context(), "shop", "two", children[0]) == nil {
		t.Fatal("the limit inside takes no process")
	}
	own := strings.TrimPrefix(groupOf("self"), "0::")
	if err := write(filepath.Join(groupsFolder, own), membersFile, missed); err != nil {
		t.Fatal(err)
	}
	scope.gather(agent.tree)
	if group := groupOf(limited); !strings.Contains(group, "inner") {
		t.Errorf("a process that is limited inside was taken to %s", group)
	}
	if group := groupOf(missed); !strings.Contains(group, "outer") {
		t.Errorf("a process that was missed is still in %s", group)
	}
}

func childrenOf(t *testing.T, parent *worker) (children []int) {
	t.Helper()
	seen, err := processes.Look()
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range parent.tree.Members(seen) {
		if member.ID != parent.leader {
			children = append(children, member.ID)
		}
	}
	return children
}
