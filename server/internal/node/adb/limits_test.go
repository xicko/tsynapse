//go:build unix

package adb

import (
	"context"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestCommandsBeyondTheLimitAreRefused(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	executor := newExecutor(t, phone.Path)
	run := func(ctx context.Context, script string) (nodelink.ADBResult, error) {
		request := nodelink.ADBRun{Serial: phoneSerial, Arguments: []string{"shell", script}}
		return call[nodelink.ADBResult](ctx, t, executor, nodelink.MethodADBRun, request)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	var running errgroup.Group
	for range commandLimit {
		running.Go(func() error {
			_, err := run(ctx, "/bin/sleep 60")
			return err
		})
	}
	until.True(t, "every allowed command runs", func() bool { return len(phone.Calls()) == commandLimit })

	if _, err := run(t.Context(), "echo late"); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("error = %v, want unavailable", err)
	}
	if calls := len(phone.Calls()); calls != commandLimit {
		t.Errorf("%d commands were started, want %d", calls, commandLimit)
	}
	if _, err := call[nodelink.ADBDevices](t.Context(), t, executor, nodelink.MethodADBDevices, struct{}{}); err != nil {
		t.Errorf("devices cannot be listed while commands run: %v", err)
	}
	stop()
	if err := running.Wait(); err == nil {
		t.Error("the commands were not cancelled")
	}
	if result, err := run(t.Context(), "echo next"); err != nil || result.Output != "next\n" {
		t.Errorf("result = %+v, %v, a finished command must make room", result, err)
	}
}

func TestListingWaitsForItsTurn(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.HoldLists()
	executor := newExecutor(t, phone.Path)
	_, release, err := executor.phones.Hold(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	list := func(ctx context.Context) error {
		_, err := call[nodelink.ADBDevices](ctx, t, executor, nodelink.MethodADBDevices, struct{}{})
		return err
	}
	var listing errgroup.Group
	for range 2 * controlLimit {
		listing.Go(func() error { return list(t.Context()) })
	}
	until.True(t, "the allowed listings run", func() bool { return len(phone.Calls()) >= controlLimit })
	impatient, giveUp := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer giveUp()
	if err := list(impatient); err == nil {
		t.Error("a listing ran without a turn")
	}
	if calls := len(phone.Calls()); calls != controlLimit {
		t.Errorf("%d listings ran at once, want %d", calls, controlLimit)
	}
	phone.ReleaseLists()
	if err := listing.Wait(); err != nil {
		t.Errorf("a waiting listing failed: %v", err)
	}
	if calls := len(phone.Calls()); calls != 2*controlLimit {
		t.Errorf("%d listings ran, want %d", calls, 2*controlLimit)
	}
}
