//go:build unix

package adb

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAPhoneIsPairedWithACodeThatIsInNoArgument(t *testing.T) {
	t.Parallel()
	const address, code = "100.64.0.7:37123", "012345"
	for output, want := range map[string]struct {
		isPaired bool
		failure  nodelink.Code
	}{
		"Successfully paired to 100.64.0.7:37123 [guid=adb-1A2B-x]":     {isPaired: true},
		"Failed: Wrong password or connection was dropped.":             {},
		"error: protocol fault (couldn't read status message): Success": {failure: nodelink.CodeUnavailable},
		"Failed: Unable to start pairing client.":                       {failure: nodelink.CodeUnavailable},
	} {
		phone := adbtest.New(t)
		phone.AnswerPair(output)
		paired, err := call[nodelink.ADBPaired](t.Context(), t, newExecutor(phone.Path), nodelink.MethodADBPair, nodelink.ADBPair{Address: address, Code: code})
		if paired.IsPaired != want.isPaired || (want.failure == "") != (err == nil) || want.failure != "" && !nodelink.HasCode(err, want.failure) {
			t.Errorf("%q gives %+v, %v", output, paired, err)
		}
		if calls := phone.Calls(); !slices.Equal(calls, []string{"pair " + address}) {
			t.Errorf("adb was called with %q", calls)
		}
		if codes := phone.Codes(); !slices.Equal(codes, []string{code}) {
			t.Errorf("adb read %q", codes)
		}
	}
}

func TestOnlyAnAddressAndSixDigitsArePaired(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	for _, wrong := range []nodelink.ADBPair{
		{}, {Address: "100.64.0.7:37123"}, {Address: "100.64.0.7:37123", Code: "12345"}, {Address: "100.64.0.7:37123", Code: "12345a"},
		{Address: "100.64.0.7:37123", Code: "123456\n7"}, {Address: "phone:37123", Code: "123456"}, {Address: "100.64.0.7:0", Code: "123456"}, {Address: "-h", Code: "123456"},
	} {
		if _, err := call[nodelink.ADBPaired](t.Context(), t, newExecutor(phone.Path), nodelink.MethodADBPair, wrong); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%+v: %v", wrong, err)
		}
	}
	if calls := phone.Calls(); len(calls) != 0 {
		t.Fatalf("adb was called with %q", calls)
	}
}
