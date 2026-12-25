package throttle

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/coreos/go-systemd/v22/dbus"
)

func inSlices(t *testing.T) *Throttle {
	t.Helper()
	name := fmt.Sprintf("tsynapsetest%d%s", os.Getpid(), strings.ToLower(t.Name()))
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
