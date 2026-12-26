package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/node/notifications"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const hubOnThisComputer = "localhost"

func TestAComputerHandsItsNotificationsOverWithoutALink(t *testing.T) {
	t.Parallel()
	address, _ := startHub(t, hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir()))
	settings := config.Node{HubURL: address, HubDevice: hubOnThisComputer, StateDir: t.TempDir()}
	hub, err := notifications.OverREST(settings)
	if err != nil {
		t.Fatal(err)
	}
	shown := func(title string) nodelink.MirroredNotification {
		return nodelink.MirroredNotification{Platform: "windows", AppID: "Example.Chat", AppName: "Chat", Title: title, Body: "Hello", PostedAt: time.Now().UTC()}
	}
	unreadable := shown("two")
	unreadable.Platform = "abacus"
	batch := nodelink.MirrorBatch{
		QueueID: uuid.NewString(), SentAt: time.Now().UTC(),
		Items:        []nodelink.MirroredItem{{Sequence: 4, Content: shown("one")}, {Sequence: 5, Content: unreadable}},
		MirrorReport: nodelink.MirrorReport{State: "ok"},
	}
	for range 2 {
		var receipt nodelink.MirrorReceipt
		if err := hub.Call(t.Context(), nodelink.MethodNotificationsMirrorBatch, batch, &receipt); err != nil {
			t.Fatal(err)
		}
		if receipt.LastSequence != 5 {
			t.Fatalf("the hub settled up to %d", receipt.LastSequence)
		}
	}
	var listed struct {
		Items []struct{ Title, Platform string }
	}
	if err := json.Unmarshal(call(t, http.MethodGet, address+"/api/v1/notifications", "", nil), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Items) != 1 || listed.Items[0].Title != "one" || listed.Items[0].Platform != "windows" {
		t.Fatalf("the hub lists %+v", listed.Items)
	}
	batch.QueueID = "not an id"
	if err := hub.Call(t.Context(), nodelink.MethodNotificationsMirrorBatch, batch, &nodelink.MirrorReceipt{}); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a batch that the hub cannot read gives %v", err)
	}
	if err := hub.Call(t.Context(), nodelink.MethodBatteryReport, nodelink.BatteryReport{}, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("a report of the battery gives %v", err)
	}
}

type written struct {
	mutex sync.Mutex
	text  bytes.Buffer
}

func (w *written) Write(line []byte) (int, error) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	return w.text.Write(line)
}

func (w *written) count(words string) int {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	return strings.Count(w.text.String(), words)
}

func TestTheSwitchForNotificationsWorksWhileTheNodeWaits(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LocalAppData", home)
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(home, "no-bus"))
	log := &written{}
	here := &computer{
		settings: config.Node{HubURL: "http://127.0.0.1:1", Capabilities: []string{"battery"}, StateDir: home},
		logger:   slog.New(slog.NewJSONHandler(log, nil)),
		changed:  make(chan struct{}, 1),
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		here.sendBeside(ctx)
	}()
	const tried = `"a capability is off","capability":"notifications"`
	time.Sleep(100 * time.Millisecond)
	if log.count(tried) != 0 {
		t.Fatal("it reads although nobody turned it on")
	}
	on := config.Live{Capabilities: []string{"battery", "notifications"}, HubDevice: hubOnThisComputer, NotificationReader: filepath.Join(home, "no-reader")}
	here.adapt(on)
	until.True(t, "it tries to read", func() bool { return log.count(tried) == 1 })
	on.StayAwake = true
	here.adapt(on)
	here.adapt(config.Live{Capabilities: []string{"battery"}})
	stop()
	select {
	case <-ended:
	case <-time.After(patience):
		t.Fatal("it does not end")
	}
	if log.count(tried) != 1 {
		t.Fatal("another setting began it again")
	}
}
