package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sync"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/awake"
	"github.com/xicko/tsynapse/server/internal/node/battery"
	"github.com/xicko/tsynapse/server/internal/node/bell"
	"github.com/xicko/tsynapse/server/internal/node/camera"
	"github.com/xicko/tsynapse/server/internal/node/notifications"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	longestChange = 1 << 20

	messageRests = "the node rests, so the app can change to a new version"
	messageHolds = "the node cannot rest"
	messageCould = "the app asked whether the node could rest"
	messageEnds  = "the app asked what would end with the node"

	mostNamed = 6
)

type order struct {
	config.Live
	Rest      bool   `json:"rest"`
	CouldRest bool   `json:"couldRest"`
	Ends      bool   `json:"ends"`
	Language  string `json:"language"`
}

type computer struct {
	output io.Writer
	logger *slog.Logger
	care   caretaker
	app    *camera.App

	mutex    sync.Mutex
	settings config.Node
	running  *node.Node
	changed  chan struct{}
}

func (c *computer) follow(input io.Reader) {
	lines := bufio.NewScanner(input)
	lines.Buffer(nil, longestChange)
	for lines.Scan() {
		var given order
		if err := json.Unmarshal(lines.Bytes(), &given); err != nil {
			c.logger.Error("a change of the settings cannot be read", "error", err)
			continue
		}
		language := wording.Nearest(given.Language)
		if given.Rest {
			c.rest(language)
			continue
		}
		if given.CouldRest {
			c.logger.Info(messageCould, "reason", wording.Known(c.obstacle()).In(language))
			continue
		}
		if given.Ends {
			c.logger.Info(messageEnds, "work", c.work(language))
			continue
		}
		c.adapt(given.Live)
	}
	_, _ = io.Copy(io.Discard, input)
}

func (c *computer) rest(language wording.Language) {
	c.mutex.Lock()
	running := c.running
	c.mutex.Unlock()
	if running != nil {
		if obstacle := running.Rest(); obstacle != "" {
			c.logger.Info(messageHolds, "reason", wording.Known(obstacle).In(language))
			return
		}
	}
	c.logger.Info(messageRests)
}

func (c *computer) obstacle() string {
	c.mutex.Lock()
	running := c.running
	c.mutex.Unlock()
	if running == nil {
		return ""
	}
	return running.CouldRest()
}

func (c *computer) work(language wording.Language) []string {
	c.mutex.Lock()
	running := c.running
	c.mutex.Unlock()
	if running == nil {
		return namesOf(nil, language)
	}
	return namesOf(running.Work(node.Asker{}), language)
}

func namesOf(work []node.Work, language wording.Language) []string {
	named := []string{}
	for _, one := range work[:min(len(work), mostNamed)] {
		named = append(named, wording.Known(one.What).In(language))
	}
	if more := len(work) - mostNamed; more > 0 {
		named = append(named, wording.Say("%d more", more).In(language))
	}
	return named
}

func (c *computer) adapt(live config.Live) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.settings = c.settings.With(live)
	poke.Send(c.changed)
	if c.running != nil {
		offered := c.offered()
		c.running.Adapt(offered, executors(offered, c.app, c.output, c.logger))
	}
}

func (c *computer) offered() config.Node {
	if camera.NeedsApp && c.app.IsThere() {
		return c.settings.Also(string(nodelink.CapabilityCamera))
	}
	return c.settings
}

func (c *computer) followCameras(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.app.Changed():
			c.adaptCameras()
		}
	}
}

func (c *computer) adaptCameras() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.running.Adapt(c.offered(), []node.Executor{camera.New(c.app, c.logger)})
}

func (c *computer) start(ctx context.Context) (*node.Node, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	offered := c.offered()
	running, err := node.New(ctx, offered, executors(offered, c.app, c.output, c.logger), c.logger)
	if err != nil {
		return nil, err
	}
	c.running = running
	return running, nil
}

func (c *computer) busy() string {
	c.mutex.Lock()
	running, mayStay := c.running, c.settings.StayAwake
	c.mutex.Unlock()
	if running == nil || !mayStay {
		return ""
	}
	return running.Busy()
}

func (c *computer) run(ctx context.Context) error {
	notifications.TakeOver(c.current(), c.logger)
	running, err := c.start(ctx)
	if err != nil {
		return err
	}
	var keeping sync.WaitGroup
	defer keeping.Wait()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	keeping.Go(func() { awake.New(c.busy, battery.Power, c.logger).Run(ctx) })
	running.Accompany(c.care)
	if camera.NeedsApp {
		defer c.app.Close()
		keeping.Go(func() { c.followCameras(ctx) })
	}
	if remove, err := bell.Hang(c.settings.StateDir, running, c.cameras()); err != nil {
		c.logger.Warn("an installation cannot ask this node what it does", "error", err)
	} else {
		defer remove()
	}
	keeping.Go(func() {
		if c.care.Care(ctx, running) {
			stop()
		}
	})
	return running.Run(ctx)
}

func (c *computer) cameras() bell.App {
	if !camera.NeedsApp {
		return nil
	}
	return c.app
}

func (c *computer) sendBeside(ctx context.Context) {
	for ctx.Err() == nil {
		settings := c.current()
		life, stop := context.WithCancel(ctx)
		var sending sync.WaitGroup
		sending.Go(func() { sendNotifications(life, settings, c.logger) })
		c.waitForOthers(ctx, settings)
		stop()
		sending.Wait()
	}
}

func (c *computer) current() config.Node {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.settings
}

func (c *computer) waitForOthers(ctx context.Context, settings config.Node) {
	const capability = string(nodelink.CapabilityNotifications)
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.changed:
		}
		now := c.current()
		if now.Allows(capability) != settings.Allows(capability) || now.HubDevice != settings.HubDevice || !now.IsSameFor(capability, settings) {
			return
		}
	}
}

func sendNotifications(ctx context.Context, settings config.Node, logger *slog.Logger) {
	reader := notifications.New(settings, logger)
	if !settings.Allows(string(reader.Capability())) {
		reader.SwitchedOff()
		return
	}
	hub, err := notifications.OverREST(settings)
	if err != nil {
		logger.Error("notifications cannot reach the hub", "error", err)
		return
	}
	reader.RunBeside(ctx, hub)
}
