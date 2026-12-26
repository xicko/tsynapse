//go:build unix

package adb

import (
	"bytes"
	"encoding/json"
	"errors"
	"image/jpeg"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/node/adb/look"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	lookedAt   = "100.64.0.7:5555"
	saveButton = `<node window-type="1" window-layer="1" window-active="true" package="com.example.app" class="a.FrameLayout" visible-to-user="true" enabled="true" bounds="[0,0][1080,2400]">` +
		`<node class="android.widget.Button" text="Save" clickable="true" visible-to-user="true" enabled="true" bounds="[100,2000][980,2200]"/></node>`
)

func lookAt(t *testing.T, executor *Executor, serial string) (nodelink.ADBLook, error) {
	t.Helper()
	body, err := json.Marshal(nodelink.ADBLookAsk{Serial: serial, LongestSide: 1200})
	if err != nil {
		t.Fatal(err)
	}
	answer, err := executor.look(t.Context(), body, nil)
	seen, _ := answer.(nodelink.ADBLook)
	return seen, err
}

func installs(phone *adbtest.Phone) int {
	return len(slices.DeleteFunc(phone.Calls(), func(call string) bool { return !strings.Contains(call, " install ") }))
}

func TestALookHasASmallPictureAndTheElements(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.Screen(1440, 3200)
	phone.Tree(1080, 2400, saveButton)
	executor := New(config.Node{ADBPath: phone.Path}, slog.New(slog.DiscardHandler))
	for range 2 {
		seen, err := lookAt(t, executor, lookedAt)
		if err != nil {
			t.Fatal(err)
		}
		drawn, err := jpeg.Decode(bytes.NewReader(seen.Picture))
		if err != nil {
			t.Fatal(err)
		}
		if size := drawn.Bounds().Size(); size.X != 540 || size.Y != 1200 || seen.Width != 540 || seen.Height != 1200 {
			t.Fatalf("the picture has %v, told as %d × %d", size, seen.Width, seen.Height)
		}
		if seen.ScreenWidth != 1080 || seen.ScreenHeight != 2400 || seen.App != "com.example.app" || seen.Unreadable {
			t.Fatalf("look = %+v", seen)
		}
		if len(seen.Elements) != 1 || seen.Elements[0].Label != "Save" {
			t.Fatalf("elements = %+v", seen.Elements)
		}
	}
	if count := installs(phone); count != 1 || phone.Read("helper") != string(look.Helper) {
		t.Fatalf("the helper was installed %d times", count)
	}
}

func TestAPhoneWithoutTheHelperStillShowsAPicture(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.Screen(1080, 2400)
	phone.RefuseInstall("adb: failed to install helper.apk: Failure [INSTALL_FAILED_USER_RESTRICTED]")
	executor := New(config.Node{ADBPath: phone.Path}, slog.New(slog.DiscardHandler))
	for range 2 {
		seen, err := lookAt(t, executor, lookedAt)
		if err != nil || !seen.Unreadable || len(seen.Picture) == 0 || seen.ScreenWidth != 1080 {
			t.Fatalf("look = %d bytes, %+v, %v", len(seen.Picture), seen.Elements, err)
		}
	}
	if count := installs(phone); count != 1 {
		t.Fatalf("the helper was tried %d times", count)
	}
}

func TestALookWithoutAPictureSaysSo(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	executor := New(config.Node{ADBPath: phone.Path}, slog.New(slog.DiscardHandler))
	if _, err := lookAt(t, executor, lookedAt); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("error = %v", err)
	}
	for _, serial := range []string{"", "-d"} {
		if _, err := lookAt(t, executor, serial); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Fatalf("the serial %q: %v", serial, err)
		}
	}
}

func TestAPhoneCannotFillTheMemoryOfTheComputer(t *testing.T) {
	t.Parallel()
	talkative := filepath.Join(t.TempDir(), "adb")
	if err := executabletest.WriteFile(talkative, []byte("#!/bin/sh\nhead -c 5000000 /dev/zero\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	executor := New(config.Node{ADBPath: talkative}, slog.New(slog.DiscardHandler))
	if output, err := executor.capture(t.Context(), time.Minute, 1000, "shell"); !errors.Is(err, errTooMuch) || len(output) > 0 {
		t.Fatalf("%d bytes were taken, %v", len(output), err)
	}
}
