package ownserver

import "testing"

func TestWhereTheSharedServerOfAdbListens(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		settings map[string]string
		network  string
		address  string
	}{
		"as usual":        {nil, "tcp", "127.0.0.1:5037"},
		"another port":    {map[string]string{"ANDROID_ADB_SERVER_PORT": "5038"}, "tcp", "127.0.0.1:5038"},
		"another host":    {map[string]string{"ANDROID_ADB_SERVER_ADDRESS": "192.0.2.4"}, "tcp", "192.0.2.4:5037"},
		"a socket's port": {map[string]string{"ADB_SERVER_SOCKET": "tcp:5039"}, "tcp", "127.0.0.1:5039"},
		"a socket's host": {map[string]string{"ADB_SERVER_SOCKET": "tcp:192.0.2.4:5039", "ANDROID_ADB_SERVER_PORT": "5038"}, "tcp", "192.0.2.4:5039"},
		"a file":          {map[string]string{"ADB_SERVER_SOCKET": "localfilesystem:/run/adb.sock"}, "unix", "/run/adb.sock"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			network, address := sharedSocket(func(name string) string { return test.settings[name] })
			if network != test.network || address != test.address {
				t.Fatalf("socket = %s %s, want %s %s", network, address, test.network, test.address)
			}
		})
	}
}
