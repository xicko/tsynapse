package devices

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	otherPhoneID    = "n8"
	otherComputerID = "n9"
	otherAddress    = "100.64.0.9"
)

func newOffice(t *testing.T) *bench {
	t.Helper()
	return newBench(t, phone(), server(),
		ofOther(peerOf(otherPhoneID, "phone-of-you", "android", "100.64.0.8")),
		ofOther(peerOf(otherComputerID, "desk-of-you", "windows", otherAddress)),
	)
}

func TestOnlyADeviceOfALoginThatMayNotCallBelongsToAnother(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), tagged(server(), "tag:server"), ofOther(peerOf(otherPhoneID, "phone-of-you", "android", "100.64.0.8")))
	want := map[string]bool{laptopID: false, phoneID: false, serverID: false, otherPhoneID: true}
	for deviceID, belongs := range want {
		found, err := bench.service.Find(t.Context(), deviceID)
		if err != nil || found.BelongsToOther != belongs || bench.device(deviceID).BelongsToOther != belongs {
			t.Errorf("%s belongs to another = %v, %v, want %v", deviceID, found.BelongsToOther, err, belongs)
		}
	}
	bench.Dependencies.Config.AllowedLogins = append(bench.Dependencies.Config.AllowedLogins, "you@example.com")
	bench.start()
	if bench.device(otherPhoneID).BelongsToOther {
		t.Error("a device of the second login of this hub belongs to another")
	}
	bench.Dependencies.Config = config.Hub{Environment: config.Development}
	bench.start()
	if bench.device(otherPhoneID).BelongsToOther {
		t.Error("a hub for development, which has no logins, takes a device for one of another")
	}
}

func TestTheUsualPortOfAnotherPersonIsNotTried(t *testing.T) {
	t.Parallel()
	bench := newOffice(t)
	const theirs = "100.64.0.8:5555"
	bench.checkPorts(phoneADB, theirs)
	if !slices.Equal(bench.tried, []string{phoneADB}) {
		t.Fatalf("tried %q, want only the own phone", bench.tried)
	}

	bench.Dependencies.Config.AllowedLogins = append(bench.Dependencies.Config.AllowedLogins, "you@example.com")
	bench.start()
	bench.checkPorts(theirs)
	if found := bench.device(otherPhoneID).FoundADBPort; found == nil || found.Port != usualADBPort {
		t.Fatalf("found = %+v, want the usual port of an allowed login", found)
	}
	bench.Dependencies.Config.AllowedLogins = bench.Dependencies.Config.AllowedLogins[:1]
	bench.start()
	bench.checkPorts(theirs)
	if found := bench.device(otherPhoneID).FoundADBPort; found != nil || slices.Contains(bench.tried, theirs) {
		t.Fatalf("found = %+v after trying %q, want the port forgotten without a try", found, bench.tried)
	}

	bench.change(otherPhoneID, map[string]any{"adbPort": 6000})
	if typed, err := bench.service.Find(t.Context(), otherPhoneID); err != nil || typed.ADBPort != 6000 {
		t.Fatalf("the port that is used = %d, %v, want the typed one", typed.ADBPort, err)
	}
}

func TestNobodyLooksForTheCardOfAnotherPerson(t *testing.T) {
	t.Parallel()
	street := newNeighbours(t, func(string) *nodelink.WakeCard { return nil })
	street.sync(phone(), server(), ofOther(peerOf(otherComputerID, "desk-of-you", "windows", otherAddress)))
	street.ask(serverID+" 100.64.0.1", laptopID+" "+serverAddress)

	street.Tailnet.Endpoints = map[string][]string{
		serverAddress: {"192.168.0.40:41641"},
		otherAddress:  {"192.168.0.41:41641"},
	}
	caller := coretest.Caller
	caller.DeviceID = phoneID
	street.asPhone(caller)
	if sought := street.sought(); len(sought) != 1 || sought[0].DeviceID != serverID {
		t.Fatalf("sought = %+v, want only the own server", sought)
	}
}

func TestAComputerOfAnotherPersonIsWokenWithATypedAddress(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), offline(ofOther(server())))
	wakes := &sentWakes{}
	bench.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityWake: {laptopID}}
	bench.Nodes.Handlers[nodelink.MethodWakeSend] = func(nodeID string, parameters any) (any, error) {
		wakes.add(nodeID, parameters.(nodelink.WakeSend).MACAddress)
		return nil, nil
	}
	bench.change(serverID, map[string]any{"macAddress": serverMAC})
	bench.wake(http.StatusAccepted)
	if got := wakes.take(); !slices.Equal(got, []string{laptopID + " " + serverMAC}) {
		t.Fatalf("sent = %q", got)
	}
}
