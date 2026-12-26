package ownserver

import "testing"

func TestAServerListensUnderANameThatAdbTakes(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		address            address
		listening, reached string
	}{
		{address{network: "tcp4", path: "127.0.0.1:49152"}, "tcp:localhost:49152", "tcp:127.0.0.1:49152"},
		{address{network: socketFile, path: "/state/phones.sock"}, "localfilesystem:/state/phones.sock", "localfilesystem:/state/phones.sock"},
	} {
		if listening, reached := test.address.listening(), test.address.reached(); listening != test.listening || reached != test.reached {
			t.Errorf("%+v listens on %s and is reached at %s", test.address, listening, reached)
		}
	}
}
