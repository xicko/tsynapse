package adb

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	hubNode  = "z-server"
	nearNode = "m-desk"
	farNode  = "a-laptop"
)

type orderBench struct {
	*testing.T
	service *Service
	nodes   *fakeNodes
}

func withOrder(t *testing.T, allowed []string, nodes map[string]*fakeNode, check func(bench orderBench)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		service, fixture, fake := newService(nodes, phone)
		fixture.Places.Hub = hubNode
		fixture.Places.Near = map[string][]string{phone.ID: {nearNode}}
		for _, nodeID := range allowed {
			service.learn(t.Context(), phone.ID, nodeID, stateReady)
		}
		check(orderBench{T: t, service: service, nodes: fake})
	})
}

func (b orderBench) command(want string) {
	b.Helper()
	input := &RunADBInput{PathInput: PathInput{DeviceID: phone.ID}}
	input.Body.Arguments = []string{"get-state"}
	result, err := b.service.run(b.Context(), input)
	if err != nil {
		b.Fatal(err)
	}
	if result.Body.NodeID != want {
		b.Fatalf("the command ran on %s, want %s", result.Body.NodeID, want)
	}
}

func (b orderBench) wantConnects(want ...string) {
	b.Helper()
	var got []string
	for _, call := range b.nodes.calls() {
		if nodeID, isConnect := strings.CutSuffix(call, " connect "+phoneSerial); isConnect {
			got = append(got, nodeID)
		}
	}
	if !slices.Equal(got, want) {
		b.Fatalf("connected on %q, want %q", got, want)
	}
	b.nodes.forget()
}

func ready() *fakeNode {
	return listing(inState(stateReady))
}

func after(node *fakeNode, pause time.Duration) *fakeNode {
	node.list = func(ctx context.Context) error {
		select {
		case <-time.After(pause):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return node
}

var everyone = []string{hubNode, nearNode, farNode}

func TestTheComputerOfTheHubComesFirst(t *testing.T) {
	t.Parallel()
	nodes := map[string]*fakeNode{hubNode: after(ready(), 500*time.Millisecond), nearNode: ready(), farNode: ready()}
	withOrder(t, everyone, nodes, func(bench orderBench) {
		bench.command(hubNode)
		listed, err := bench.service.connections(bench.Context(), nodelink.ADBList{})
		if err != nil || len(listed) != 3 || listed[0].NodeID != hubNode || listed[1].NodeID != nearNode || listed[2].NodeID != farNode {
			t.Fatalf("connections = %+v, %v", listed, err)
		}
	})
}

func TestAComputerAtTheSamePlaceComesSecond(t *testing.T) {
	t.Parallel()
	withOrder(t, everyone, map[string]*fakeNode{nearNode: after(ready(), 500*time.Millisecond), farNode: ready()}, func(bench orderBench) {
		bench.command(nearNode)
	})
	withOrder(t, everyone, map[string]*fakeNode{nearNode: listing().connectsAs(stateReady), farNode: listing().connectsAs(stateReady)}, func(bench orderBench) {
		bench.command(nearNode)
		bench.wantConnects(nearNode)
	})
}

func TestAnotherComputerTakesOverAndHandsBack(t *testing.T) {
	t.Parallel()
	hub := listing().connectsAs(stateReady)
	withOrder(t, everyone, map[string]*fakeNode{hubNode: hub, nearNode: ready()}, func(bench orderBench) {
		bench.nodes.unlink(hubNode)
		bench.command(nearNode)
		live, err := bench.service.ReadyForLive(bench.Context(), phone.ID, nil)
		if err != nil || live.NodeID != nearNode {
			bench.Fatalf("live view = %+v, %v", live, err)
		}
		bench.nodes.link(hubNode, hub)
		bench.wantConnects()
		bench.command(hubNode)
		bench.wantConnects(hubNode)
	})
}

func TestABetterComputerThatIsNotAllowedAsksNothing(t *testing.T) {
	t.Parallel()
	withOrder(t, []string{nearNode}, map[string]*fakeNode{hubNode: listing().connectsAs(stateUnauthorized), nearNode: ready()}, func(bench orderBench) {
		for range 3 {
			bench.command(nearNode)
		}
		bench.wantConnects()
	})
	idle := map[string]*fakeNode{hubNode: listing().connectsAs(stateUnauthorized), nearNode: listing().connectsAs(stateReady)}
	withOrder(t, []string{nearNode}, idle, func(bench orderBench) {
		bench.command(nearNode)
		bench.wantConnects(nearNode)
	})
	withOrder(t, []string{nearNode}, map[string]*fakeNode{hubNode: listing(inState(stateUnauthorized)), nearNode: ready()}, func(bench orderBench) {
		bench.command(nearNode)
		listed, err := bench.service.connections(bench.Context(), nodelink.ADBList{})
		if err != nil || len(listed) != 1 || listed[0].NodeID != nearNode {
			bench.Fatalf("connections = %+v, %v, want the one that works", listed, err)
		}
	})
}

func TestAWithdrawnPermissionIsShown(t *testing.T) {
	t.Parallel()
	withOrder(t, []string{nearNode}, map[string]*fakeNode{nearNode: listing(inState(stateUnauthorized))}, func(bench orderBench) {
		listed, err := bench.service.connections(bench.Context(), nodelink.ADBList{})
		if err != nil || len(listed) != 1 || listed[0].State != stateUnauthorized {
			bench.Fatalf("connections = %+v, %v, want the one that asks", listed, err)
		}
	})
}

func TestABetterComputerThatFailsRests(t *testing.T) {
	t.Parallel()
	withOrder(t, everyone, map[string]*fakeNode{hubNode: listing(), nearNode: ready()}, func(bench orderBench) {
		bench.command(nearNode)
		bench.command(nearNode)
		bench.wantConnects(hubNode)
		until.StillAfter(changeRest)
		bench.command(nearNode)
		bench.wantConnects(hubNode)
	})
	stuck := listing()
	stuck.connect = func(ctx context.Context, _ string) (nodelink.ADBDevice, error) {
		return nodelink.ADBDevice{}, hang(ctx)
	}
	withOrder(t, everyone, map[string]*fakeNode{hubNode: stuck, nearNode: ready()}, func(bench orderBench) {
		started := time.Now()
		bench.command(nearNode)
		if waited := time.Since(started); waited > changeTimeout {
			bench.Fatalf("the command waited %s", waited)
		}
	})
	silentHub := listing()
	silentHub.list = hang
	withOrder(t, everyone, map[string]*fakeNode{hubNode: silentHub, nearNode: ready()}, func(bench orderBench) {
		started := time.Now()
		bench.command(nearNode)
		if waited := time.Since(started); waited > betterPatience {
			bench.Fatalf("the command waited %s", waited)
		}
	})
}

func TestNobodyAsksAPhoneThatAllowsAnotherComputer(t *testing.T) {
	t.Parallel()
	nodes := map[string]*fakeNode{hubNode: listing().connectsAs(stateUnauthorized), nearNode: ready()}
	withOrder(t, []string{nearNode}, nodes, func(bench orderBench) {
		startService(bench.T, bench.service)
		until.StillAfter(3 * askInterval)
		bench.wantConnects()
	})
}

func TestAPhoneThatAllowsNobodyIsAskedByTheComputerOfTheHub(t *testing.T) {
	t.Parallel()
	nodes := map[string]*fakeNode{hubNode: listing().connectsAs(stateUnauthorized), farNode: listing().connectsAs(stateUnauthorized)}
	withOrder(t, nil, nodes, func(bench orderBench) {
		startService(bench.T, bench.service)
		until.StillAfter(3 * askInterval)
		bench.wantConnects(hubNode)
	})
}

func TestAnOfflinePhoneIsNotMovedToAnotherComputer(t *testing.T) {
	t.Parallel()
	withOrder(t, everyone, map[string]*fakeNode{hubNode: listing().connectsAs(stateReady), nearNode: ready()}, func(bench orderBench) {
		away := phone
		away.Online = false
		found, _ := targetOf(away)
		if nodeID, err := bench.service.ready(bench.Context(), found); err != nil || nodeID != nearNode {
			bench.Fatalf("ready = %s, %v", nodeID, err)
		}
		bench.wantConnects()
	})
}

func TestTheOrderSurvivesAnUnknownPlace(t *testing.T) {
	t.Parallel()
	service, fixture, _ := newService(map[string]*fakeNode{farNode: ready()}, phone)
	fixture.Places.Err = core.ErrTooEarly
	if order := service.orderFor(t.Context(), phone.ID); order.rankOf(farNode) != elsewhere {
		t.Fatalf("order = %+v", order)
	}
	if nodeID, err := service.ready(t.Context(), target{deviceID: phone.ID, serial: phoneSerial, online: true}); err != nil || nodeID != farNode {
		t.Fatalf("ready = %s, %v", nodeID, err)
	}
}

func TestAScreenComesThroughTheComputerBesideThePhone(t *testing.T) {
	t.Parallel()
	withOrder(t, everyone, map[string]*fakeNode{hubNode: ready(), nearNode: ready(), farNode: ready()}, func(bench orderBench) {
		for _, want := range []string{nearNode, hubNode} {
			shown, err := bench.service.ReadyForScreen(bench.Context(), phone.ID)
			if err != nil || shown.NodeID != want || shown.Serial != phoneSerial {
				bench.Fatalf("screen = %+v, %v, want it on %s", shown, err, want)
			}
			bench.nodes.unlink(nearNode)
		}
		bench.command(hubNode)
	})
}
