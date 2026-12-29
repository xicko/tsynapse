package agent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	defaultHookPatience = 5 * time.Second
	mostSettled         = 200
)

type claudeRequests struct {
	patience time.Duration
	consent  func(ctx context.Context, asked asking) nodelink.AgentDecision
	helpers  *claudeHelpers

	mutex   sync.Mutex
	open    []*claudeRequest
	settled []claudeIdentity
	signed  []claudeIdentity
}

type claudeIdentity struct {
	useID  string
	digest string
}

type claudeRequest struct {
	claudeIdentity
	asked    asking
	context  context.Context
	withdraw context.CancelFunc

	call      *claudeWaiting
	isHooked  bool
	listens   bool
	isRinging bool

	isDecided bool
	decided   chan struct{}
	decision  nodelink.AgentDecision
}

type claudeWaiting struct {
	id     string
	answer func(nodelink.AgentDecision)
}

func newClaudeRequests(patience time.Duration, consent func(context.Context, asking) nodelink.AgentDecision) *claudeRequests {
	return &claudeRequests{patience: patience, consent: consent}
}

func (p permissionRequest) identity() claudeIdentity {
	content := []byte(p.Input)
	decoder := json.NewDecoder(bytes.NewReader(p.Input))
	decoder.UseNumber()
	var input any
	if decoder.Decode(&input) == nil {
		if sorted, err := json.Marshal(input); err == nil {
			content = sorted
		}
	}
	digest := sha256.Sum256(slices.Concat([]byte(p.Tool), []byte{0}, content))
	return claudeIdentity{useID: p.UseID, digest: hex.EncodeToString(digest[:])}
}

func (i claudeIdentity) matches(other claudeIdentity) bool {
	if i.useID != "" && other.useID != "" {
		return i.useID == other.useID
	}
	return i.digest == other.digest
}

func (c *claudeRequests) calls(request permissionRequest, callID string, answer func(nodelink.AgentDecision)) {
	identity := request.identity()
	c.mutex.Lock()
	defer c.mutex.Unlock()
	opened := c.find(identity, func(known *claudeRequest) bool { return known.call == nil })
	if opened == nil {
		opened = c.add(request, identity)
		patience := c.patience
		if request.Tool == claudeNetwork {
			patience = 0
		}
		time.AfterFunc(patience, func() { c.rings(opened) })
	}
	opened.call = &claudeWaiting{id: callID, answer: answer}
}

func (c *claudeRequests) hooks(ctx context.Context, request permissionRequest) (decision nodelink.AgentDecision, isDecided bool) {
	c.awaitsName(ctx, request)
	opened := c.hooked(request)
	if opened == nil {
		return nodelink.AgentDecision{}, false
	}
	go c.rings(opened)
	select {
	case <-opened.decided:
		return opened.decision, true
	case <-ctx.Done():
		c.mutex.Lock()
		defer c.mutex.Unlock()
		opened.listens = false
		c.leaves(opened)
		return nodelink.AgentDecision{}, false
	}
}

func (c *claudeRequests) hooked(request permissionRequest) *claudeRequest {
	identity := request.identity()
	c.mutex.Lock()
	defer c.mutex.Unlock()
	opened := c.find(identity, func(known *claudeRequest) bool { return !known.isHooked })
	if opened == nil {
		if at := slices.IndexFunc(c.settled, identity.matches); at >= 0 {
			c.settled = slices.Delete(c.settled, at, at+1)
			return nil
		}
		opened = c.add(request, identity)
	}
	if !opened.isRinging {
		opened.asked = c.asking(request)
	}
	opened.isHooked, opened.listens = true, true
	return opened
}

func (c *claudeRequests) find(identity claudeIdentity, fits func(known *claudeRequest) bool) *claudeRequest {
	at := slices.IndexFunc(c.open, func(known *claudeRequest) bool { return !known.isDecided && known.matches(identity) && fits(known) })
	if at < 0 {
		return nil
	}
	return c.open[at]
}

func (c *claudeRequests) add(request permissionRequest, identity claudeIdentity) *claudeRequest {
	ctx, withdraw := context.WithCancel(context.Background())
	opened := &claudeRequest{claudeIdentity: identity, asked: c.asking(request), context: ctx, withdraw: withdraw, decided: make(chan struct{})}
	c.open = append(c.open, opened)
	return opened
}

func (c *claudeRequests) knows(helpers *claudeHelpers) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.helpers = helpers
}

func (c *claudeRequests) awaitsName(ctx context.Context, request permissionRequest) {
	c.mutex.Lock()
	helpers := c.helpers
	c.mutex.Unlock()
	if helpers != nil {
		helpers.awaits(ctx, request.AgentID)
	}
}

func (c *claudeRequests) asking(request permissionRequest) asking {
	asked := claudeAsking(request)
	if c.helpers != nil {
		asked.helper = c.helpers.asking(request.AgentID, request.AgentType, request.UseID)
	}
	return asked
}

func (c *claudeRequests) remove(done *claudeRequest) {
	c.open = slices.DeleteFunc(c.open, func(known *claudeRequest) bool { return known == done })
	done.withdraw()
}

func (c *claudeRequests) rings(opened *claudeRequest) {
	c.mutex.Lock()
	isOver := opened.isRinging || opened.context.Err() != nil
	opened.isRinging = true
	asked := opened.asked
	c.mutex.Unlock()
	if isOver {
		return
	}
	decision := nodelink.AgentDecision{Allowed: true}
	if !c.wasSigned(opened.claudeIdentity) {
		decision = c.consent(opened.context, asked)
	}
	c.mutex.Lock()
	opened.decision, opened.isDecided = decision, true
	close(opened.decided)
	hearsIt := opened.listens && opened.call != nil
	c.mutex.Unlock()
	if hearsIt {
		time.AfterFunc(c.patience, func() { c.settles(opened) })
		return
	}
	c.settles(opened)
}

func (c *claudeRequests) settles(decided *claudeRequest) {
	c.mutex.Lock()
	call := decided.call
	decided.call = nil
	c.remove(decided)
	if call != nil && !decided.isHooked {
		c.settled = append(c.settled, decided.claudeIdentity)
		c.settled = c.settled[max(0, len(c.settled)-mostSettled):]
	}
	c.mutex.Unlock()
	if call != nil {
		call.answer(decided.decision)
	}
}

func (c *claudeRequests) withdraws(callID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	at := slices.IndexFunc(c.open, func(known *claudeRequest) bool { return known.call != nil && known.call.id == callID })
	if at < 0 {
		return
	}
	withdrawn := c.open[at]
	withdrawn.call = nil
	if withdrawn.isDecided {
		c.remove(withdrawn)
		return
	}
	at = slices.IndexFunc(c.open, func(known *claudeRequest) bool {
		return known.isDecided && known.call != nil && known.digest == withdrawn.digest
	})
	if at >= 0 {
		crossed := c.open[at]
		withdrawn.call, crossed.call = crossed.call, nil
		c.remove(crossed)
		return
	}
	c.leaves(withdrawn)
}

func (c *claudeRequests) leaves(left *claudeRequest) {
	if left.call == nil && !left.listens && !left.isDecided {
		c.remove(left)
	}
}

func (c *claudeRequests) close() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	for _, left := range c.open {
		left.withdraw()
	}
	c.open = nil
}
