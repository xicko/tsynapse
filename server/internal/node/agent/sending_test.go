//go:build darwin || linux

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/send"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

var sendQuestion = nodelink.AgentCrewQuestion{Title: "Send a file", Text: "file: out/report.pdf\nsize: 6 B\ndevice: pocket (android)"}

type carried struct {
	mutex   sync.Mutex
	bundles []send.Bundle
	way     send.Way
	why     string
	err     error
}

func (c *carried) carry(_ context.Context, bundle send.Bundle) (send.Way, string, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.bundles = append(c.bundles, bundle)
	return c.way, c.why, c.err
}

func (c *carried) all() []send.Bundle {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.bundles
}

type sendingBench struct {
	*bench
	carried *carried
	asked   chan nodelink.DeviceSendAsk
}

func newSendingBench(t *testing.T, way send.Way, err error, isAllowed bool) sendingBench {
	t.Helper()
	b := sendingBench{carried: &carried{way: way, err: err}, asked: make(chan nodelink.DeviceSendAsk, 4)}
	b.bench = startBench(t, func(executor *Executor) { executor.carry = b.carried.carry })
	out := filepath.Join(b.computer.Folder("app"), "out")
	if err := errors.Join(os.MkdirAll(out, 0o700), os.WriteFile(filepath.Join(out, "report.pdf"), []byte("report"), 0o600)); err != nil {
		t.Fatal(err)
	}
	b.hub.set(func() {
		b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Allowed: isAllowed, Reason: "not now"}, nil
		}
		b.hub.crew = func(_ context.Context, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
			var wanted nodelink.DeviceSendAsk
			if err := json.Unmarshal(ask.Arguments, &wanted); err != nil {
				return nodelink.AgentCrewAnswer{}, err
			}
			b.asked <- wanted
			if ask.ApprovalID == "" {
				return nodelink.AgentCrewAnswer{Question: &sendQuestion}, nil
			}
			return nodelink.AgentCrewAnswer{Recipient: &nodelink.AgentRecipient{ID: "n4", Name: "pocket"}}, nil
		}
	})
	return b
}

func TestAnAgentSendsAFileAfterTheYes(t *testing.T) {
	t.Parallel()
	for provider, policy := range map[string]string{"claude": policyAuto, "codex": policyAsk} {
		b := newSendingBench(t, send.Through, nil, true)
		sessionID := b.startWithDevices(provider, policy, `crew send_file {"path":"out/report.pdf","device":"pocket"}`)
		b.waitForText(sessionID, "answered: out/report.pdf is on the hub, and pocket fetches it when it is on.")
		if wanted := until.Received(t, b.asked); wanted != (nodelink.DeviceSendAsk{Device: "pocket", Path: "out/report.pdf", SizeBytes: 6}) {
			t.Errorf("%s: the hub is asked %+v", provider, wanted)
		}
		if asked := b.hub.requests(); len(asked) != 1 || asked[0].Summary != sendQuestion.Text {
			t.Errorf("%s: the owner is asked %+v", provider, asked)
		}
		sent := b.carried.all()
		if len(sent) != 1 || sent[0].IsGroup() || sent[0].Parcels[0].Recipient.ID != "n4" || sent[0].Parcels[0].Again {
			t.Errorf("%s: sent %+v", provider, sent)
		}
	}
}

func TestAnAgentHearsWhyAFileIsNotTaken(t *testing.T) {
	t.Parallel()
	b := newSendingBench(t, send.Through, nil, true)
	b.carried.why = "it has no room for this file"
	sessionID := b.startWithDevices("claude", policyAuto, `crew send_file {"path":"out/report.pdf","device":"pocket"}`)
	b.waitForText(sessionID, "answered: out/report.pdf is on the hub, but pocket cannot take it now: it has no room for this file. It is fetched when that is over.")
}

func TestAnAgentSendsAFolder(t *testing.T) {
	t.Parallel()
	b := newSendingBench(t, send.Direct, nil, true)
	sessionID := b.startWithDevices("claude", policyAuto, `crew send_file {"path":"out","device":"pocket","again":true}`)
	b.waitForText(sessionID, "answered: out is on pocket now.")
	if wanted := until.Received(t, b.asked); wanted.Files != 1 || wanted.Path != "out" || wanted.SizeBytes != 6 {
		t.Errorf("the hub is asked %+v", wanted)
	}
	if sent := b.carried.all(); len(sent) != 1 || !sent[0].IsGroup() || !sent[0].Parcels[0].Again || sent[0].Parcels[0].Recipient.ID != "n4" {
		t.Errorf("sent %+v", sent)
	}
}

func TestWhatIsNotSent(t *testing.T) {
	t.Parallel()
	for name, tried := range map[string]struct {
		path      string
		isAllowed bool
		err       error
		want      string
		asks      int
	}{
		"outside the folder": {"../../elsewhere", true, nil, "failed: " + errOutside.Error(), 0},
		"a parent":           {"..", true, nil, "failed: " + errOutside.Error(), 0},
		"after a no":         {"out/report.pdf", false, nil, "failed: This request was denied: not now", 1},
		"without the hub":    {"out/report.pdf", true, errors.New("the hub is away"), "failed: out/report.pdf did not reach pocket: the hub is away", 2},
	} {
		b := newSendingBench(t, "", tried.err, tried.isAllowed)
		sessionID := b.startWithDevices("claude", policyAuto, `crew send_file {"path":"`+tried.path+`","device":"pocket"}`)
		b.waitFor(sessionID, name, func(event nodelink.AgentEvent) bool { return strings.Contains(event.Text, tried.want) })
		if len(b.asked) != tried.asks || tried.err == nil && len(b.carried.all()) != 0 {
			t.Errorf("%s: the hub was asked %d times, sent %+v", name, len(b.asked), b.carried.all())
		}
	}
}
