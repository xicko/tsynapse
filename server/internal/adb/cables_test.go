package adb

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	cableSerial = "0123456789ABCDEF"
	askedOnce   = `desk run cable:1 ["shell" "nc" "-w" "3" "100.64.0.1" "7420"]`
	askedForID  = `desk run cable:1 ["shell" "id"]`
)

var (
	withoutPort = core.Device{ID: phone.ID, OS: "android", Address: phone.Address, Online: true}
	someID      = map[string]any{"arguments": []string{"shell", "id"}}
)

func pluggedAs(cable string) nodelink.ADBDevice {
	return nodelink.ADBDevice{Serial: cableSerial, State: stateReady, Cable: cable}
}

func wordIn(t *testing.T, input string) string {
	t.Helper()
	request, err := http.ReadRequest(bufio.NewReader(strings.NewReader(input)))
	if err != nil {
		t.Error(err)
		return ""
	}
	defer func() { _ = request.Body.Close() }()
	var body struct{ Word string }
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil || request.Method != http.MethodPost || request.URL.Path != "/api/v1"+proofPath {
		t.Errorf("the phone sends %s %s, %v", request.Method, request.URL, err)
	}
	return body.Word
}

func says(service *Service, deviceID, word string) error {
	input := &ProveCableInput{}
	input.Body.Word = word
	_, err := service.hearProof(identity.WithCaller(context.Background(), identity.Caller{DeviceID: deviceID}), input)
	return err
}

func plugIn(t *testing.T, devices []core.Device, calls func(service *Service, word string)) (*Service, *fakeNode, *fakeNodes) {
	t.Helper()
	node := listing(pluggedAs("1"))
	service, _, nodes := newService(map[string]*fakeNode{"desk": node}, devices...)
	service.UseHubAddresses(func() []string { return []string{"http://100.64.0.1:7420"} })
	node.run = func(_ context.Context, request nodelink.ADBRun) (nodelink.ADBResult, error) {
		if slices.Contains(request.Arguments, "nc") {
			calls(service, wordIn(t, request.Input))
		}
		return nodelink.ADBResult{Output: "ok"}, nil
	}
	return service, node, nodes
}

func honestly(service *Service, word string) {
	_ = says(service, phone.ID, word)
}

func TestAPhoneThatProvedItselfOnACableNeedsNoPort(t *testing.T) {
	t.Parallel()
	guessed := phone
	guessed.ADBGuessed = true
	for name, device := range map[string]core.Device{"no port": withoutPort, "a port that was only tried": guessed} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			service, _, nodes := plugIn(t, []core.Device{device}, honestly)
			api := coretest.Serve(t, service, coretest.Caller)
			response := api.Post("/devices/phone/adb/connect")
			coretest.WantStatus(t, response.Code, http.StatusOK)
			want := ADBConnection{DeviceID: phone.ID, NodeID: "desk", Serial: cableSerial, State: stateReady, Cable: true}
			if got := coretest.Decode[ADBConnection](t, response.Body.Bytes()); got != want {
				t.Fatalf("connection = %+v, want %+v", got, want)
			}
			coretest.WantStatus(t, api.Post("/devices/phone/adb/commands", someID).Code, http.StatusOK)
			coretest.WantStatus(t, api.Post("/devices/phone/adb/input", map[string]any{"kind": "text", "text": "a secret"}).Code, http.StatusNoContent)
			coretest.WantStatus(t, api.Post("/devices/phone/adb/unlock", map[string]any{"pin": "2580"}).Code, http.StatusNoContent)
			if ready, err := service.ReadyForScreen(t.Context(), phone.ID); err != nil || ready.Serial != "cable:1" {
				t.Fatalf("the screen goes to %+v, %v", ready, err)
			}
			calls := nodes.calls()
			if len(calls) != 4 || calls[0] != askedOnce || calls[1] != askedForID {
				t.Fatalf("calls = %q, want one question to the phone and then the commands", calls)
			}
		})
	}
}

func TestACableCountsOnlyForThePhoneThatTailscaleNames(t *testing.T) {
	t.Parallel()
	other, computer := withoutPort, withoutPort
	other.ID, computer.ID, computer.OS = "other", "computer", "linux"
	for name, calls := range map[string]func(service *Service, word string){
		"another phone calls":    func(service *Service, word string) { _ = says(service, other.ID, word) },
		"a computer calls":       func(service *Service, word string) { _ = says(service, computer.ID, word) },
		"an unknown one calls":   func(service *Service, word string) { _ = says(service, "nobody", word) },
		"one without a name":     func(service *Service, word string) { _ = says(service, "", word) },
		"the word is another":    func(service *Service, word string) { _ = says(service, phone.ID, word+"A") },
		"the phone says no word": func(*Service, string) {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			service, _, nodes := plugIn(t, []core.Device{withoutPort, other, computer}, calls)
			api := coretest.Serve(t, service, coretest.Caller)
			for range 2 {
				wantProblem(t, api.Post("/devices/phone/adb/unlock", map[string]any{"pin": "2580"}), noPort)
			}
			if got := nodes.calls(); !slices.Equal(got, []string{askedOnce}) {
				t.Fatalf("calls = %q, want only one question to the phone", got)
			}
		})
	}
}

func TestAWordCountsOnceAndNotAfterItsTime(t *testing.T) {
	t.Parallel()
	var words []string
	service, _, _ := plugIn(t, []core.Device{withoutPort}, func(service *Service, word string) {
		words = append(words, word)
		if err := says(service, "nobody", word); err != nil {
			t.Error(err)
		}
		if says(service, phone.ID, word) == nil {
			t.Error("the word counted twice")
		}
	})
	at := plug{nodeID: "desk", serial: cableSerial, cable: "1"}
	if deviceID := service.ownerOf(t.Context(), at); deviceID != "" {
		t.Fatalf("the phone is %q", deviceID)
	}
	word, _ := service.cables.expect()
	service.cables.forget(word)
	for _, late := range append(words, word) {
		if says(service, phone.ID, late) == nil {
			t.Fatal("a word counted after its time")
		}
	}
}

func TestWhoeverComesToTheCableNextIsAskedAgain(t *testing.T) {
	t.Parallel()
	owner := phone.ID
	service, node, nodes := plugIn(t, []core.Device{withoutPort}, func(service *Service, word string) { _ = says(service, owner, word) })
	api := coretest.Serve(t, service, coretest.Caller)
	again := strings.ReplaceAll(askedOnce, "cable:1", "cable:2")
	coretest.WantStatus(t, api.Post("/devices/phone/adb/commands", someID).Code, http.StatusOK)
	owner, node.devices = "a stranger", []nodelink.ADBDevice{pluggedAs("2")}
	nodes.forget()
	wantProblem(t, api.Post("/devices/phone/adb/commands", someID), noPort)
	if got := nodes.calls(); !slices.Equal(got, []string{again}) {
		t.Fatalf("calls = %q, want only a question to the stranger", got)
	}
	owner, node.devices = phone.ID, nil
	wantProblem(t, api.Post("/devices/phone/adb/commands", someID), noPort)
	node.devices = []nodelink.ADBDevice{pluggedAs("2")}
	coretest.WantStatus(t, api.Post("/devices/phone/adb/commands", someID).Code, http.StatusOK)
	service.dependencies.Now = func() time.Time { return time.Now().Add(proofLasts) }
	nodes.forget()
	coretest.WantStatus(t, api.Post("/devices/phone/adb/commands", someID).Code, http.StatusOK)
	if got := nodes.calls(); !slices.Equal(got, []string{again, strings.ReplaceAll(askedForID, "cable:1", "cable:2")}) {
		t.Fatalf("calls = %q, want another question after an hour", got)
	}
}

func TestANodeThatLinksAgainHasToProveItsCables(t *testing.T) {
	t.Parallel()
	owner := phone.ID
	service, _, nodes := plugIn(t, []core.Device{withoutPort}, func(service *Service, word string) { _ = says(service, owner, word) })
	api := coretest.Serve(t, service, coretest.Caller)
	coretest.WantStatus(t, api.Post("/devices/phone/adb/commands", someID).Code, http.StatusOK)
	service.NodeChanged(t.Context(), "laptop", nil)
	nodes.forget()
	coretest.WantStatus(t, api.Post("/devices/phone/adb/commands", someID).Code, http.StatusOK)
	if got := nodes.calls(); !slices.Equal(got, []string{askedForID}) {
		t.Fatalf("calls = %q, want no question because another node linked", got)
	}
	owner = "a stranger"
	service.NodeChanged(t.Context(), "desk", nil)
	nodes.forget()
	wantProblem(t, api.Post("/devices/phone/adb/commands", someID), noPort)
	if got := nodes.calls(); !slices.Equal(got, []string{askedOnce}) {
		t.Fatalf("calls = %q, want only a question to whoever has the same number now", got)
	}
}

func TestAProofOfALinkThatBrokeCountsForNothing(t *testing.T) {
	t.Parallel()
	service, node, _ := plugIn(t, []core.Device{withoutPort}, honestly)
	answer := node.run
	node.run = func(ctx context.Context, request nodelink.ADBRun) (nodelink.ADBResult, error) {
		_, _ = answer(ctx, request)
		return nodelink.ADBResult{}, nodelink.ErrDisconnected
	}
	at := plug{nodeID: "desk", serial: cableSerial, cable: "1"}
	if deviceID := service.ownerOf(t.Context(), at); deviceID != "" {
		t.Fatalf("the phone is %q", deviceID)
	}
	node.run = answer
	if deviceID := service.ownerOf(t.Context(), at); deviceID != phone.ID {
		t.Fatalf("the phone is %q, and nobody asked again", deviceID)
	}
}

func TestTheCableIsUsedBeforeAKnownPortOnceThePhoneProvedItself(t *testing.T) {
	t.Parallel()
	const overTailscale = `desk run ` + phoneSerial + ` ["shell" "id"]`
	service, node, nodes := plugIn(t, []core.Device{phone}, honestly)
	node.devices = append(node.devices, inState(stateReady))
	api := coretest.Serve(t, service, coretest.Caller)
	use := func(want string) {
		t.Helper()
		nodes.forget()
		coretest.WantStatus(t, api.Post("/devices/phone/adb/commands", someID).Code, http.StatusOK)
		if got := nodes.calls(); !slices.Contains(got, want) {
			t.Fatalf("calls = %q, want %q", got, want)
		}
	}
	use(overTailscale)
	service.ownerOf(t.Context(), plug{nodeID: "desk", serial: cableSerial, cable: "1"})
	use(askedForID)
	listed := coretest.Decode[ADBConnectionList](t, api.Get("/adb/connections").Body.Bytes()).Items
	if len(listed) != 2 || !listed[0].Cable || listed[0].DeviceID != phone.ID || listed[1].Cable {
		t.Fatalf("connections = %+v, want the cable first", listed)
	}
	node.devices = []nodelink.ADBDevice{inState(stateReady)}
	use(overTailscale)
}

type slowTailscale struct{}

func (slowTailscale) Resolve(ctx context.Context, address string) (identity.Caller, error) {
	select {
	case <-ctx.Done():
		return identity.Caller{}, ctx.Err()
	case <-time.After(50 * time.Millisecond):
	}
	if from, err := netip.ParseAddrPort(address); err != nil || !from.Addr().IsLoopback() {
		return identity.Caller{}, identity.ErrUnknownPeer
	}
	return identity.Caller{Login: "me@example.com", DeviceID: phone.ID}, nil
}

func TestAPhoneThatHangsUpAfterItsWordIsStillHeard(t *testing.T) {
	t.Parallel()
	service, node, _ := plugIn(t, []core.Device{withoutPort}, honestly)
	handler, _ := httpx.NewRouter(httpx.Options{
		Logger: slog.New(slog.DiscardHandler), Resolver: slowTailscale{}, Policy: identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"127.0.0.1"}, Modules: []core.Module{service},
	})
	hub := httptest.NewServer(handler)
	t.Cleanup(hub.Close)
	service.UseHubAddresses(func() []string { return []string{hub.URL} })
	var answer string
	node.run = func(ctx context.Context, request nodelink.ADBRun) (nodelink.ADBResult, error) {
		connection, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(request.Arguments[4], request.Arguments[5]))
		if err != nil {
			return nodelink.ADBResult{}, err
		}
		defer func() { _ = connection.Close() }()
		if _, err := io.WriteString(connection, request.Input); err != nil {
			return nodelink.ADBResult{}, err
		}
		if half, isTCP := connection.(*net.TCPConn); isTCP {
			_ = half.CloseWrite()
		}
		printed, err := io.ReadAll(connection)
		answer = string(printed)
		return nodelink.ADBResult{Output: answer}, err
	}
	if at, isIn := service.pluggedIn(t.Context(), withoutPort); !isIn || at.serial != cableSerial {
		t.Fatalf("the phone was not heard, the hub answered %q", answer)
	}
}
