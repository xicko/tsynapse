//go:build unix

package adb

import (
	"net"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAPhoneIsPairedWithACodeThatIsInNoArgument(t *testing.T) {
	t.Parallel()
	const code = "012345"
	const failed = "error: protocol fault (couldn't read status message): Success"
	window, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = window.Close() }()
	closed, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil || closed.Close() != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct {
		address net.Addr
		output  string
		answer  nodelink.ADBPaired
		failure nodelink.Code
	}{
		"the right code":                        {address: window.Addr(), output: "Successfully paired to 100.64.0.7:37123 [guid=adb-1A2B-x]", answer: nodelink.ADBPaired{IsPaired: true}},
		"a wrong code":                          {address: window.Addr(), output: failed},
		"an adb that is too old":                {address: window.Addr(), output: "adb: unknown command pair", answer: nodelink.ADBPaired{IsTooOld: true}},
		"a closed window looks the same to adb": {address: closed.Addr(), output: failed, failure: nodelink.CodeUnavailable},
	} {
		phone := adbtest.New(t)
		phone.AnswerPair(test.output)
		address := test.address.String()
		paired, err := call[nodelink.ADBPaired](t.Context(), t, newExecutor(t, phone.Path), nodelink.MethodADBPair, nodelink.ADBPair{Address: address, Code: code})
		if paired != test.answer || (test.failure == "") != (err == nil) || test.failure != "" && !nodelink.HasCode(err, test.failure) {
			t.Errorf("%s gives %+v, %v", name, paired, err)
		}
		if calls := phone.Calls(); !slices.Equal(calls, []string{"pair " + address}) {
			t.Errorf("%s: adb was called with %q", name, calls)
		}
		if codes := phone.Codes(); !slices.Equal(codes, []string{code}) {
			t.Errorf("%s: adb read %q", name, codes)
		}
	}
}

func TestAnAdbThatCannotLeaveOutCablesGetsNoCode(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.Version("1:8.1.0+r23-5ubuntu2")
	paired, err := call[nodelink.ADBPaired](t.Context(), t, newExecutor(t, phone.Path), nodelink.MethodADBPair, nodelink.ADBPair{Address: "100.64.0.7:37123", Code: "123456"})
	if err != nil || paired != (nodelink.ADBPaired{IsTooOld: true}) || len(phone.Calls()) != 0 {
		t.Fatalf("answered %+v, %v after %q", paired, err, phone.Calls())
	}
}

func TestOnlyAnAddressAndSixDigitsArePaired(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	for _, wrong := range []nodelink.ADBPair{
		{}, {Address: "100.64.0.7:37123"}, {Address: "100.64.0.7:37123", Code: "12345"}, {Address: "100.64.0.7:37123", Code: "12345a"},
		{Address: "100.64.0.7:37123", Code: "123456\n7"}, {Address: "phone:37123", Code: "123456"}, {Address: "100.64.0.7:0", Code: "123456"}, {Address: "-h", Code: "123456"},
	} {
		if _, err := call[nodelink.ADBPaired](t.Context(), t, newExecutor(t, phone.Path), nodelink.MethodADBPair, wrong); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%+v: %v", wrong, err)
		}
	}
	if calls := phone.Calls(); len(calls) != 0 {
		t.Fatalf("adb was called with %q", calls)
	}
}
