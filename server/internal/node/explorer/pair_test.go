//go:build unix

package explorer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	attic  = "n1"
	cellar = "n2"
)

type atHome struct{}

func (atHome) Resolve(context.Context, string) (identity.Caller, error) {
	return identity.Caller{DeviceID: attic}, nil
}

func (atHome) HasAddress(context.Context, netip.Addr) (bool, error) { return true, nil }

type parcel struct {
	content chan []byte
}

type pair struct {
	*testing.T

	from *bench
	into *bench

	isNear   atomic.Bool
	isAway   atomic.Bool
	isOlder  atomic.Bool
	pieces   atomic.Int64
	straight atomic.Int64
	refuses  func(visit nodelink.ExplorerVisit) error
	loses    func(visit nodelink.ExplorerVisit) bool

	mutex   sync.Mutex
	visits  []nodelink.ExplorerVisit
	parcels map[string]parcel
}

func newPair(t *testing.T) *pair {
	t.Helper()
	p := &pair{T: t, from: newBench(t), into: newBench(t), parcels: map[string]parcel{}, refuses: func(nodelink.ExplorerVisit) error { return nil }, loses: func(nodelink.ExplorerVisit) bool { return false }}
	var hub node.Caller = p
	p.from.executor.hub.Store(&hub)
	p.from.executor.sender = newSender(p.toHub, p.from.executor.logger)
	p.into.executor.sender = newSender(p.toHub, p.into.executor.logger)
	p.from.executor.reach = p.reach
	p.into.executor.doorway = p.into.executor.newDoorway(atHome{})
	return p
}

func (p *pair) toHub(ctx context.Context, call node.Call) (*http.Response, error) {
	p.mutex.Lock()
	one, isKnown := p.parcels[path.Base(call.Path)]
	p.mutex.Unlock()
	if !isKnown {
		return nil, errors.New("no such ticket")
	}
	answer := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}
	if call.Method == http.MethodPost {
		content, err := io.ReadAll(call.Body)
		one.content <- content
		return answer, err
	}
	select {
	case content := <-one.content:
		answer.Body = io.NopCloser(bytes.NewReader(content))
		return answer, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *pair) reach(address, _ string) (post, error) {
	return func(ctx context.Context, call node.Call) (*http.Response, error) {
		if p.isAway.Load() {
			return nil, errors.New("connection refused")
		}
		body, err := io.ReadAll(call.Body)
		if err != nil {
			return nil, err
		}
		request, err := http.NewRequestWithContext(ctx, call.Method, address+"/api/v1"+call.Path, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		request.Header, request.ContentLength = call.Header, call.Length
		p.straight.Add(1)
		answer, err := (&http.Client{Timeout: time.Minute}).Do(request)
		if err != nil {
			return nil, err
		}
		line, _, _ := bytes.Cut(body, []byte("\n"))
		var visit nodelink.ExplorerVisit
		if err := json.Unmarshal(line, &visit); err != nil || p.loses(visit) {
			return nil, errors.Join(errors.New("connection reset"), err, answer.Body.Close())
		}
		return answer, nil
	}, nil
}

func (p *pair) Call(ctx context.Context, _ string, parameters, result any) error {
	if p.isAway.Load() {
		return nodelink.ErrDisconnected
	}
	answer, err := p.answer(ctx, parameters)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(answer)
	if err != nil || result == nil {
		return err
	}
	return json.Unmarshal(encoded, result)
}

func (p *pair) answer(ctx context.Context, parameters any) (any, error) {
	switch asked := parameters.(type) {
	case nodelink.ExplorerMeet:
		if !p.isNear.Load() {
			return nil, errSilentThere
		}
		opened, err := p.asks(ctx, nodelink.MethodExplorerDoor, nodelink.ExplorerDoor{Guest: asked.Guest, SenderID: attic, Address: netip.MustParseAddr("127.0.0.1")})
		if err != nil {
			return nil, err
		}
		door, _ := opened.(nodelink.ExplorerOpenDoor)
		return nodelink.ExplorerMet{ComputerURL: fmt.Sprintf("http://127.0.0.1:%d", door.Port), SenderKey: door.SenderKey, ReceiverKey: door.ReceiverKey}, nil
	case nodelink.ExplorerRelay:
		p.mutex.Lock()
		defer p.mutex.Unlock()
		ticket := fmt.Sprint("ticket", len(p.parcels))
		p.parcels[ticket] = parcel{content: make(chan []byte, 1)}
		p.pieces.Add(1)
		return nodelink.ExplorerTicket{Ticket: ticket}, nil
	case nodelink.ExplorerThere:
		if err := p.refuses(asked.Visit); err != nil {
			return nil, err
		}
		p.mutex.Lock()
		p.visits = append(p.visits, asked.Visit)
		p.mutex.Unlock()
		asked.Visit.SenderID = attic
		tellsLess := p.isOlder.Load() && asked.Visit.Do != nodelink.VisitLook
		if tellsLess && asked.Visit.Do == nodelink.VisitPut {
			asked.Visit.Name = ""
		}
		seen, err := p.asks(ctx, nodelink.MethodExplorerVisit, asked.Visit)
		if tellsLess && err == nil {
			seen = nodelink.ExplorerSeen{}
		}
		if p.loses(asked.Visit) {
			return nil, errSilentThere
		}
		return seen, err
	default:
		return struct{}{}, nil
	}
}

func (p *pair) asks(ctx context.Context, method string, asked any) (any, error) {
	body, err := json.Marshal(asked)
	if err != nil {
		return nil, err
	}
	return p.into.executor.Handlers(nil)[method](ctx, body, nil)
}

func (p *pair) sends(kind string, paths ...string) nodelink.ExplorerJob {
	p.Helper()
	return p.sendsTo("Backup", kind, paths...)
}

func (p *pair) sendsTo(folder, kind string, paths ...string) nodelink.ExplorerJob {
	p.Helper()
	key := fmt.Sprint(kind, paths)
	guest, err := ask[nodelink.ExplorerGuest](p.into, nodelink.MethodExplorerAdmit, nodelink.ExplorerAdmit{SenderID: attic, Key: key, To: home(folder)})
	if err != nil {
		p.Fatal(err)
	}
	to := home(folder)
	asked := nodelink.ExplorerSending{ExplorerNewJob: nodelink.ExplorerNewJob{Key: key, Kind: kind, To: &to, WhenThere: thereAsk}, Host: nodelink.ExplorerHost{DeviceID: cellar, Guest: guest}}
	for _, one := range paths {
		asked.Items = append(asked.Items, home(one))
	}
	told, err := ask[nodelink.ExplorerJob](p.from, nodelink.MethodExplorerSend, asked)
	if err != nil {
		p.Fatal(err)
	}
	return told
}

func (p *pair) fill(name string, size int) []byte {
	p.Helper()
	content := bytes.Repeat([]byte("0123456789abcde\n"), size/16+1)[:size]
	if err := os.WriteFile(filepath.Join(p.from.home, name), content, 0o640); err != nil {
		p.Fatal(err)
	}
	return content
}

func (p *pair) wantNoGuest(what string) {
	p.Helper()
	until.True(p.T, what+": no permit is left", func() bool { return len(p.into.executor.guests.list()) == 0 })
}

func (p *pair) visited() string {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	told := []string{}
	for _, one := range p.visits {
		told = append(told, strings.TrimSuffix(one.Do+" "+path.Join(one.Folder, one.Name), " "))
	}
	return strings.Join(told, ", ")
}
