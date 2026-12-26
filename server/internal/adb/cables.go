package adb

import (
	"crypto/rand"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	proofLasts   = time.Hour
	strangerRest = 20 * time.Second
	missingRest  = 20 * time.Second
)

type plug struct {
	nodeID string
	serial string
	cable  string
}

func (p plug) String() string {
	return p.nodeID + " " + p.serial + " " + p.cable
}

func (p plug) name() string {
	return nodelink.OnCable(p.cable)
}

type proof struct {
	deviceID string
	until    time.Time
}

type cables struct {
	mutex   sync.Mutex
	proofs  map[plug]proof
	words   map[string]chan<- string
	missing map[string]time.Time
}

func newCables() *cables {
	return &cables{proofs: map[plug]proof{}, words: map[string]chan<- string{}, missing: map[string]time.Time{}}
}

func plugOf(nodeID string, device nodelink.ADBDevice) (at plug, isPlugged bool) {
	if device.Cable == "" || device.State != stateReady {
		return plug{}, false
	}
	return plug{nodeID: nodeID, serial: device.Serial, cable: device.Cable}, true
}

func plugsIn(report report) []plug {
	var plugs []plug
	for _, device := range report.devices {
		if at, isPlugged := plugOf(report.nodeID, device); isPlugged {
			plugs = append(plugs, at)
		}
	}
	return plugs
}

func (c *cables) expect() (word string, heard <-chan string) {
	word = rand.Text()
	answer := make(chan string, 1)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.words[word] = answer
	return word, answer
}

func (c *cables) forget(word string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.words, word)
}

func (c *cables) hear(word, deviceID string) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	answer, isExpected := c.words[word]
	if isExpected {
		delete(c.words, word)
		answer <- deviceID
	}
	return isExpected
}

func (c *cables) remember(at plug, deviceID string, now time.Time) {
	lasts := proofLasts
	if deviceID == "" {
		lasts = strangerRest
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.proofs[at] = proof{deviceID: deviceID, until: now.Add(lasts)}
}

func (c *cables) ownerOf(at plug, now time.Time) (deviceID string, isKnown bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	known, isKnown := c.proofs[at]
	if !isKnown || !now.Before(known.until) {
		return "", false
	}
	return known.deviceID, true
}

func (c *cables) of(deviceID string, now time.Time) []plug {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	var plugs []plug
	for at, known := range c.proofs {
		if known.deviceID == deviceID && now.Before(known.until) {
			plugs = append(plugs, at)
		}
	}
	return plugs
}

func (c *cables) miss(deviceID string, now time.Time) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.missing[deviceID] = now.Add(missingRest)
}

func (c *cables) misses(deviceID string, now time.Time) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return now.Before(c.missing[deviceID])
}

func (c *cables) forgetAt(nodeID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	clear(c.missing)
	maps.DeleteFunc(c.proofs, func(at plug, _ proof) bool { return at.nodeID == nodeID })
}

func (c *cables) keepOnly(report report) {
	plugs := plugsIn(report)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	for at := range c.proofs {
		if at.nodeID == report.nodeID && !slices.Contains(plugs, at) {
			delete(c.proofs, at)
		}
	}
}
