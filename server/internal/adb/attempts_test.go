package adb

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var deviceRequests = map[string]func(*Service, context.Context) error{
	"connect": func(service *Service, ctx context.Context) error {
		_, err := service.connectDevice(ctx, &PathInput{DeviceID: phone.ID})
		return err
	},
	"command": func(service *Service, ctx context.Context) error {
		input := &RunADBInput{PathInput: PathInput{DeviceID: phone.ID}}
		input.Body.Arguments = []string{"get-state"}
		_, err := service.run(ctx, input)
		return err
	},
}

func TestNoNodeIsCalledOnceTheCallerHasLeft(t *testing.T) {
	t.Parallel()
	for name, request := range deviceRequests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, leave := context.WithCancel(t.Context())
			defer leave()
			slow := listing()
			slow.connect = func(ctx context.Context, _ string) (nodelink.ADBDevice, error) {
				leave()
				return nodelink.ADBDevice{}, hang(ctx)
			}
			service, _, nodes := newService(map[string]*fakeNode{"a": slow, "b": listing().connectsAs("device")}, phone)
			if err := request(service, ctx); err == nil {
				t.Fatal("the request succeeded without its caller")
			}
			if got, want := nodes.calls(), []string{"a connect " + phoneSerial}; !slices.Equal(got, want) {
				t.Fatalf("calls = %q, want %q", got, want)
			}
		})
	}
}

func TestACommandIsNotSentWhenTheCallerLeftWhileConnecting(t *testing.T) {
	t.Parallel()
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	node := listing()
	node.connect = func(_ context.Context, serial string) (nodelink.ADBDevice, error) {
		leave()
		return nodelink.ADBDevice{Serial: serial, State: "device"}, nil
	}
	service, _, nodes := newService(map[string]*fakeNode{"a": node}, phone)
	if err := deviceRequests["command"](service, ctx); err == nil {
		t.Fatal("the command succeeded without its caller")
	}
	if got, want := nodes.calls(), []string{"a connect " + phoneSerial}; !slices.Equal(got, want) {
		t.Fatalf("calls = %q, want %q", got, want)
	}
}

func TestANodeThatNeverConnectsLeavesTimeForTheOthers(t *testing.T) {
	t.Parallel()
	for path, body := range map[string]map[string]any{
		"connect":  {},
		"commands": {"arguments": []string{"get-state"}},
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				nodes := map[string]*fakeNode{"z": listing().connectsAs("device")}
				for _, nodeID := range []string{"a", "b", "c", "d"} {
					stuck := listing()
					stuck.connect = func(ctx context.Context, _ string) (nodelink.ADBDevice, error) {
						return nodelink.ADBDevice{}, hang(ctx)
					}
					nodes[nodeID] = stuck
				}
				api, _, _ := serve(t, nodes, phone)
				started := time.Now()
				response := api.Post("/devices/phone/adb/"+path, body)
				coretest.WantStatus(t, response.Code, http.StatusOK)
				if got := coretest.Decode[ADBConnection](t, response.Body.Bytes()).NodeID; got != "z" {
					t.Errorf("node = %q, want z", got)
				}
				if elapsed := time.Since(started); elapsed >= connectTimeout {
					t.Errorf("the answer took %s", elapsed)
				}
			})
		})
	}
}
