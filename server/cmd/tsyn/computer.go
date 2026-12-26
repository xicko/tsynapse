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
)

const (
	longestChange = 1 << 20

	messageRests = "the node rests, so the app can change to a new version"
	messageHolds = "the node cannot rest"
)

type order struct {
	config.Live
	Rest bool `json:"rest"`
}

type computer struct {
	output io.Writer
	logger *slog.Logger
	care   caretaker

	mutex    sync.Mutex
	settings config.Node
	running  *node.Node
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
		if given.Rest {
			c.rest()
			continue
		}
		c.adapt(given.Live)
	}
	_, _ = io.Copy(io.Discard, input)
}

func (c *computer) rest() {
	c.mutex.Lock()
	running := c.running
	c.mutex.Unlock()
	if running != nil {
		if obstacle := running.Rest(); obstacle != "" {
			c.logger.Info(messageHolds, "reason", obstacle)
			return
		}
	}
	c.logger.Info(messageRests)
}

func (c *computer) adapt(live config.Live) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.settings = c.settings.With(live)
	if c.running != nil {
		c.running.Adapt(c.settings, executors(c.settings, c.output, c.logger))
	}
}

func (c *computer) start(ctx context.Context) (*node.Node, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	running, err := node.New(ctx, c.settings, executors(c.settings, c.output, c.logger), c.logger)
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
	if remove, err := bell.Hang(c.settings.StateDir, running); err != nil {
		c.logger.Warn("an installation cannot ask this node what it does", "error", err)
	} else {
		defer remove()
	}
	keeping.Go(func() {
		if c.care.Care(ctx, running.Rest) {
			stop()
		}
	})
	return running.Run(ctx)
}
